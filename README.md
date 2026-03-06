<p align="center">
  <img src="https://operator.onl/assets/logo.svg" width="120" alt="Operator OS" />
</p>

<h1 align="center">go-browser</h1>

<p align="center">
  <strong>Real browser access for AI agents — undetectable, performant, pooled.</strong>
</p>

<p align="center">
  <a href="https://github.com/operatoronline/go-browser/actions"><img src="https://img.shields.io/github/actions/workflow/status/operatoronline/go-browser/ci.yml?branch=main&style=flat-square" alt="CI"></a>
  <a href="https://github.com/operatoronline/go-browser/releases"><img src="https://img.shields.io/github/v/release/operatoronline/go-browser?style=flat-square" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue?style=flat-square" alt="License"></a>
  <a href="https://hub.docker.com/r/operatoronline/go-browser"><img src="https://img.shields.io/docker/image-size/operatoronline/go-browser?style=flat-square" alt="Docker Size"></a>
</p>

---

## What is go-browser?

**go-browser** is the browser service for [Operator-OS](https://operator.onl) — an ultra-efficient AI agent operating system. It provides agents with real, GPU-accelerated browser instances running Firefox ESR in a virtual display, streamed via WebRTC.

Unlike headless browsers (Puppeteer, Playwright), go-browser runs a **real desktop browser** with:

- ✅ Full GPU rendering pipeline — no headless detection signatures
- ✅ Real mouse/keyboard input via X11 — human-identical interaction patterns
- ✅ WebRTC streaming — low-latency visual feedback for agent observation
- ✅ Connection pooling — warm browser instances ready in <100ms
- ✅ Per-agent isolation — each agent gets a dedicated browser context
- ✅ Tiered resource profiles — from Nano (256MB) to Scale (8GB+)

## Architecture

```
┌─────────────────────────────────────┐
│           Operator-OS Agent         │
│         (27MB Go binary)            │
└──────────────┬──────────────────────┘
               │ gRPC / HTTP
┌──────────────▼──────────────────────┐
│          go-browser Pool            │
│  ┌─────────┐ ┌─────────┐ ┌───────┐ │
│  │ Firefox │ │ Firefox │ │  ...  │ │
│  │ + Xvfb  │ │ + Xvfb  │ │       │ │
│  └─────────┘ └─────────┘ └───────┘ │
│         WebRTC / Screenshots        │
└─────────────────────────────────────┘
```

## Quick Start

### Docker (recommended)

```bash
docker run -d \
  --name go-browser \
  -p 8080:8080 \
  -e OPERATOR_TIER=standard \
  -e OPERATOR_POOL_SIZE=3 \
  --shm-size=2g \
  operatoronline/go-browser:latest
```

### Docker Compose

```yaml
version: "3.8"
services:
  go-browser:
    image: operatoronline/go-browser:latest
    ports:
      - "8080:8080"
    environment:
      OPERATOR_TIER: standard
      OPERATOR_POOL_SIZE: 3
    shm_size: 2g
    restart: unless-stopped
```

### Build from Source

```bash
# Build the Operator-optimized image
docker build -f Dockerfile.operator -t go-browser .

# Or use the build script for development
./build
```

## Configuration

| Environment Variable | Default | Description |
|---|---|---|
| `OPERATOR_TIER` | `standard` | Resource tier: `nano`, `standard`, `pro`, `scale` |
| `OPERATOR_POOL_SIZE` | `1` | Number of warm browser instances |
| `OPERATOR_HEALTH_INTERVAL` | `30s` | Health check interval |
| `OPERATOR_SCREENSHOT_QUALITY` | `80` | JPEG quality for screenshots (1-100) |
| `OPERATOR_MAX_SESSION_TTL` | `30m` | Maximum session lifetime |
| `NEKO_BIND` | `:8080` | HTTP/WebSocket bind address |

### Resource Tiers

| Tier | RAM | CPU | Resolution | Use Case |
|---|---|---|---|---|
| **Nano** | 256MB | 0.5 | 1024×768 | Simple page loads, scraping |
| **Standard** | 1GB | 1.0 | 1280×720 | General browsing, form fills |
| **Pro** | 2GB | 2.0 | 1920×1080 | Complex SPAs, heavy JS |
| **Scale** | 8GB | 4.0 | 1920×1080 | Multi-tab, long sessions |

## Agent API

```go
import "github.com/operatoronline/go-browser/pkg/operator"

// Acquire a browser instance from the pool
instance, err := pool.Acquire(ctx)
defer pool.Release(instance)

// Navigate and interact
instance.Navigate(ctx, "https://example.com")
instance.WaitForSelector(ctx, "#login-form", 5*time.Second)
instance.Type(ctx, "#email", "agent@operator.onl")
instance.Click(ctx, "#submit")

// Observe
screenshot, err := instance.Screenshot(ctx)
dom, err := instance.GetDOM(ctx)
result, err := instance.ExecuteJS(ctx, "document.title")
```

See [docs/API.md](docs/API.md) for the full specification.

## Documentation

- [Architecture](docs/ARCHITECTURE.md) — System design and component overview
- [API Reference](docs/API.md) — Agent-facing API specification
- [Stripping Guide](STRIPPING.md) — Component analysis for minimal builds

## Upstream

go-browser is a fork of [neko](https://github.com/m1k1o/neko) by [m1k1o](https://github.com/m1k1o), licensed under Apache 2.0. We are grateful for the excellent foundation neko provides for virtual browser infrastructure.

Key modifications from upstream:
- Agent-optimized API layer (`pkg/operator/`)
- Connection pooling and resource management
- Hardware-tiered configuration profiles
- Stripped collaborative features for single-agent use
- Optimized Docker image for Operator-OS deployment

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.

Original work Copyright (c) 2020 m1k1o  
Modified work Copyright (c) 2025 Operator Online

---

<p align="center">
  Part of the <a href="https://operator.onl">Operator-OS</a> ecosystem
</p>
