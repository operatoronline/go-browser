# API Reference — go-browser Agent API

## Overview

go-browser exposes two API layers:

1. **Go SDK** (`pkg/operator`) — For agents running in the same Go process or linked as a library
2. **HTTP/WebSocket API** — For agents connecting over the network

Both provide the same capabilities: navigation, interaction, observation, and JavaScript execution.

---

## Go SDK

### Import

```go
import "github.com/operatoronline/go-browser/pkg/operator"
```

### Pool Lifecycle

```go
// Create configuration
cfg := operator.DefaultConfig(operator.TierStandard)
cfg.PoolSize = 3

// Validate
if err := cfg.Validate(); err != nil {
    log.Fatal(err)
}

// Create and start pool
pool := operator.NewPool(&cfg)
if err := pool.Start(ctx); err != nil {
    log.Fatal(err)
}
defer pool.Stop(ctx)

// Check pool health
stats := pool.Stats()
fmt.Printf("Warm: %d, Active: %d\n", stats.Warm, stats.Active)
```

### Agent Operations

#### Acquire / Release

```go
// Acquire blocks until a warm instance is available
instance, err := pool.Acquire(ctx)
if err != nil {
    // ErrPoolExhausted or context cancelled
}
defer pool.Release(instance)

// Use the agent interface
agent := instance.Agent
```

#### Navigation

```go
// Basic navigation
err := agent.Navigate(ctx, "https://example.com")

// With options
err := agent.Navigate(ctx, "https://example.com", operator.NavigateOptions{
    WaitUntil: "networkidle",
    Timeout:   10 * time.Second,
    Referrer:  "https://google.com",
})

// Get current URL
url, err := agent.CurrentURL(ctx)

// History navigation
agent.GoBack(ctx)
agent.GoForward(ctx)
agent.Reload(ctx)
```

#### Interaction

```go
// Click an element by CSS selector
err := agent.Click(ctx, "#submit-button")

// Click with options
err := agent.Click(ctx, ".menu-item", operator.ClickOptions{
    Button:     "right",
    ClickCount: 2,
    Delay:      100 * time.Millisecond,
})

// Click at coordinates
err := agent.ClickAt(ctx, operator.Point{X: 500, Y: 300})

// Type into a field
err := agent.Type(ctx, "#email", "agent@operator.onl")

// Type with human-like delay
err := agent.Type(ctx, "#password", "secret", operator.TypeOptions{
    Delay: 50 * time.Millisecond,
    Clear: true,
})

// Keyboard shortcuts
err := agent.Press(ctx, "Enter")
err := agent.Press(ctx, "Tab")

// Scroll
err := agent.Scroll(ctx, 0, 500)  // scroll down 500px

// Hover
err := agent.Hover(ctx, ".dropdown-trigger")

// Select dropdown
err := agent.SelectOption(ctx, "#country", "US")
```

#### Observation

```go
// Screenshot (JPEG bytes)
screenshot, err := agent.Screenshot(ctx)

// Screenshot with options
screenshot, err := agent.Screenshot(ctx, operator.ScreenshotOptions{
    Quality:  95,
    FullPage: true,
    Format:   "png",
})

// Get page HTML
html, err := agent.GetDOM(ctx, "")              // full page
html, err := agent.GetDOM(ctx, "#main-content") // specific element

// Get text content
text, err := agent.GetText(ctx, "h1")

// Get attribute
href, err := agent.GetAttribute(ctx, "a.cta", "href")

// Query elements
elem, err := agent.QuerySelector(ctx, ".product-card")
// elem.TagName, elem.Text, elem.BoundingBox, elem.Visible

elems, err := agent.QuerySelectorAll(ctx, ".product-card")
```

#### JavaScript Execution

```go
result, err := agent.ExecuteJS(ctx, "document.title")
// result.Value = "\"Example Domain\""
// result.Type = "string"

result, err := agent.ExecuteJS(ctx, `
    document.querySelectorAll('a').length
`)
// result.Value = "42"
// result.Type = "number"

// Check for errors
result, err := agent.ExecuteJS(ctx, "throw new Error('test')")
// result.Error = "Error: test"
```

#### Synchronization

```go
// Wait for element to appear
err := agent.WaitForSelector(ctx, "#results", 5*time.Second)

// Wait for navigation after click
agent.Click(ctx, "a.next-page")
err := agent.WaitForNavigation(ctx, 10*time.Second)

// Wait for network to settle
err := agent.WaitForNetworkIdle(ctx, 500*time.Millisecond, 10*time.Second)
```

---

## HTTP API

### Base URL

```
http://localhost:8080/api/operator
```

### Authentication

All requests require the `X-Operator-Token` header:

```
X-Operator-Token: <session-token>
```

### Endpoints

#### Pool Management

##### `POST /api/operator/acquire`

Acquire a browser instance from the pool.

**Request:**
```json
{
    "timeout_ms": 5000
}
```

**Response (200):**
```json
{
    "session_id": "browser-1709744400123456789",
    "created_at": "2025-03-06T16:00:00Z"
}
```

