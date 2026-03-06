package operator

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Pool errors.
var (
	// ErrPoolExhausted is returned when no browser instances are available
	// and the pool has reached its maximum size.
	ErrPoolExhausted = errors.New("browser pool exhausted: no instances available")

	// ErrPoolClosed is returned when operations are attempted on a stopped pool.
	ErrPoolClosed = errors.New("browser pool is closed")

	// ErrInstanceUnhealthy is returned when a health check fails.
	ErrInstanceUnhealthy = errors.New("browser instance failed health check")
)

// InstanceState represents the lifecycle state of a browser instance.
type InstanceState int

const (
	// InstanceWarm is a pre-initialized instance ready for immediate use.
	InstanceWarm InstanceState = iota

	// InstanceActive is an instance currently in use by an agent.
	InstanceActive

	// InstanceDraining is an instance being shut down after session end.
	InstanceDraining

	// InstanceFailed is an instance that failed a health check.
	InstanceFailed
)

func (s InstanceState) String() string {
	switch s {
	case InstanceWarm:
		return "warm"
	case InstanceActive:
		return "active"
	case InstanceDraining:
		return "draining"
	case InstanceFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// Instance represents a managed browser instance in the pool.
type Instance struct {
	// ID is the unique identifier for this instance.
	ID string `json:"id"`

	// State is the current lifecycle state.
	State InstanceState `json:"state"`

	// Agent is the agent interface for this instance.
	// Only available when State is InstanceActive.
	Agent Agent `json:"-"`

	// CreatedAt is when the instance was initialized.
	CreatedAt time.Time `json:"created_at"`

	// LastHealthCheck is when the last successful health check completed.
	LastHealthCheck time.Time `json:"last_health_check"`

	// SessionStartedAt is when the current session began.
	// Zero value if no active session.
	SessionStartedAt time.Time `json:"session_started_at,omitempty"`
}

// PoolStats contains pool utilization metrics.
type PoolStats struct {
	// Total is the total number of instances (all states).
	Total int `json:"total"`

	// Warm is the number of instances ready for immediate use.
	Warm int `json:"warm"`

	// Active is the number of instances currently serving agents.
	Active int `json:"active"`

	// Draining is the number of instances being recycled.
	Draining int `json:"draining"`

	// Failed is the number of instances that failed health checks.
	Failed int `json:"failed"`

	// AcquireWaitAvg is the average time agents wait to acquire an instance.
	AcquireWaitAvg time.Duration `json:"acquire_wait_avg"`

	// TotalAcquired is the total number of successful acquisitions.
	TotalAcquired int64 `json:"total_acquired"`

	// TotalReleased is the total number of releases.
	TotalReleased int64 `json:"total_released"`

	// TotalHealthChecks is the total number of health checks performed.
	TotalHealthChecks int64 `json:"total_health_checks"`

	// TotalHealthFailures is the total number of failed health checks.
	TotalHealthFailures int64 `json:"total_health_failures"`
}

// Pool manages a pool of browser instances for agent use.
// It maintains warm instances for fast acquisition, performs
// periodic health checks, and enforces session TTL limits.
//
// Usage:
//
//	pool := operator.NewPool(cfg)
//	pool.Start(ctx)
//	defer pool.Stop(ctx)
//
//	instance, err := pool.Acquire(ctx)
//	defer pool.Release(instance)
//	instance.Agent.Navigate(ctx, "https://example.com")
type Pool struct {
	config    *Config
	mu        sync.RWMutex
	instances map[string]*Instance
	warmCh    chan *Instance // buffered channel of warm instances
	stats     PoolStats
	closed    bool
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

// NewPool creates a new browser instance pool with the given configuration.
// Call Start() to initialize warm instances and begin health checking.
func NewPool(cfg *Config) *Pool {
	return &Pool{
		config:    cfg,
		instances: make(map[string]*Instance),
		warmCh:    make(chan *Instance, cfg.PoolSize),
		stopCh:    make(chan struct{}),
	}
}

// Start initializes the pool by creating warm browser instances
// and starting the health check loop.
func (p *Pool) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return ErrPoolClosed
	}

	// Initialize warm instances
	for i := 0; i < p.config.PoolSize; i++ {
		instance, err := p.createInstance(ctx)
		if err != nil {
			return fmt.Errorf("failed to create warm instance %d: %w", i, err)
		}
		p.instances[instance.ID] = instance
		p.warmCh <- instance
	}

	// Start health check loop
	p.wg.Add(1)
	go p.healthCheckLoop()

	// Start TTL enforcement loop
	p.wg.Add(1)
	go p.ttlEnforcementLoop()

	return nil
}

// Stop gracefully shuts down the pool, draining all active sessions
// and terminating browser instances.
func (p *Pool) Stop(ctx context.Context) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrPoolClosed
	}
	p.closed = true
	close(p.stopCh)
	p.mu.Unlock()

	// Wait for background goroutines
	p.wg.Wait()

	// Terminate all instances
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, inst := range p.instances {
		if inst.Agent != nil {
			_ = inst.Agent.Close(ctx)
		}
		delete(p.instances, id)
	}

	return nil
}

