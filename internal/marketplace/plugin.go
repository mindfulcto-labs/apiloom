package marketplace

import (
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
