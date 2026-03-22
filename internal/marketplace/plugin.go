package marketplace

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PluginStatus represents the lifecycle status of a marketplace plugin.
type PluginStatus string

const (
	PluginStatusDraft      PluginStatus = "draft"
	PluginStatusSubmitted  PluginStatus = "submitted"
	PluginStatusApproved   PluginStatus = "approved"
	PluginStatusPublished  PluginStatus = "published"
	PluginStatusRejected   PluginStatus = "rejected"
	PluginStatusDeprecated PluginStatus = "deprecated"
)

// InstallStatus represents the status of a plugin installation.
type InstallStatus string

const (
	InstallStatusActive   InstallStatus = "active"
	InstallStatusDisabled InstallStatus = "disabled"
)

// PluginManifest declares the resource and access requirements for a plugin.
type PluginManifest struct {
	MinGatewayVersion string   `json:"min_gateway_version"`
	MaxMemoryMB       int      `json:"max_memory_mb"`
	TimeoutSeconds    int      `json:"timeout_seconds"`
	DeclaredUpstreams []string `json:"declared_upstreams"`
	Permissions       []string `json:"permissions"`
}

// MarketplacePlugin represents a plugin available in the marketplace.
type MarketplacePlugin struct {
	ID            uuid.UUID      `json:"id"`
	PartnerID     uuid.UUID      `json:"partner_id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Version       string         `json:"version"`
	Category      string         `json:"category"`
	Price         int64          `json:"price"`
	DownloadCount int64          `json:"download_count"`
	AvgRating     float64        `json:"avg_rating"`
	Status        PluginStatus   `json:"status"`
	GRPCInterface string         `json:"grpc_interface"`
	Manifest      PluginManifest `json:"manifest"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// PluginInstall tracks a plugin installation for an organization.
type PluginInstall struct {
	ID          uuid.UUID     `json:"id"`
	OrgID       uuid.UUID     `json:"org_id"`
	PluginID    uuid.UUID     `json:"plugin_id"`
	Version     string        `json:"version"`
	Status      InstallStatus `json:"status"`
	InstalledAt time.Time     `json:"installed_at"`
}

// PluginRating records an organization's rating of a plugin.
type PluginRating struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"org_id"`
	PluginID  uuid.UUID `json:"plugin_id"`
	Score     int       `json:"score"`
	Review    string    `json:"review"`
	CreatedAt time.Time `json:"created_at"`
}

// maxReviewLength is the maximum allowed length for a plugin review.
const maxReviewLength = 2000

// validPluginTransitions maps current status to allowed next statuses.
var validPluginTransitions = map[PluginStatus][]PluginStatus{
	PluginStatusDraft:     {PluginStatusSubmitted},
	PluginStatusSubmitted: {PluginStatusApproved, PluginStatusRejected},
	PluginStatusApproved:  {PluginStatusPublished},
	PluginStatusPublished: {PluginStatusDeprecated},
	PluginStatusRejected:  {PluginStatusDraft},
}

// NewMarketplacePlugin validates and creates a new plugin in draft status.
func NewMarketplacePlugin(partnerID uuid.UUID, name, description, version, category, grpcInterface string, manifest PluginManifest) (*MarketplacePlugin, error) {
	if name == "" {
		return nil, fmt.Errorf("creating plugin: %w: name is required", ErrValidation)
	}
	if description == "" {
		return nil, fmt.Errorf("creating plugin: %w: description is required", ErrValidation)
	}
	if version == "" {
		return nil, fmt.Errorf("creating plugin: %w: version is required", ErrValidation)
	}
	if category == "" {
		return nil, fmt.Errorf("creating plugin: %w: category is required", ErrValidation)
	}
	if grpcInterface == "" {
		return nil, fmt.Errorf("creating plugin: %w: grpc_interface is required", ErrValidation)
	}
	if manifest.TimeoutSeconds <= 0 {
		return nil, fmt.Errorf("creating plugin: %w: timeout_seconds must be positive", ErrValidation)
	}
	if manifest.MaxMemoryMB <= 0 {
		return nil, fmt.Errorf("creating plugin: %w: max_memory_mb must be positive", ErrValidation)
	}

	now := time.Now().UTC()
	return &MarketplacePlugin{
		ID:            uuid.New(),
		PartnerID:     partnerID,
		Name:          name,
		Description:   description,
		Version:       version,
		Category:      category,
		Status:        PluginStatusDraft,
		GRPCInterface: grpcInterface,
		Manifest:      manifest,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// CanTransitionTo checks if a plugin can move to the target status.
func (p *MarketplacePlugin) CanTransitionTo(target PluginStatus) bool {
	allowed, ok := validPluginTransitions[p.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

// NewPluginRating validates and creates a new plugin rating.
func NewPluginRating(orgID, pluginID uuid.UUID, score int, review string) (*PluginRating, error) {
	if score < 1 || score > 5 {
		return nil, fmt.Errorf("rating plugin: %w: score must be between 1 and 5", ErrValidation)
	}
	if len(review) > maxReviewLength {
		return nil, fmt.Errorf("rating plugin: %w: review must be at most %d characters", ErrValidation, maxReviewLength)
	}

	return &PluginRating{
		ID:        uuid.New(),
		OrgID:     orgID,
		PluginID:  pluginID,
		Score:     score,
		Review:    review,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// ComputeAvgRating computes the average rating from a slice of ratings.
func ComputeAvgRating(ratings []PluginRating) float64 {
	if len(ratings) == 0 {
		return 0
	}
	var sum int
	for _, r := range ratings {
		sum += r.Score
	}
	return float64(sum) / float64(len(ratings))
}
