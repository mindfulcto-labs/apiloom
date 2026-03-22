package marketplace

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// PluginFilter controls plugin list queries.
type PluginFilter struct {
	PartnerID *uuid.UUID
	Category  string
	Status    *PluginStatus
	Limit     int
	Offset    int
}

// PluginStoreInterface defines persistence operations for marketplace plugins.
type PluginStoreInterface interface {
	CreatePlugin(ctx context.Context, p *MarketplacePlugin) error
	GetPlugin(ctx context.Context, id uuid.UUID) (*MarketplacePlugin, error)
	ListPlugins(ctx context.Context, f PluginFilter) ([]MarketplacePlugin, error)
	SearchPlugins(ctx context.Context, query, category string, limit, offset int) ([]MarketplacePlugin, error)
	InstallPlugin(ctx context.Context, orgID, pluginID uuid.UUID, version string) (*PluginInstall, error)
	UninstallPlugin(ctx context.Context, orgID, pluginID uuid.UUID) error
	ListInstalled(ctx context.Context, orgID uuid.UUID) ([]PluginInstall, error)
	RatePlugin(ctx context.Context, orgID, pluginID uuid.UUID, score int, review string) (*PluginRating, error)
	GetRatings(ctx context.Context, pluginID uuid.UUID) ([]PluginRating, error)
}

// InMemoryPluginStore is an in-memory implementation of PluginStoreInterface
// for unit testing. Production uses PostgresPluginStore.
type InMemoryPluginStore struct {
	mu       sync.RWMutex
	plugins  map[uuid.UUID]*MarketplacePlugin
	installs []PluginInstall
	ratings  []PluginRating
}

// NewInMemoryPluginStore creates a new in-memory plugin store.
func NewInMemoryPluginStore() *InMemoryPluginStore {
	return &InMemoryPluginStore{
		plugins: make(map[uuid.UUID]*MarketplacePlugin),
	}
}

// CreatePlugin stores a new plugin.
func (s *InMemoryPluginStore) CreatePlugin(_ context.Context, p *MarketplacePlugin) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.plugins[p.ID]; exists {
		return fmt.Errorf("plugin %s: %w", p.ID, ErrAlreadyExists)
	}
	cp := *p
	s.plugins[p.ID] = &cp
	return nil
}

// GetPlugin retrieves a plugin by ID.
func (s *InMemoryPluginStore) GetPlugin(_ context.Context, id uuid.UUID) (*MarketplacePlugin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.plugins[id]
	if !ok {
		return nil, fmt.Errorf("plugin %s: %w", id, ErrNotFound)
	}
	cp := *p
	return &cp, nil
}

// ListPlugins returns plugins matching the filter with limit/offset pagination.
func (s *InMemoryPluginStore) ListPlugins(_ context.Context, f PluginFilter) ([]MarketplacePlugin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}

	var result []MarketplacePlugin
	for _, p := range s.plugins {
		if f.PartnerID != nil && p.PartnerID != *f.PartnerID {
			continue
		}
		if f.Category != "" && p.Category != f.Category {
			continue
		}
		if f.Status != nil && p.Status != *f.Status {
			continue
		}
		result = append(result, *p)
	}

	// Apply offset.
	if f.Offset > 0 && f.Offset < len(result) {
		result = result[f.Offset:]
	} else if f.Offset >= len(result) {
		return nil, nil
	}

	// Apply limit.
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

// SearchPlugins searches published plugins by name/description text and optional category.
func (s *InMemoryPluginStore) SearchPlugins(_ context.Context, query, category string, limit, offset int) ([]MarketplacePlugin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 20
	}

	queryLower := strings.ToLower(query)

	var result []MarketplacePlugin
	for _, p := range s.plugins {
		// Only published plugins appear in search.
		if p.Status != PluginStatusPublished {
			continue
		}
		if query != "" {
			nameLower := strings.ToLower(p.Name)
			descLower := strings.ToLower(p.Description)
			if !strings.Contains(nameLower, queryLower) && !strings.Contains(descLower, queryLower) {
				continue
			}
		}
		if category != "" && p.Category != category {
			continue
		}
		result = append(result, *p)
	}

	// Apply offset.
	if offset > 0 && offset < len(result) {
		result = result[offset:]
	} else if offset >= len(result) && offset > 0 {
		return nil, nil
	}

	// Apply limit.
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

// InstallPlugin records a plugin installation for an organization.
func (s *InMemoryPluginStore) InstallPlugin(_ context.Context, orgID, pluginID uuid.UUID, version string) (*PluginInstall, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	install := PluginInstall{
		ID:          uuid.New(),
		OrgID:       orgID,
		PluginID:    pluginID,
		Version:     version,
		Status:      InstallStatusActive,
		InstalledAt: time.Now().UTC(),
	}
	s.installs = append(s.installs, install)

	// Increment download count.
	if p, ok := s.plugins[pluginID]; ok {
		p.DownloadCount++
	}

	return &install, nil
}

// UninstallPlugin removes a plugin installation for an organization.
func (s *InMemoryPluginStore) UninstallPlugin(_ context.Context, orgID, pluginID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, inst := range s.installs {
		if inst.OrgID == orgID && inst.PluginID == pluginID {
			s.installs = append(s.installs[:i], s.installs[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("install for org %s plugin %s: %w", orgID, pluginID, ErrNotFound)
}

// ListInstalled returns all active plugin installations for an organization.
func (s *InMemoryPluginStore) ListInstalled(_ context.Context, orgID uuid.UUID) ([]PluginInstall, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []PluginInstall
	for _, inst := range s.installs {
		if inst.OrgID == orgID {
			result = append(result, inst)
		}
	}
	return result, nil
}

// RatePlugin adds a rating for a plugin, validating the score.
func (s *InMemoryPluginStore) RatePlugin(_ context.Context, orgID, pluginID uuid.UUID, score int, review string) (*PluginRating, error) {
	rating, err := NewPluginRating(orgID, pluginID, score, review)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.ratings = append(s.ratings, *rating)
	return rating, nil
}

// GetRatings returns all ratings for a plugin.
func (s *InMemoryPluginStore) GetRatings(_ context.Context, pluginID uuid.UUID) ([]PluginRating, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []PluginRating
	for _, r := range s.ratings {
		if r.PluginID == pluginID {
			result = append(result, r)
		}
	}
	return result, nil
}
