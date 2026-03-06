# STRIPPING.md — Component Analysis for Agent-Only Builds

> **⚠️ This document is analysis only. No code has been deleted.**  
> Use this guide when building minimal agent-only images of go-browser.

## Overview

Neko was designed as a multi-user collaborative virtual browser. For Operator-OS, we need single-agent browser access only. This document identifies components that can be removed or disabled to reduce image size, attack surface, and resource consumption.

---

## 1. Chat / Messaging System

**Location:** `server/internal/plugins/chat/`  
**Files:** `config.go`, `manager.go`, `plugin.go`, `types.go` (~244 lines)  
**Client:** `client/src/components/chat.vue` (501 lines), `client/src/components/emoji.vue` (389 lines), `client/src/components/emote.vue` (87 lines), `client/src/components/emotes.vue` (192 lines)

**What it does:** Real-time text chat between connected users. Includes emoji picker, emote overlays, and message history.

**Why remove:** Agents don't chat with each other through the browser. Zero value for agent-only use.

**Estimated savings:**
- Server binary: ~15KB (plugin compiled out)
- Client bundle: ~40KB minified (chat + emoji components)
- Runtime RAM: ~2-5MB per session (message buffers, WebSocket handlers)

**Removal approach:** Remove chat plugin registration in `server/cmd/plugins.go`. Delete client components and remove from Vue router/store.

---

## 2. Multi-User Session Management

**Location:** `server/internal/member/multiuser/` (~92 lines), `server/internal/api/members/` (~3 files), `server/internal/api/sessions/`  
**Client:** `client/src/components/members.vue` (195 lines)

**What it does:** Manages multiple simultaneous users with roles (admin, user, viewer). Handles user lists, permissions, session handoff, and control arbitration.

**Why remove:** Agent-only use means exactly one controller per browser instance. Multi-user auth, role management, and member lists are unnecessary overhead.

**Estimated savings:**
- Server binary: ~10KB
- Client bundle: ~15KB minified
- Runtime RAM: ~1-3MB (session tracking, auth state per user)
- Reduced WebSocket message volume (no member join/leave broadcasts)

**Removal approach:** Replace multi-user provider with a single-session provider. Hardcode admin permissions for the sole agent connection. Remove member API endpoints.

---

## 3. Screen Sharing / Control Arbitration

**Location:** `server/internal/websocket/handler/control.go`, `server/internal/api/room/control.go`  
**Client:** `client/src/components/controls.vue` (389 lines)

**What it does:** Manages who has keyboard/mouse control in a multi-user session. Implements control request, grant, release, and force-take flows.

**Why remove:** Single agent always has full control. No arbitration needed.

**Estimated savings:**
- Server binary: ~5KB
- Client bundle: ~20KB minified
- Reduced complexity in WebSocket message handling
- Eliminates control-related race conditions

**Removal approach:** Auto-grant control to the connecting agent. Remove request/release WebSocket events.

---

## 4. File Transfer Plugin

**Location:** `server/internal/plugins/filetransfer/` (~5 files, ~400+ lines)  
**Client:** `client/src/components/files.vue` (520 lines)

**What it does:** Upload/download files between user's local machine and the virtual browser. Includes drag-and-drop UI, progress tracking.

**Why remove:** Agents interact with the browser DOM and network, not local file transfers. If file injection is needed, it's handled at the Operator-OS orchestration layer.

**Estimated savings:**
- Server binary: ~20KB (file handling, temp storage logic)
- Client bundle: ~25KB minified
- Runtime: eliminates temp file storage and cleanup goroutines
- Removes potential disk exhaustion vector

**Removal approach:** Remove plugin registration. Delete client component.

---

## 5. Client Web Application (entire frontend)

**Location:** `client/` (2.7MB source), `webpage/` (6.2MB)

**What it does:** Vue.js SPA providing the user-facing browser viewer — video element, toolbar, settings panel, connection dialog.

**Why remove:** Agents connect via the Go API or WebSocket directly. They don't need a web UI. The client adds ~15MB to the Docker image (node_modules + built assets) and requires a Node.js build step.

**Estimated savings:**
- Docker image: ~50-80MB (Node.js build layer, npm dependencies, built assets)
- Build time: ~30-60 seconds (npm install + build eliminated)
- Serves no runtime purpose for agent-only use

**Removal approach:** Skip client build stage in Dockerfile. Don't copy `/var/www` assets. Optionally keep a minimal health-check page.

---

## 6. Desktop Environment Extras

**Location:** `apps/` (596KB — 14 app configurations)

**What it does:** Pre-configured desktop applications: KDE, XFCE, VLC, Remmina, multiple browser variants (Brave, Opera, Vivaldi, etc.)

**Why remove:** Operator-OS uses Firefox ESR exclusively. Desktop environments (KDE, XFCE) add hundreds of MB. Media players and remote desktop clients are irrelevant.

**Estimated savings:**
- Docker image: ~200-800MB depending on DE (KDE ~500MB, XFCE ~200MB)
- Startup time: 2-5 seconds (DE initialization)
- RAM: 50-200MB (window manager, compositor, panel)

**Removal approach:** Use only `apps/firefox/` configuration. Build runtime without DE packages. Run Firefox directly on Xvfb with a minimal window manager (openbox or none).

---

## 7. Webpage / Landing Site

**Location:** `webpage/` (6.2MB)

**What it does:** Marketing/documentation website for neko.

**Why remove:** Not part of the browser service. Pure dead weight.

**Estimated savings:**
- Repository size: 6.2MB
- Docker image: 0 (already not included in runtime, but adds to build context)

**Removal approach:** Add to `.dockerignore`. Optionally remove from repo.

---

## 8. Legacy WebSocket Protocol

**Location:** `server/internal/http/legacy/` (~5 files)

**What it does:** Backward-compatible WebSocket handler for neko v2 clients.

**Why remove:** Operator-OS agents will use the v3 API exclusively. Legacy protocol adds code paths and potential security surface.

**Estimated savings:**
- Server binary: ~8KB
- Eliminates legacy protocol parsing and translation overhead
- Reduces WebSocket handler complexity

**Removal approach:** Remove legacy route registration in HTTP router. Delete legacy package.

---

## Summary Table

| Component | Image Savings | RAM Savings | Build Savings | Priority |
|---|---|---|---|---|
| Desktop Environments | 200-800MB | 50-200MB | — | 🔴 Critical |
| Client Web App | 50-80MB | — | 30-60s | 🔴 Critical |
| Webpage | 6.2MB (context) | — | — | 🟡 Easy win |
| Chat Plugin | ~55KB | 2-5MB | — | 🟢 Clean |
| File Transfer | ~45KB | ~2MB | — | 🟢 Clean |
| Multi-User Sessions | ~25KB | 1-3MB | — | 🟢 Clean |
| Control Arbitration | ~25KB | — | — | 🟢 Clean |
| Legacy Protocol | ~8KB | — | — | 🟢 Clean |

**Total potential savings:** ~300-900MB Docker image, 50-210MB runtime RAM

---

## Recommended Stripping Order

1. **Desktop environments** → Biggest win by far. Use Firefox on bare Xvfb.
2. **Client web app** → Skip entirely in Dockerfile. Agents don't need a UI.
3. **Chat + File Transfer plugins** → Remove plugin registrations.
4. **Multi-user + Control** → Replace with single-agent session model.
5. **Legacy protocol** → Remove after confirming no internal dependencies.
6. **Webpage** → Add to `.dockerignore`.

---

*This analysis was performed against the neko upstream codebase as of the initial fork. Line counts and sizes are approximate.*
