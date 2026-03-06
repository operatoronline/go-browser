# Architecture — go-browser in Operator-OS

## System Overview

go-browser is a service in the Operator-OS ecosystem that provides AI agents with real, non-headless browser access. It sits between the agent orchestration layer and the actual browser process, managing virtual displays, input injection, and visual capture.

```
┌──────────────────────────────────────────────────────────┐
│                    OPERATOR-OS HOST                       │
│                    (27MB Go binary)                       │
│                                                          │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐  │
│  │   Agent A    │  │   Agent B    │  │    Agent C      │  │
│  │  (browsing)  │  │  (scraping)  │  │  (form-fill)    │  │
│  └──────┬───────┘  └──────┬───────┘  └───────┬─────────┘  │
│         │                 │                  │            │
│         └─────────────────┼──────────────────┘            │
│                           │                              │
│                    gRPC / HTTP API                        │
│                           │                              │
│  ┌────────────────────────▼───────────────────────────┐  │
│  │              go-browser Pool Manager                │  │
│  │                                                    │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐        │  │
│  │  │ Instance │  │ Instance │  │ Instance │  ...    │  │
│  │  │  (warm)  │  │ (active) │  │  (warm)  │        │  │
│  │  └──────────┘  └──────────┘  └──────────┘        │  │
│  │                                                    │  │
│  │  Health Checks │ TTL Enforcement │ Recycling       │  │
│  └────────────────────────────────────────────────────┘  │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

## Component Detail

### Browser Instance Stack

Each browser instance is an isolated environment with its own virtual display:

```
┌─────────────────────────────────┐
│         Browser Instance         │
│                                 │
│  ┌───────────────────────────┐  │
│  │      Firefox ESR          │  │
│  │  (remote debug :9222)     │  │
│  │  ┌─────────────────────┐  │  │
│  │  │   Web Content       │  │  │
│  │  │   (agent target)    │  │  │
│  │  └─────────────────────┘  │  │
│  └────────────┬──────────────┘  │
│               │ renders to      │
│  ┌────────────▼──────────────┐  │
│  │    Xvfb Virtual Display   │  │
│  │    (e.g. :99, 1280x720)  │  │
│  └────────────┬──────────────┘  │
│               │                 │
│  ┌────────────▼──────────────┐  │
│  │    Capture Pipeline       │  │
│  │  ┌──────┐  ┌───────────┐ │  │
│  │  │ X11  │  │ GStreamer  │ │  │
│  │  │ grab │  │  WebRTC    │ │  │
│  │  └──────┘  └───────────┘ │  │
│  └───────────────────────────┘  │
│                                 │
│  ┌───────────────────────────┐  │
│  │    Input Injection        │  │
│  │  xorg: mouse + keyboard   │  │
│  │  (X11 Test Extension)     │  │
│  └───────────────────────────┘  │
└─────────────────────────────────┘
```

### Agent API Request Flow

```
Agent                Pool              Instance            Firefox
  │                   │                   │                   │
  │── Acquire() ─────►│                   │                   │
  │◄── Instance ──────│                   │                   │
  │                   │                   │                   │
  │── Navigate(url) ─────────────────────►│                   │
  │                   │                   │── JS: location ──►│
  │                   │                   │◄── load event ────│
  │◄── ok ───────────────────────────────│                   │
  │                   │                   │                   │
  │── Click(sel) ────────────────────────►│                   │
  │                   │                   │── JS: getBCR() ──►│
  │                   │                   │◄── {x,y,w,h} ────│
  │                   │                   │── X11: click ────►│
  │◄── ok ───────────────────────────────│                   │
  │                   │                   │                   │
  │── Screenshot() ──────────────────────►│                   │
  │                   │                   │── X11: grab ─────►│
  │                   │                   │◄── pixels ────────│
  │◄── []byte (JPEG) ───────────────────│                   │
  │                   │                   │                   │
  │── Release() ─────►│                   │                   │
  │                   │── drain + recycle►│                   │
  │                   │                   │                   │
