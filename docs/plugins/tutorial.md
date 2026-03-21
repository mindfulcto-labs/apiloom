# Build Your First FlexGateway Plugin

This tutorial walks through building two plugins: a native Go plugin that modifies requests, and a gRPC plugin that runs as a separate process. Each takes about 15 minutes.

## Prerequisites

- Go 1.25 or later
- FlexGateway source code cloned locally
- For Part B: `protoc` compiler and Go gRPC plugins (only if modifying the proto definition)

## When to Use Native vs gRPC

**Native Go plugins** compile into the gateway binary. They have zero network overhead, direct access to the `pkg/flex` SDK, and are the right choice when you control the gateway build.

**gRPC plugins** run as separate processes. Use them when you need language independence, independent deployment, or cannot modify the gateway binary.

| Factor | Native | gRPC |
|--------|--------|------|
| Latency | None (in-process) | Network round-trip |
| Language | Go only | Any language with gRPC |
| Deployment | Recompile gateway | Independent process |
| Complexity | Lower | Higher (server lifecycle) |

---

## Part A: Native Go Plugin (15 minutes)

We will build a request logger plugin that adds a `X-Request-Logged` header to every response after logging the request method and path.

### Step 1: Define the Plugin Struct

Create `examples/plugins/request-logger/main.go`:

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/flexgateway/flexgateway/pkg/flex"
    "github.com/luraproject/lura/v2/proxy"
)

// RequestLoggerBlock logs incoming requests and tags responses.
type RequestLoggerBlock struct {
    flex.BaseBlock
}

func NewRequestLoggerBlock() *RequestLoggerBlock {
    return &RequestLoggerBlock{
        BaseBlock: flex.BaseBlock{BlockName: "request-logger"},
    }
}
```

Key points:
- Embed `flex.BaseBlock` to get the `Name()` method for free
- Set `BlockName` in the constructor -- this is how the gateway identifies your plugin

### Step 2: Implement Middleware

The `Middleware()` method returns a function that wraps the next proxy in the chain. Your plugin receives the request, can modify it, call the backend, then modify the response.

```go
func (b *RequestLoggerBlock) Middleware() proxy.Middleware {
    return func(next ...proxy.Proxy) proxy.Proxy {
        if len(next) == 0 {
            return func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
                return nil, nil
            }
        }
        backend := next[0]

        return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
            // OnRequest: log the incoming request
            log.Printf("[%s] %s %s", time.Now().Format(time.RFC3339), req.Method, req.Path)

            // Call the backend
            resp, err := backend(ctx, req)
            if err != nil {
                return nil, err
            }

            // OnResponse: add a header
            if resp.Metadata.Headers == nil {
                resp.Metadata.Headers = make(map[string][]string)
            }
            resp.Metadata.Headers["X-Request-Logged"] = []string{"true"}

            return resp, nil
        }
    }
}
```

The pattern is always the same:
1. Do pre-processing (inspect/modify request)
2. Call `backend(ctx, req)` to forward to the next proxy
3. Do post-processing (inspect/modify response)
4. Return the response

### Step 3: Reject Requests

To reject a request (e.g., for auth failures), return a `ProblemError` instead of calling the backend:

```go
import "github.com/flexgateway/flexgateway/internal/domain"

// Inside your middleware function:
if req.Headers["X-Api-Key"] == nil {
    return nil, domain.NewProblemError(401, "missing-api-key",
        "request must include an X-Api-Key header")
}
```

The gateway converts `ProblemError` into an RFC 7807 JSON response with the appropriate HTTP status code.

### Step 4: Write Tests

Create `examples/plugins/request-logger/main_test.go`:

```go
package main

