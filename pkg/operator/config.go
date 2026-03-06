// Package operator provides the Operator-OS integration layer for go-browser.
// It defines configuration profiles, resource limits, and hardware tiers
// that map to Operator-OS deployment targets.
package operator

import (
	"fmt"
	"time"
)

// Tier represents a hardware resource tier for browser instances.
// Each tier defines CPU, memory, and resolution constraints that
// correspond to Operator-OS compute classes.
type Tier string

const (
	// TierNano is the minimal tier for simple page loads and light scraping.
	// 256MB RAM, 0.5 CPU, 1024x768 resolution.
	TierNano Tier = "nano"

	// TierStandard is the default tier for general browsing tasks.
	// 1GB RAM, 1.0 CPU, 1280x720 resolution.
	TierStandard Tier = "standard"

	// TierPro is for complex single-page apps and heavy JavaScript sites.
	// 2GB RAM, 2.0 CPU, 1920x1080 resolution.
	TierPro Tier = "pro"

	// TierScale is for multi-tab, long-running sessions with high resource needs.
	// 8GB RAM, 4.0 CPU, 1920x1080 resolution.
	TierScale Tier = "scale"
)

// Resolution defines a screen resolution for the virtual display.
type Resolution struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (r Resolution) String() string {
	return fmt.Sprintf("%dx%d", r.Width, r.Height)
}

// ResourceLimits defines the compute constraints for a browser instance.
type ResourceLimits struct {
	// MaxMemoryMB is the memory limit in megabytes.
	MaxMemoryMB int `json:"max_memory_mb"`

	// CPUShares is the relative CPU weight (1.0 = one full core).
	CPUShares float64 `json:"cpu_shares"`

	// Resolution is the virtual display resolution.
	Resolution Resolution `json:"resolution"`

	// MaxTabs is the maximum number of browser tabs allowed.
	MaxTabs int `json:"max_tabs"`

	// ShmSizeMB is the shared memory size for the browser process.
	// Firefox requires adequate /dev/shm to avoid crashes.
	ShmSizeMB int `json:"shm_size_mb"`
}

// TierProfiles maps each tier to its resource limits.
var TierProfiles = map[Tier]ResourceLimits{
	TierNano: {
		MaxMemoryMB: 256,
		CPUShares:   0.5,
		Resolution:  Resolution{1024, 768},
		MaxTabs:     1,
		ShmSizeMB:   256,
	},
	TierStandard: {
		MaxMemoryMB: 1024,
		CPUShares:   1.0,
		Resolution:  Resolution{1280, 720},
		MaxTabs:     3,
		ShmSizeMB:   512,
	},
	TierPro: {
		MaxMemoryMB: 2048,
		CPUShares:   2.0,
		Resolution:  Resolution{1920, 1080},
		MaxTabs:     8,
		ShmSizeMB:   1024,
	},
	TierScale: {
		MaxMemoryMB: 8192,
		CPUShares:   4.0,
		Resolution:  Resolution{1920, 1080},
		MaxTabs:     20,
		ShmSizeMB:   2048,
	},
}

// Config holds the complete configuration for an Operator-OS browser service.
type Config struct {
	// Tier determines the resource profile for browser instances.
	Tier Tier `json:"tier"`

	// PoolSize is the number of warm browser instances to maintain.
	PoolSize int `json:"pool_size"`

	// BindAddress is the HTTP/WebSocket listen address.
	BindAddress string `json:"bind_address"`

	// HealthCheckInterval is the interval between pool health checks.
	HealthCheckInterval time.Duration `json:"health_check_interval"`

	// MaxSessionTTL is the maximum lifetime of a browser session
	// before it is forcibly recycled.
	MaxSessionTTL time.Duration `json:"max_session_ttl"`

	// ScreenshotQuality is the JPEG quality for screenshots (1-100).
	ScreenshotQuality int `json:"screenshot_quality"`

	// UserAgent overrides the browser's default user agent string.
	// If empty, the browser's built-in user agent is used (recommended
	// for anti-detection).
	UserAgent string `json:"user_agent,omitempty"`

	// ProxyURL is an optional HTTP/SOCKS proxy for browser traffic.
	ProxyURL string `json:"proxy_url,omitempty"`

	// EnableWebRTC controls whether WebRTC streaming is enabled.
	// Disable for screenshot-only agent workflows to save bandwidth.
	EnableWebRTC bool `json:"enable_webrtc"`
}

// DefaultConfig returns a Config with sensible defaults for the given tier.
func DefaultConfig(tier Tier) Config {
	if tier == "" {
		tier = TierStandard
	}
	return Config{
		Tier:                tier,
		PoolSize:            1,
		BindAddress:         ":8080",
		HealthCheckInterval: 30 * time.Second,
		MaxSessionTTL:       30 * time.Minute,
		ScreenshotQuality:   80,
		EnableWebRTC:        true,
	}
}

// Validate checks that the configuration is internally consistent.
func (c *Config) Validate() error {
	if _, ok := TierProfiles[c.Tier]; !ok {
		return fmt.Errorf("unknown tier: %q (valid: nano, standard, pro, scale)", c.Tier)
	}
	if c.PoolSize < 1 {
		return fmt.Errorf("pool_size must be >= 1, got %d", c.PoolSize)
	}
	if c.ScreenshotQuality < 1 || c.ScreenshotQuality > 100 {
		return fmt.Errorf("screenshot_quality must be 1-100, got %d", c.ScreenshotQuality)
	}
	if c.MaxSessionTTL < 1*time.Minute {
		return fmt.Errorf("max_session_ttl must be >= 1m, got %s", c.MaxSessionTTL)
	}
	return nil
}

// ResourceLimits returns the resource limits for this config's tier.
func (c *Config) ResourceLimits() ResourceLimits {
	return TierProfiles[c.Tier]
}