```

## Key Design Decisions

### Why Not Headless?

Headless browsers (Chrome `--headless`, Puppeteer, Playwright) are trivially detectable:

1. **Navigator properties**: `navigator.webdriver = true`, missing plugins
2. **Rendering differences**: No GPU compositing, different font rendering
3. **Behavioral signals**: Instant page loads, no viewport scrolling events
4. **CDP detection**: Sites detect Chrome DevTools Protocol connections

go-browser runs a **real browser on a real display**. There is no headless mode. The browser has no idea it's being controlled by an agent — it renders to what it thinks is a physical monitor.

### Why Firefox ESR?

- **Stability**: ESR releases are maintained for ~1 year with security patches only
- **Fingerprint diversity**: Most automation tools use Chromium. Firefox stands out less.
- **Marionette protocol**: Native remote control without CDP detection vectors
- **Memory efficiency**: Lower baseline than Chromium for equivalent workloads
- **Open source**: No licensing concerns

### Why Connection Pooling?

Browser cold start takes 2-5 seconds (Xvfb + Firefox + initial page load). For agent workflows that spawn frequently, this latency compounds. The pool maintains warm instances:

- **Warm instances**: Pre-started, idle, ready in <100ms
- **Recycling**: After release, instances are drained and replaced (fresh browser state)
- **Health checks**: Periodic verification that browser processes are alive
- **TTL enforcement**: Long-running sessions are forcibly recycled to prevent resource leaks

### Resource Tiers

Operator-OS deployments range from edge devices to cloud servers. Tiers map agent workload to resource allocation:

```
┌──────────┬────────┬──────┬────────────┬──────────────────────────┐
│   Tier   │  RAM   │ CPU  │ Resolution │       Use Case           │
├──────────┼────────┼──────┼────────────┼──────────────────────────┤
│  Nano    │ 256MB  │ 0.5  │ 1024×768   │ Static pages, scraping   │
│ Standard │  1GB   │ 1.0  │ 1280×720   │ General browsing         │
│   Pro    │  2GB   │ 2.0  │ 1920×1080  │ Complex SPAs             │
│  Scale   │  8GB   │ 4.0  │ 1920×1080  │ Multi-tab, long sessions │
└──────────┴────────┴──────┴────────────┴──────────────────────────┘
```

## Package Structure

```
go-browser/
├── pkg/operator/           # Operator-OS integration layer
│   ├── agent.go            # Agent interface (Navigate, Click, Type, etc.)
│   ├── pool.go             # Connection pool manager
│   └── config.go           # Tier profiles, resource limits
├── server/                 # Upstream neko server (Go)
│   ├── cmd/                # CLI entry points
│   ├── internal/           # Core server logic
│   │   ├── api/            # HTTP REST API
│   │   ├── capture/        # Screen capture pipeline
│   │   ├── config/         # Server configuration
│   │   ├── desktop/        # X11 desktop management
│   │   ├── http/           # HTTP server + router
│   │   ├── member/         # User management
│   │   ├── plugins/        # Chat, file transfer
│   │   ├── session/        # Session lifecycle
│   │   ├── webrtc/         # WebRTC streaming
│   │   └── websocket/      # WebSocket handlers
│   └── pkg/                # Shared libraries
│       ├── types/          # Core type definitions
│       ├── xorg/           # X11 input injection
│       └── utils/          # Utility functions
├── client/                 # Vue.js frontend (optional for agents)
├── apps/                   # Desktop app configurations
├── runtime/                # Runtime scripts
├── Dockerfile.operator     # Optimized Docker build
├── STRIPPING.md            # Component removal guide
└── docs/
    ├── ARCHITECTURE.md     # This file
    └── API.md              # Agent API specification
```

## Integration with Operator-OS

go-browser is deployed as a Docker container managed by the Operator-OS orchestrator:

```
Operator-OS Binary (27MB)
    │
    ├── Agent Runtime
    │   └── Spawns agents with browser access
    │
    ├── Service Manager
    │   └── Manages go-browser container lifecycle
    │       ├── docker run operatoronline/go-browser
    │       ├── Health monitoring
    │       └── Auto-restart on failure
    │
    └── Resource Governor
        └── Maps agent tier → container resource limits
            ├── --memory (from tier profile)
            ├── --cpus (from tier profile)
            └── --shm-size (from tier profile)
```

The orchestrator never touches the browser directly. It:
1. Starts go-browser containers per tier
2. Hands agents the pool endpoint URL
3. Agents acquire/release instances via the API
4. Monitors container health externally

## Security Model

- **Process isolation**: Each browser instance runs in its own display namespace
- **Network control**: Proxy support for traffic routing/monitoring
- **Session TTL**: Automatic cleanup prevents resource exhaustion
- **No persistence**: Browser state is destroyed on release (no cookies/history leak)
- **Non-root**: Browser process runs as unprivileged user
- **Anti-detection**: No headless flags, real GPU rendering, human-like input timing
