package ontology

import (
	"context"
	"time"
)

// ShadowAPI represents an API path observed in traffic but not declared in config.
type ShadowAPI struct {
	Path              string    `json:"path"`
	Method            string    `json:"method"`
	ObservedConsumers []string  `json:"observed_consumers"`
	FirstSeen         time.Time `json:"first_seen"`
	RequestCount      int64     `json:"request_count"`
}

// TrafficObservation represents a single traffic observation record
// used for shadow API detection.
type TrafficObservation struct {
	Path       string
	Method     string
	ConsumerID string
	Timestamp  time.Time
	Count      int64
}

// ShadowDetector discovers undeclared API routes from traffic observations.
type ShadowDetector struct {
	store          GraphStore
	observations   []TrafficObservation
	declaredRoutes map[string]struct{}
}

// NewShadowDetector creates a ShadowDetector that will query the store.
func NewShadowDetector(store GraphStore) *ShadowDetector {
	return &ShadowDetector{store: store}
}

// NewShadowDetectorWithData creates a ShadowDetector with pre-loaded data.
// Used for unit testing without requiring a real graph store query.
func NewShadowDetectorWithData(store GraphStore, observations []TrafficObservation, declaredPaths []string) *ShadowDetector {
	declared := make(map[string]struct{}, len(declaredPaths))
	for _, p := range declaredPaths {
		declared[p] = struct{}{}
	}
	return &ShadowDetector{
		store:          store,
		observations:   observations,
		declaredRoutes: declared,
	}
}

// shadowKey groups traffic observations by path+method.
type shadowKey struct {
	path   string
	method string
}

// DiscoverShadowAPIs finds paths observed in traffic with no matching Route node
// in the declared routes set. Groups by path+method, counts consumers and requests,
// and tracks earliest observation.
func (s *ShadowDetector) DiscoverShadowAPIs(ctx context.Context) ([]ShadowAPI, error) {
	_ = ctx // reserved for future store queries

	type accumulator struct {
		consumers map[string]struct{}
		firstSeen time.Time
		count     int64
	}

	grouped := make(map[shadowKey]*accumulator)

	for _, obs := range s.observations {
		// Skip if this path is declared.
		if _, declared := s.declaredRoutes[obs.Path]; declared {
			continue
		}

		key := shadowKey{path: obs.Path, method: obs.Method}
		acc, exists := grouped[key]
		if !exists {
			acc = &accumulator{
				consumers: make(map[string]struct{}),
				firstSeen: obs.Timestamp,
			}
			grouped[key] = acc
		}

		acc.consumers[obs.ConsumerID] = struct{}{}
		acc.count += obs.Count

		if obs.Timestamp.Before(acc.firstSeen) {
			acc.firstSeen = obs.Timestamp
		}
	}

	result := make([]ShadowAPI, 0, len(grouped))
	for key, acc := range grouped {
		consumers := make([]string, 0, len(acc.consumers))
		for c := range acc.consumers {
			consumers = append(consumers, c)
		}
		result = append(result, ShadowAPI{
			Path:              key.path,
			Method:            key.method,
			ObservedConsumers: consumers,
			FirstSeen:         acc.firstSeen,
			RequestCount:      acc.count,
		})
	}

	if result == nil {
		result = []ShadowAPI{}
	}
	return result, nil
}
