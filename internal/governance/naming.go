package governance

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
)

// NamingStyle represents the casing convention of a field name.
type NamingStyle string

const (
	// CamelCase: e.g. userId, createdAt
	CamelCase NamingStyle = "camelCase"
	// SnakeCase: e.g. user_id, created_at
	SnakeCase NamingStyle = "snake_case"
	// PascalCase: e.g. UserID, CreatedAt
	PascalCase NamingStyle = "PascalCase"
	// KebabCase: e.g. user-id, created-at
	KebabCase NamingStyle = "kebab-case"
	// Unknown: single-word or unrecognised pattern
	Unknown NamingStyle = "unknown"
)

// Compiled style-detection regexps.
var (
	// snake_case: has underscore(s) between lowercase letters/digits
	reSnakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)+$`)
	// kebab-case: has hyphen(s) between lowercase letters/digits
	reKebabCase = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)+$`)
	// camelCase: starts with lowercase, contains at least one uppercase letter (not leading)
	reCamelCase = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*[A-Z][a-zA-Z0-9]*$`)
	// PascalCase: starts with uppercase
	rePascalCase = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]+$`)
)

// DetectNamingStyle returns the NamingStyle of the given field name.
// Returns Unknown for single-word names that don't exhibit any multi-word pattern.
func DetectNamingStyle(fieldName string) NamingStyle {
	switch {
	case reSnakeCase.MatchString(fieldName):
		return SnakeCase
	case reKebabCase.MatchString(fieldName):
		return KebabCase
	case reCamelCase.MatchString(fieldName):
		return CamelCase
	case rePascalCase.MatchString(fieldName):
		return PascalCase
	default:
		return Unknown
	}
}

// NormalizeFieldName converts a field name to its canonical form by removing
// separators (_/-) and lowercasing. This allows grouping userId/user_id/UserID
// into the same "userid" concept bucket.
func NormalizeFieldName(fieldName string) string {
	// Remove underscores and hyphens.
	s := strings.ReplaceAll(fieldName, "_", "")
	s = strings.ReplaceAll(s, "-", "")
	return strings.ToLower(s)
}

// NamingUsage records a single occurrence of a field name within an API.
type NamingUsage struct {
	APIID     string      `json:"api_id"`
	FieldName string      `json:"field_name"`
	Style     NamingStyle `json:"style"`
	Context   string      `json:"context"` // e.g. "request body", "response", "query param"
}

// NamingInconsistency groups NamingUsages of the same semantic concept
// that appear with 2+ distinct styles across 2+ APIs.
type NamingInconsistency struct {
	Concept string        `json:"concept"` // normalized canonical form
	Usages  []NamingUsage `json:"usages"`
	Styles  []NamingStyle `json:"styles"` // distinct styles found
}

// NamingAnalyzer fetches OpenAPI specs and identifies cross-API naming inconsistencies.
type NamingAnalyzer interface {
	Analyze(ctx context.Context) ([]NamingInconsistency, error)
}

// SpecReader is the minimal store interface NamingAnalyzerService needs.
type SpecReader interface {
	// ListAllSpecs returns (apiID, schemaBytes) pairs for all active APIs.
	ListAllSpecs(ctx context.Context) ([]APISpec, error)
}

// APISpec pairs an API identifier with its raw OpenAPI schema bytes.
type APISpec struct {
	APIID  string
	Schema []byte
}

// NamingAnalyzerService implements NamingAnalyzer backed by a SpecReader.
type NamingAnalyzerService struct {
	reader SpecReader
}

// NewNamingAnalyzerService creates a NamingAnalyzerService.
func NewNamingAnalyzerService(reader SpecReader) *NamingAnalyzerService {
	return &NamingAnalyzerService{reader: reader}
}

// Analyze fetches all specs, extracts field names, and returns inconsistencies.
// Only flags concepts that appear 3+ times across 2+ different APIs with 2+ distinct styles.
func (a *NamingAnalyzerService) Analyze(ctx context.Context) ([]NamingInconsistency, error) {
	specs, err := a.reader.ListAllSpecs(ctx)
	if err != nil {
		return nil, err
	}

	var usages []NamingUsage
	for _, spec := range specs {
		fields := ExtractFieldsFromSchema(spec.Schema)
		for _, f := range fields {
			style := DetectNamingStyle(f)
			usages = append(usages, NamingUsage{
				APIID:     spec.APIID,
				FieldName: f,
				Style:     style,
				Context:   "schema",
			})
		}
	}

	return AnalyzeInconsistencies(usages), nil
}

// AnalyzeInconsistencies groups usages by canonical concept and flags those with
// 3+ total usages, 2+ distinct APIs, and 2+ distinct styles.
// This is exported for direct use in tests and from the scorecard consistency scorer.
func AnalyzeInconsistencies(usages []NamingUsage) []NamingInconsistency {
	type conceptBucket struct {
		usages []NamingUsage
		apis   map[string]struct{}
		styles map[NamingStyle]struct{}
	}

	buckets := make(map[string]*conceptBucket)
	for _, u := range usages {
		key := NormalizeFieldName(u.FieldName)
		b, ok := buckets[key]
		if !ok {
			b = &conceptBucket{
				apis:   make(map[string]struct{}),
				styles: make(map[NamingStyle]struct{}),
			}
			buckets[key] = b
		}
		b.usages = append(b.usages, u)
		b.apis[u.APIID] = struct{}{}
		if u.Style != Unknown {
			b.styles[u.Style] = struct{}{}
		}
	}

	var result []NamingInconsistency
	for concept, b := range buckets {
		if len(b.usages) < 3 {
			continue // not enough usages
		}
		if len(b.apis) < 2 {
			continue // all from same API
		}
		if len(b.styles) < 2 {
			continue // consistent naming — no issue
		}

		styles := make([]NamingStyle, 0, len(b.styles))
		for s := range b.styles {
			styles = append(styles, s)
		}
		result = append(result, NamingInconsistency{
			Concept: concept,
			Usages:  b.usages,
			Styles:  styles,
		})
	}

	return result
}

// openAPISchemaShape is used for JSON unmarshalling of OpenAPI schema properties.
type openAPISchemaShape struct {
	Properties map[string]json.RawMessage `json:"properties"`
}

// ExtractFieldsFromSchema extracts property field names from a JSON schema object.
// Exported for testability.
func ExtractFieldsFromSchema(schemaBytes []byte) []string {
	var schema openAPISchemaShape
	if err := json.Unmarshal(schemaBytes, &schema); err != nil {
		return nil
	}
	fields := make([]string, 0, len(schema.Properties))
	for name := range schema.Properties {
		fields = append(fields, name)
	}
	return fields
}