**Errors:**
- `503` — Pool exhausted
- `408` — Timeout waiting for instance

##### `POST /api/operator/release`

Release a browser instance back to the pool.

**Request:**
```json
{
    "session_id": "browser-1709744400123456789"
}
```

**Response (200):**
```json
{
    "released": true
}
```

##### `GET /api/operator/stats`

Get pool utilization metrics.

**Response (200):**
```json
{
    "total": 3,
    "warm": 2,
    "active": 1,
    "draining": 0,
    "failed": 0,
    "total_acquired": 42,
    "total_released": 41,
    "acquire_wait_avg_ms": 12
}
```

#### Navigation

##### `POST /api/operator/{session_id}/navigate`

```json
{
    "url": "https://example.com",
    "wait_until": "load",
    "timeout_ms": 10000,
    "referrer": "https://google.com"
}
```

##### `GET /api/operator/{session_id}/url`

**Response:**
```json
{
    "url": "https://example.com/page"
}
```

##### `POST /api/operator/{session_id}/back`
##### `POST /api/operator/{session_id}/forward`
##### `POST /api/operator/{session_id}/reload`

No request body required. Returns `200` on success.

#### Interaction

##### `POST /api/operator/{session_id}/click`

```json
{
    "selector": "#submit",
    "button": "left",
    "click_count": 1,
    "delay_ms": 0
}
```

##### `POST /api/operator/{session_id}/click-at`

```json
{
    "x": 500,
    "y": 300,
    "button": "left"
}
```

##### `POST /api/operator/{session_id}/type`

```json
{
    "selector": "#email",
    "text": "agent@operator.onl",
    "delay_ms": 50,
    "clear": true
}
```

##### `POST /api/operator/{session_id}/press`

```json
{
    "key": "Enter"
}
```

##### `POST /api/operator/{session_id}/scroll`

```json
{
    "delta_x": 0,
    "delta_y": 500
}
```

##### `POST /api/operator/{session_id}/hover`

```json
{
    "selector": ".dropdown"
}
```

##### `POST /api/operator/{session_id}/select`

```json
{
    "selector": "#country",
    "values": ["US"]
}
```

#### Observation

##### `GET /api/operator/{session_id}/screenshot`

Query parameters:
- `quality` (int, 1-100) — JPEG quality
- `full_page` (bool) — Capture full scrollable page
- `format` (string) — `jpeg` or `png`

**Response:** Binary image data with appropriate `Content-Type` header.

##### `GET /api/operator/{session_id}/dom`

Query parameters:
- `selector` (string) — CSS selector (empty = full page)

**Response:**
```json
{
    "html": "<!DOCTYPE html>..."
}
```

##### `GET /api/operator/{session_id}/text`

Query parameters:
- `selector` (string, required) — CSS selector

**Response:**
```json
{
    "text": "Welcome to Example"
}
```

##### `GET /api/operator/{session_id}/attribute`

Query parameters:
- `selector` (string, required)
- `attribute` (string, required)

**Response:**
```json
{
    "value": "https://example.com"
}
```

##### `POST /api/operator/{session_id}/query`

```json
{
    "selector": ".product-card",
    "all": true
}
```

**Response:**
```json
{
    "elements": [
        {
            "selector": ".product-card",
            "tag_name": "div",
            "text": "Product A",
            "bounding_box": {"x": 10, "y": 100, "width": 300, "height": 200},
            "visible": true,
            "attributes": {"class": "product-card", "data-id": "123"}
        }
    ]
}
```

#### JavaScript

##### `POST /api/operator/{session_id}/js`

```json
{
    "script": "document.title"
}
```

**Response:**
```json
{
    "value": "\"Example Domain\"",
    "type": "string",
    "error": ""
}
```

#### Synchronization

##### `POST /api/operator/{session_id}/wait/selector`

```json
{
    "selector": "#results",
    "timeout_ms": 5000
}
```

##### `POST /api/operator/{session_id}/wait/navigation`

```json
{
    "timeout_ms": 10000
}
```

##### `POST /api/operator/{session_id}/wait/network-idle`

```json
{
    "idle_time_ms": 500,
    "timeout_ms": 10000
}
```

---

## Health Check

##### `GET /api/health`

Returns `200` if the service is healthy.

**Response:**
```json
{
    "status": "ok",
    "pool": {
        "total": 3,
        "warm": 2,
        "active": 1
    },
    "uptime_seconds": 3600
}
```

---

## Error Format

All errors follow a consistent format:

```json
{
    "error": "selector_not_found",
    "message": "Element matching '#nonexistent' not found within 5s timeout",
    "session_id": "browser-1709744400123456789"
}
```

Common error codes:
- `session_closed` — Session has been terminated
- `timeout` — Operation exceeded deadline
- `selector_not_found` — CSS selector matched no elements
- `pool_exhausted` — No instances available
- `invalid_request` — Malformed request body
- `js_error` — JavaScript execution threw an exception
