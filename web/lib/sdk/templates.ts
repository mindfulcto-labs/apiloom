// ---------------------------------------------------------------------------
// SDK code templates for curl, Python, Go, and TypeScript
// ---------------------------------------------------------------------------

export interface SDKLanguage {
  id: string
  displayName: string
  fileExtension: string
  fileName: string
}

export const SDK_LANGUAGES: SDKLanguage[] = [
  { id: "curl", displayName: "cURL", fileExtension: "sh", fileName: "example.sh" },
  { id: "python", displayName: "Python", fileExtension: "py", fileName: "client.py" },
  { id: "go", displayName: "Go", fileExtension: "go", fileName: "client.go" },
  { id: "typescript", displayName: "TypeScript", fileExtension: "ts", fileName: "client.ts" },
]

export interface TemplateParams {
  baseUrl: string
  apiKey: string
  apiName: string
}

// ---------------------------------------------------------------------------
// curl
// ---------------------------------------------------------------------------

function curlTemplate({ baseUrl, apiKey, apiName }: TemplateParams): string {
  return `#!/usr/bin/env bash
# ${apiName} - cURL examples
# Base URL: ${baseUrl}

API_KEY="${apiKey}"
BASE_URL="${baseUrl}"

# GET request
curl -s \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  "$BASE_URL/resource"

# POST request
curl -s -X POST \\
  -H "Authorization: Bearer $API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{"name": "example", "value": "data"}' \\
  "$BASE_URL/resource"

# GET with query parameters
curl -s \\
  -H "Authorization: Bearer $API_KEY" \\
  "$BASE_URL/resource?limit=10&offset=0"
`
}

// ---------------------------------------------------------------------------
// Python
// ---------------------------------------------------------------------------

function pythonTemplate({ baseUrl, apiKey, apiName }: TemplateParams): string {
  return `"""${apiName} Python Client

Install dependencies:
    pip install requests

Usage:
    client = ${sanitizeName(apiName)}Client("${apiKey}")
    response = client.get("/resource")
"""

import requests
from typing import Any, Optional


class ${sanitizeName(apiName)}Client:
    """HTTP client for the ${apiName}."""

    def __init__(self, api_key: str, base_url: str = "${baseUrl}") -> None:
        self.base_url = base_url.rstrip("/")
        self.session = requests.Session()
        self.session.headers.update({
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
        })

    def get(self, path: str, params: Optional[dict[str, Any]] = None) -> dict[str, Any]:
        """Send a GET request."""
        resp = self.session.get(f"{self.base_url}{path}", params=params)
        resp.raise_for_status()
        return resp.json()

    def post(self, path: str, data: Optional[dict[str, Any]] = None) -> dict[str, Any]:
        """Send a POST request."""
        resp = self.session.post(f"{self.base_url}{path}", json=data)
        resp.raise_for_status()
        return resp.json()

    def put(self, path: str, data: Optional[dict[str, Any]] = None) -> dict[str, Any]:
        """Send a PUT request."""
        resp = self.session.put(f"{self.base_url}{path}", json=data)
        resp.raise_for_status()
        return resp.json()

    def delete(self, path: str) -> None:
        """Send a DELETE request."""
        resp = self.session.delete(f"{self.base_url}{path}")
        resp.raise_for_status()


# Quick start
if __name__ == "__main__":
    client = ${sanitizeName(apiName)}Client("${apiKey}")
    result = client.get("/resource")
    print(result)
`
}

// ---------------------------------------------------------------------------
// Go
// ---------------------------------------------------------------------------