// Acquire obtains a browser instance from the pool.
// If a warm instance is available, it is returned immediately.
// Otherwise, blocks until one becomes available or ctx is cancelled.
func (p *Pool) Acquire(ctx context.Context) (*Instance, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, ErrPoolClosed
	}
	p.mu.RUnlock()

	select {
	case instance := <-p.warmCh:
		p.mu.Lock()
		instance.State = InstanceActive
		instance.SessionStartedAt = time.Now()
		instance.Agent = newAgent(instance.ID, p.config)
		p.stats.TotalAcquired++
		p.mu.Unlock()
		return instance, nil

	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %v", ErrPoolExhausted, ctx.Err())
	}
}

// Release returns a browser instance to the pool.
// The instance is recycled: the current session is closed and
// a fresh warm instance is created to replace it.
func (p *Pool) Release(instance *Instance) {
	if instance == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}

	// Close the agent session
	if instance.Agent != nil {
		_ = instance.Agent.Close(context.Background())
	}

	// Mark as draining
	instance.State = InstanceDraining
	instance.Agent = nil
	p.stats.TotalReleased++

	// Recycle: create a new warm instance asynchronously
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		newInst, err := p.createInstance(ctx)
		if err != nil {
			// Log error, instance count will be reduced
			return
		}

		p.mu.Lock()
		// Remove old instance
		delete(p.instances, instance.ID)
		// Add new warm instance
		p.instances[newInst.ID] = newInst
		p.mu.Unlock()

		// Make available
		select {
		case p.warmCh <- newInst:
		default:
			// Channel full, should not happen with correct pool sizing
		}
	}()
}

// Stats returns current pool utilization metrics.
func (p *Pool) Stats() PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	stats := p.stats
	stats.Total = len(p.instances)
	stats.Warm = 0
	stats.Active = 0
	stats.Draining = 0
	stats.Failed = 0

	for _, inst := range p.instances {
		switch inst.State {
		case InstanceWarm:
			stats.Warm++
		case InstanceActive:
			stats.Active++
		case InstanceDraining:
			stats.Draining++
		case InstanceFailed:
			stats.Failed++
		}
	}

	return stats
}

// createInstance initializes a new browser instance.
func (p *Pool) createInstance(ctx context.Context) (*Instance, error) {
	// TODO: Implementation:
	// 1. Start Xvfb with resolution from tier profile
	// 2. Start Firefox ESR with remote debugging enabled
	// 3. Wait for browser to be ready (health check)
	// 4. Return warm instance

	id := fmt.Sprintf("browser-%d", time.Now().UnixNano())
	return &Instance{
		ID:             id,
		State:          InstanceWarm,
		CreatedAt:      time.Now(),
		LastHealthCheck: time.Now(),
	}, nil
}

// healthCheckLoop periodically checks instance health.
func (p *Pool) healthCheckLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.runHealthChecks()
		case <-p.stopCh:
			return
		}
	}
}

// ttlEnforcementLoop terminates sessions that exceed MaxSessionTTL.
func (p *Pool) ttlEnforcementLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.enforceSessionTTL()
		case <-p.stopCh:
			return
		}
	}
}

// runHealthChecks checks all instances and marks unhealthy ones.
func (p *Pool) runHealthChecks() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, inst := range p.instances {
		if inst.State == InstanceDraining {
			continue
		}

		p.stats.TotalHealthChecks++

		// TODO: Actual health check implementation:
		// 1. Verify Xvfb is running (check display)
		// 2. Verify Firefox process is alive
		// 3. Verify remote debug port is responsive
		// 4. Optionally check memory usage against tier limits

		healthy := true // placeholder
		if healthy {
			inst.LastHealthCheck = time.Now()
		} else {
			inst.State = InstanceFailed
			p.stats.TotalHealthFailures++
		}
	}
}

// enforceSessionTTL terminates sessions that exceed the configured TTL.
func (p *Pool) enforceSessionTTL() {
	p.mu.RLock()
	var expired []*Instance
	for _, inst := range p.instances {
		if inst.State == InstanceActive && !inst.SessionStartedAt.IsZero() {
			if time.Since(inst.SessionStartedAt) > p.config.MaxSessionTTL {
				expired = append(expired, inst)
			}
		}
	}
	p.mu.RUnlock()

	for _, inst := range expired {
		p.Release(inst)
	}
}