import (
    "testing"

    "github.com/flexgateway/flexgateway/pkg/flex"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestRequestLoggerAddsHeader(t *testing.T) {
    t.Parallel()

    block := NewRequestLoggerBlock()

    tc := flex.NewTestContext()
    req := flex.NewTestRequest("GET", "/api/users")

    resp, err := tc.ExecuteRequest(block, req)
    require.NoError(t, err)
    require.NotNil(t, resp)

    assert.Equal(t, []string{"true"}, resp.Metadata.Headers["X-Request-Logged"])
}

func TestRequestLoggerPassesThrough(t *testing.T) {
    t.Parallel()

    block := NewRequestLoggerBlock()

    backendResp := flex.NewTestResponse(201, map[string]interface{}{"id": "abc"})
    tc := flex.NewTestContext().WithBackendResponse(backendResp)
    req := flex.NewTestRequest("POST", "/api/users")

    resp, err := tc.ExecuteRequest(block, req)
    require.NoError(t, err)
    assert.Equal(t, 201, resp.Metadata.StatusCode)
    assert.Equal(t, "abc", resp.Data["id"])
}
```

`flex.TestContext` provides a mock backend pipeline. No gateway infrastructure needed. The key methods:

- `flex.NewTestContext()` -- creates a context with a default 200 OK response
- `tc.WithBackendResponse(resp)` -- configures what the mock backend returns
- `tc.WithBackendError(err)` -- configures the mock backend to return an error
- `tc.ExecuteRequest(block, req)` -- runs your plugin middleware against the mock
- `flex.NewTestRequest(method, path)` -- builds a minimal `proxy.Request`
- `flex.NewTestResponse(status, data)` -- builds a `proxy.Response`

Run the tests:

```bash
go test -race -count=1 ./examples/plugins/request-logger/... -v
```

### Step 5: Register the Plugin

In the gateway configuration, register your plugin by name. The gateway's block chain loads plugins in order:

```json
{
  "route": "/api/users",
  "plugins": [
    {
      "name": "request-logger",
      "enabled": true,
      "ordering": 10
    }
  ]
}
```

### Step 6: Test with curl

Start the gateway and send a request:

```bash
curl -v http://localhost:8080/api/users
```

Look for the `X-Request-Logged: true` header in the response.

---

## Part B: gRPC Plugin (15 minutes)

We will build a request tagger plugin that adds metadata headers based on the request path. This runs as a standalone gRPC process.

### Step 1: Understand the gRPC Interface

The plugin proto defines four RPCs:

```protobuf
service PluginService {
    rpc OnRequest(PluginRequest) returns (PluginResponse);
    rpc OnResponse(PluginRequest) returns (PluginResponse);
    rpc Describe(DescribeRequest) returns (DescribeResponse);
    rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}
```

- **OnRequest** -- called before the backend. Return `ACTION_CONTINUE` to pass through, `ACTION_REJECT` to block, or `ACTION_MODIFY` to change headers.
- **OnResponse** -- called after the backend. Same action options.
- **Describe** -- returns plugin name, version, and config schema.
- **HealthCheck** -- returns plugin health status.

### Step 2: Implement the Server

Create `examples/plugins/request-tagger/main.go`:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "net"
    "os"
    "strings"

    pluginv1 "github.com/flexgateway/flexgateway/api/plugin/v1"
    "google.golang.org/grpc"
)

type RequestTaggerPlugin struct {
    pluginv1.UnimplementedPluginServiceServer
}

func (p *RequestTaggerPlugin) OnRequest(_ context.Context, req *pluginv1.PluginRequest) (*pluginv1.PluginResponse, error) {
    // Tag requests based on path prefix
    tag := "general"
    if strings.HasPrefix(req.GetPath(), "/api/admin") {
        tag = "admin"
    } else if strings.HasPrefix(req.GetPath(), "/api/public") {
        tag = "public"
    }

    return &pluginv1.PluginResponse{
        Action: pluginv1.Action_ACTION_MODIFY,
        Headers: map[string]*pluginv1.StringList{
            "X-Request-Tag": {Values: []string{tag}},
        },
    }, nil
}

func (p *RequestTaggerPlugin) OnResponse(_ context.Context, _ *pluginv1.PluginRequest) (*pluginv1.PluginResponse, error) {
    return &pluginv1.PluginResponse{
        Action: pluginv1.Action_ACTION_CONTINUE,
    }, nil
}

func (p *RequestTaggerPlugin) Describe(_ context.Context, _ *pluginv1.DescribeRequest) (*pluginv1.DescribeResponse, error) {
    return &pluginv1.DescribeResponse{
        Name:    "request-tagger",
        Version: "1.0.0",
    }, nil
}

func (p *RequestTaggerPlugin) HealthCheck(_ context.Context, _ *pluginv1.HealthCheckRequest) (*pluginv1.HealthCheckResponse, error) {
    return &pluginv1.HealthCheckResponse{
        Healthy: true,
        Message: "ok",
    }, nil
}
```

### Step 3: Add the main() Function

```go
func main() {
    port := os.Getenv("PLUGIN_PORT")
    if port == "" {
        port = "50052"
    }

    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    srv := grpc.NewServer()
    pluginv1.RegisterPluginServiceServer(srv, &RequestTaggerPlugin{})

    log.Printf("request-tagger plugin listening on :%s", port)
    if err := srv.Serve(lis); err != nil {
        log.Fatalf("server failed: %v", err)
    }
}
```

### Step 4: Write Tests

gRPC plugin tests do not need a running server. Test the methods directly:

```go
package main

import (
    "context"
    "testing"

    pluginv1 "github.com/flexgateway/flexgateway/api/plugin/v1"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestOnRequestTagsAdminPath(t *testing.T) {
    t.Parallel()

    plugin := &RequestTaggerPlugin{}

    resp, err := plugin.OnRequest(context.Background(), &pluginv1.PluginRequest{
        Method: "GET",
        Path:   "/api/admin/users",
    })
    require.NoError(t, err)
    assert.Equal(t, pluginv1.Action_ACTION_MODIFY, resp.GetAction())
    assert.Equal(t, []string{"admin"}, resp.GetHeaders()["X-Request-Tag"].GetValues())
}

func TestDescribe(t *testing.T) {
    t.Parallel()

    plugin := &RequestTaggerPlugin{}
    resp, err := plugin.Describe(context.Background(), &pluginv1.DescribeRequest{})
    require.NoError(t, err)
    assert.Equal(t, "request-tagger", resp.GetName())
}
```

### Step 5: Build and Run

```bash
go build -o request-tagger ./examples/plugins/request-tagger/
PLUGIN_PORT=50052 ./request-tagger
```

### Step 6: Register in Gateway Config

Register the gRPC plugin with its address:

```json
{
  "route": "/api/*",
  "plugins": [
    {
      "name": "request-tagger",
      "type": "grpc",
      "grpc_address": "localhost:50052",
      "enabled": true,
      "ordering": 5
    }
  ]
}
```

The gateway dials the plugin on startup, calls `Describe` to verify it is reachable, then routes `OnRequest`/`OnResponse` calls through it for matching routes.

### Step 7: Test with curl

```bash
curl -v http://localhost:8080/api/admin/users
# Look for X-Request-Tag: admin in request headers forwarded to backend

curl -v http://localhost:8080/api/public/docs
# Look for X-Request-Tag: public
```

---

## Configuration

### JSON Schema Validation

Plugins can declare a JSON Schema for their configuration. The gateway validates config at load time using `flex.ValidateConfig`:

```go
schema := flex.ConfigSchema([]byte(`{
    "type": "object",
    "required": ["webhook_url"],
    "properties": {
        "webhook_url": {"type": "string"},
        "timeout_ms": {"type": "integer"}
    }
}`))

err := flex.ValidateConfig(schema, rawConfigJSON)
```

Supported types: `string`, `integer`, `number`, `boolean`, `array`, `object`. Schemas should be flat (no `$ref`).

### Per-Route vs Global

Plugins can be attached globally (applies to all routes) or per-route (applies only to specific routes). Per-route plugins override global ones with the same name. The `ordering` field controls execution order within the plugin chain.

---

## Best Practices

### Performance

- Avoid reading the request body unless your plugin needs it. Body passthrough over gRPC adds latency and memory overhead.
- For gRPC plugins, keep `OnRequest` and `OnResponse` handlers fast. The gateway waits for your response before continuing.
- Use `ACTION_CONTINUE` when your plugin does not need to modify headers or data. The gateway skips the modification step.

### Error Handling

- Native plugins: return `domain.NewProblemError(status, type, detail)` to reject requests with structured errors.
- gRPC plugins: return `ACTION_REJECT` with `reject_status_code`, `reject_type`, and `reject_detail` fields.
- For non-critical plugins (logging, analytics), consider fail-open behavior -- log the error and let the request continue.

### Testing

- Always use `flex.TestContext` for native plugin tests. It provides a mock backend without any gateway infrastructure.
- For gRPC plugins, call the server methods directly in tests. No need to start a gRPC server.
- Use `httptest.Server` when your plugin makes outbound HTTP calls (webhooks, external APIs).
- Run tests with `-race` to catch concurrency bugs.

### Logging

- Use `log.Printf` for plugin-level logging. The gateway captures stdout/stderr from gRPC plugin processes.
- Avoid logging per-request in production -- it creates noise at high request rates. Use debug-level logging or sample.

---

## API Reference

### Block Interface (Native Plugins)

```go
type Block interface {
    Name() string
    Middleware() proxy.Middleware
}
```

### BaseBlock

Embed `flex.BaseBlock` to get a default `Name()` implementation and pass-through `Middleware()`.

```go
type BaseBlock struct {
    BlockName string
}
```

### TestContext

```go
tc := flex.NewTestContext()                         // Default 200 OK backend
tc.WithBackendResponse(resp *proxy.Response)        // Custom backend response
tc.WithBackendError(err error)                      // Backend returns error
tc.ExecuteRequest(block Block, req *proxy.Request)  // Run plugin middleware
```

### Test Helpers

```go
flex.NewTestRequest(method, path string) *proxy.Request
flex.NewTestResponse(statusCode int, data map[string]interface{}) *proxy.Response
```

### gRPC Service Definition

```protobuf
service PluginService {
    rpc OnRequest(PluginRequest) returns (PluginResponse);
    rpc OnResponse(PluginRequest) returns (PluginResponse);
    rpc Describe(DescribeRequest) returns (DescribeResponse);
    rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}

enum Action {
    ACTION_UNSPECIFIED = 0;
    ACTION_CONTINUE = 1;
    ACTION_MODIFY = 2;
    ACTION_REJECT = 3;
}
```

---

## Next Steps

- See the [custom-auth example](../../examples/plugins/custom-auth/) for a native auth plugin
- See the [response-transform example](../../examples/plugins/response-transform/) for response modification
- See the [webhook example](../../examples/plugins/webhook/) for a gRPC fire-and-forget plugin