function goTemplate({ baseUrl, apiKey, apiName }: TemplateParams): string {
  return `// Package main demonstrates using the ${apiName}.
//
// Install: go mod init myapp && go mod tidy
package main

import (
\t"bytes"
\t"encoding/json"
\t"fmt"
\t"io"
\t"net/http"
\t"time"
)

// Client wraps HTTP calls to the ${apiName}.
type Client struct {
\tBaseURL    string
\tAPIKey     string
\tHTTPClient *http.Client
}

// NewClient creates a configured API client.
func NewClient(apiKey string) *Client {
\treturn &Client{
\t\tBaseURL:    "${baseUrl}",
\t\tAPIKey:     apiKey,
\t\tHTTPClient: &http.Client{Timeout: 30 * time.Second},
\t}
}

// Get sends a GET request to the given path.
func (c *Client) Get(path string) ([]byte, error) {
\treq, err := http.NewRequest("GET", c.BaseURL+path, nil)
\tif err != nil {
\t\treturn nil, fmt.Errorf("creating request: %w", err)
\t}
\treq.Header.Set("Authorization", "Bearer "+c.APIKey)
\treq.Header.Set("Content-Type", "application/json")

\tresp, err := c.HTTPClient.Do(req)
\tif err != nil {
\t\treturn nil, fmt.Errorf("sending request: %w", err)
\t}
\tdefer resp.Body.Close()

\tbody, err := io.ReadAll(resp.Body)
\tif err != nil {
\t\treturn nil, fmt.Errorf("reading response: %w", err)
\t}
\tif resp.StatusCode >= 400 {
\t\treturn nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
\t}
\treturn body, nil
}

// Post sends a POST request with a JSON body.
func (c *Client) Post(path string, payload any) ([]byte, error) {
\tdata, err := json.Marshal(payload)
\tif err != nil {
\t\treturn nil, fmt.Errorf("marshaling payload: %w", err)
\t}

\treq, err := http.NewRequest("POST", c.BaseURL+path, bytes.NewReader(data))
\tif err != nil {
\t\treturn nil, fmt.Errorf("creating request: %w", err)
\t}
\treq.Header.Set("Authorization", "Bearer "+c.APIKey)
\treq.Header.Set("Content-Type", "application/json")

\tresp, err := c.HTTPClient.Do(req)
\tif err != nil {
\t\treturn nil, fmt.Errorf("sending request: %w", err)
\t}
\tdefer resp.Body.Close()

\tbody, err := io.ReadAll(resp.Body)
\tif err != nil {
\t\treturn nil, fmt.Errorf("reading response: %w", err)
\t}
\tif resp.StatusCode >= 400 {
\t\treturn nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
\t}
\treturn body, nil
}

func main() {
\tclient := NewClient("${apiKey}")
\tdata, err := client.Get("/resource")
\tif err != nil {
\t\tfmt.Printf("Error: %v\\n", err)
\t\treturn
\t}
\tfmt.Println(string(data))
}
`
}

// ---------------------------------------------------------------------------
// TypeScript
// ---------------------------------------------------------------------------

function typescriptTemplate({ baseUrl, apiKey, apiName }: TemplateParams): string {
  return `/**
 * ${apiName} TypeScript Client
 *
 * Install: npm install (no external dependencies -- uses fetch)
 */

interface RequestOptions {
  params?: Record<string, string>;
  body?: unknown;
}

class ${sanitizeName(apiName)}Client {
  private baseUrl: string;
  private apiKey: string;

  constructor(apiKey: string, baseUrl: string = "${baseUrl}") {
    this.baseUrl = baseUrl.replace(/\\/+$/, "");
    this.apiKey = apiKey;
  }

  private async request<T>(method: string, path: string, opts?: RequestOptions): Promise<T> {
    const url = new URL(\`\${this.baseUrl}\${path}\`);
    if (opts?.params) {
      Object.entries(opts.params).forEach(([k, v]) => url.searchParams.set(k, v));
    }

    const resp = await fetch(url.toString(), {
      method,
      headers: {
        "Authorization": \`Bearer \${this.apiKey}\`,
        "Content-Type": "application/json",
      },
      body: opts?.body ? JSON.stringify(opts.body) : undefined,
    });

    if (!resp.ok) {
      const text = await resp.text();
      throw new Error(\`API error \${resp.status}: \${text}\`);
    }
    return resp.json() as Promise<T>;
  }

  async get<T>(path: string, params?: Record<string, string>): Promise<T> {
    return this.request<T>("GET", path, { params });
  }

  async post<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>("POST", path, { body });
  }

  async put<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>("PUT", path, { body });
  }

  async delete(path: string): Promise<void> {
    await this.request<void>("DELETE", path);
  }
}

// Quick start
const client = new ${sanitizeName(apiName)}Client("${apiKey}");
const data = await client.get("/resource");
console.log(data);

export { ${sanitizeName(apiName)}Client };
`
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/** Convert an API name to a valid identifier (PascalCase, no spaces/special chars). */
function sanitizeName(name: string): string {
  return name
    .replace(/[^a-zA-Z0-9\s]/g, "")
    .split(/\s+/)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1).toLowerCase())
    .join("")
}

/** Map from language ID to template function. */
const TEMPLATE_MAP: Record<string, (params: TemplateParams) => string> = {
  curl: curlTemplate,
  python: pythonTemplate,
  go: goTemplate,
  typescript: typescriptTemplate,
}

/** Generate SDK code for the given language. */
export function getTemplate(language: string, params: TemplateParams): string {
  const fn = TEMPLATE_MAP[language]
  if (!fn) throw new Error(`Unknown language: ${language}`)
  return fn(params)
}

/** Generate a README for the given language. */
export function getReadme(language: string, params: TemplateParams): string {
  const lang = SDK_LANGUAGES.find((l) => l.id === language)
  const displayName = lang?.displayName ?? language

  return `# ${params.apiName} - ${displayName} SDK

## Quick Start

1. Copy the client file to your project
2. Set your API key: \`${params.apiKey}\`
3. Base URL: \`${params.baseUrl}\`

## Authentication

All requests require a Bearer token in the Authorization header:

    Authorization: Bearer YOUR_API_KEY

## Support

Visit the API documentation for endpoint details and request/response schemas.
`
}
