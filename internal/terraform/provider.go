// Package terraform provides a Terraform provider scaffold for managing
// FlexGateway resources as infrastructure-as-code.
package terraform

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns the FlexGateway Terraform provider with resource registry.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("FLEXGATEWAY_API_URL", "http://localhost:8081"),
				Description: "FlexGateway control plane API URL.",
			},
			"org_id": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("FLEXGATEWAY_ORG_ID", nil),
				Description: "Organization ID for scoping resources.",
			},
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("FLEXGATEWAY_API_KEY", nil),
				Description: "API key for authenticating with the control plane.",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"flexgateway_route":    ResourceRoute(),
			"flexgateway_backend":  ResourceBackend(),
			"flexgateway_consumer": ResourceConsumer(),
		},
	}
}

// NewProvider is an alias for Provider for compatibility with provider registration.
func NewProvider() *schema.Provider {
	return Provider()
}
