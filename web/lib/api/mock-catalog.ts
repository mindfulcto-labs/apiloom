import type { PublishedAPI } from "./types"

export const MOCK_CATEGORIES = ["Authentication", "Data", "AI"] as const

export const MOCK_PUBLISHED_APIS: PublishedAPI[] = [
  {
    id: "api_auth_01",
    name: "User Auth API",
    description:
      "OAuth 2.0 and OpenID Connect authentication service with JWT token management, MFA support, and session handling.",
    version: "2.1.0",
    category: "Authentication",
    health_score: 99,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/auth/v2",
    is_free_tier: true,
    rate_limit: "100 req/min",
    created_at: "2025-06-15T10:00:00Z",
    updated_at: "2026-02-20T14:30:00Z",
  },
  {
    id: "api_auth_02",
    name: "API Key Management",
    description:
      "Create, rotate, and revoke API keys with scoped permissions, expiration policies, and usage tracking.",
    version: "1.3.0",
    category: "Authentication",
    health_score: 97,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/keys/v1",
    is_free_tier: true,
    rate_limit: "50 req/min",
    created_at: "2025-08-01T09:00:00Z",
    updated_at: "2026-01-10T11:00:00Z",
  },
  {
    id: "api_data_01",
    name: "Product Catalog API",
    description:
      "Full-text search, faceted filtering, and inventory management for product catalogs with real-time stock updates.",
    version: "3.0.1",
    category: "Data",
    health_score: 95,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/catalog/v3",
    is_free_tier: false,
    rate_limit: "200 req/min",
    created_at: "2025-04-10T08:00:00Z",
    updated_at: "2026-03-01T16:00:00Z",
  },
  {
    id: "api_data_02",
    name: "Event Stream API",
    description:
      "Server-sent events and webhook delivery for real-time data streaming with guaranteed at-least-once delivery.",
    version: "1.0.0",
    category: "Data",
    health_score: 91,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/events/v1",
    is_free_tier: true,
    rate_limit: "500 req/min",
    created_at: "2025-11-20T12:00:00Z",
    updated_at: "2026-02-28T09:00:00Z",
  },
  {
    id: "api_ai_01",
    name: "LLM Gateway API",
    description:
      "Unified interface to OpenAI, Anthropic, and Google models with automatic failover, token budgets, and cost tracking.",
    version: "1.2.0",
    category: "AI",
    health_score: 93,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/llm/v1",
    is_free_tier: false,
    rate_limit: "30 req/min",
    created_at: "2025-09-05T15:00:00Z",
    updated_at: "2026-03-15T10:00:00Z",
  },
  {
    id: "api_ai_02",
    name: "Embeddings API",
    description:
      "Generate vector embeddings for text, images, and documents. Supports batch processing and multiple model providers.",
    version: "1.0.2",
    category: "AI",
    health_score: 88,
    openapi_spec_url: "https://petstore3.swagger.io/api/v3/openapi.json",
    base_url: "https://api.flexgateway.io/embeddings/v1",
    is_free_tier: true,
    rate_limit: "60 req/min",
    created_at: "2025-12-01T08:00:00Z",
    updated_at: "2026-03-10T14:00:00Z",
  },
]

/**
 * Filter mock APIs by search term and/or category.
 * Search matches against name and description (case-insensitive).
 */
export function getPublishedAPIs(
  search?: string,
  category?: string
): PublishedAPI[] {
  let results = MOCK_PUBLISHED_APIS

  if (category) {
    results = results.filter((api) => api.category === category)
  }

  if (search) {
    const term = search.toLowerCase()
    results = results.filter(
      (api) =>
        api.name.toLowerCase().includes(term) ||
        api.description.toLowerCase().includes(term)
    )
  }

  return results
}
