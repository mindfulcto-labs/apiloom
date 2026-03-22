package terraform

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceRoute returns the schema.Resource for flexgateway_route.
func ResourceRoute() *schema.Resource {
	return &schema.Resource{
		Create: routeCreate,
		Read:   routeRead,
		Update: routeUpdate,
		Delete: routeDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Unique name for the route.",
			},
			"config": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Route configuration as a JSON string.",
			},
			"metadata": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Optional metadata as a JSON string.",
			},
		},
	}
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func routeCreate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: route create")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func routeRead(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: route read")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func routeUpdate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: route update")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func routeDelete(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: route delete")
}

// ResourceBackend returns the schema.Resource for flexgateway_backend.
func ResourceBackend() *schema.Resource {
	return &schema.Resource{
		Create: backendCreate,
		Read:   backendRead,
		Update: backendUpdate,
		Delete: backendDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Unique name for the backend.",
			},
			"config": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Backend configuration as a JSON string.",
			},
			"metadata": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Optional metadata as a JSON string.",
			},
		},
	}
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func backendCreate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: backend create")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func backendRead(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: backend read")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func backendUpdate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: backend update")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func backendDelete(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: backend delete")
}

// ResourceConsumer returns the schema.Resource for flexgateway_consumer.
func ResourceConsumer() *schema.Resource {
	return &schema.Resource{
		Create: consumerCreate,
		Read:   consumerRead,
		Update: consumerUpdate,
		Delete: consumerDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Unique name for the consumer.",
			},
			"org": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Organization the consumer belongs to.",
			},
			"rate_limit": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Optional rate limit override (requests per minute).",
			},
		},
	}
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func consumerCreate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: consumer create")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func consumerRead(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: consumer read")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func consumerUpdate(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: consumer update")
}

// TODO: wire to ControlPlaneClient when provider is production-ready
func consumerDelete(d *schema.ResourceData, meta interface{}) error {
	return fmt.Errorf("not implemented: consumer delete")
}
