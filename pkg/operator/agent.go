package operator

import (
	"context"
	"errors"
	"image"
	"time"
)

// ErrSessionClosed is returned when operations are attempted on a closed session.
var ErrSessionClosed = errors.New("browser session is closed")

// ErrTimeout is returned when an operation exceeds its deadline.
var ErrTimeout = errors.New("operation timed out")

// ErrSelectorNotFound is returned when WaitForSelector cannot find the element.
var ErrSelectorNotFound = errors.New("selector not found within timeout")

// Point represents an x,y coordinate on the virtual display.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// ElementInfo describes a DOM element returned by query operations.
type ElementInfo struct {
	// Selector is the CSS selector that matched this element.
	Selector string `json:"selector"`

	// TagName is the element's HTML tag (e.g., "div", "input").
	TagName string `json:"tag_name"`

	// Text is the visible text content of the element.
	Text string `json:"text,omitempty"`

	// BoundingBox is the element's position and size on screen.
	BoundingBox image.Rectangle `json:"bounding_box"`

	// Attributes contains the element's HTML attributes.
	Attributes map[string]string `json:"attributes,omitempty"`

	// Visible indicates whether the element is displayed.
	Visible bool `json:"visible"`
}

// JSResult holds the result of a JavaScript execution.
type JSResult struct {
	// Value is the JSON-serialized return value.
	Value string `json:"value"`

	// Type is the JavaScript type of the return value.
	Type string `json:"type"`

	// Error is set if the script threw an exception.
	Error string `json:"error,omitempty"`
}

// NavigateOptions configures navigation behavior.
type NavigateOptions struct {
	// WaitUntil specifies the navigation completion condition.
	// Valid values: "load", "domcontentloaded", "networkidle".
	WaitUntil string `json:"wait_until,omitempty"`

	// Timeout overrides the default navigation timeout.
	Timeout time.Duration `json:"timeout,omitempty"`

	// Referrer sets the Referer header for the navigation.
	Referrer string `json:"referrer,omitempty"`
}

// ScreenshotOptions configures screenshot capture.
type ScreenshotOptions struct {
	// Quality is the JPEG quality (1-100). 0 uses the config default.
	Quality int `json:"quality,omitempty"`

	// FullPage captures the entire scrollable page, not just the viewport.
	FullPage bool `json:"full_page,omitempty"`

	// Clip restricts the screenshot to a specific region.
	Clip *image.Rectangle `json:"clip,omitempty"`

	// Format is the image format: "jpeg" (default) or "png".
	Format string `json:"format,omitempty"`
}

// ClickOptions configures click behavior.
type ClickOptions struct {
	// Button is the mouse button: "left" (default), "right", "middle".
	Button string `json:"button,omitempty"`

	// ClickCount is the number of clicks (1=click, 2=double-click).
	ClickCount int `json:"click_count,omitempty"`

	// Delay is the time between mousedown and mouseup.
	Delay time.Duration `json:"delay,omitempty"`
}

// TypeOptions configures text input behavior.
type TypeOptions struct {
	// Delay is the time between keystrokes, simulating human typing.
	Delay time.Duration `json:"delay,omitempty"`

	// Clear empties the field before typing.
	Clear bool `json:"clear,omitempty"`
}

// Agent defines the interface for programmatic browser control.
// This is the primary API that Operator-OS agents use to interact
// with browser instances.
//
// All methods accept a context for cancellation and timeout control.
// Operations on a closed session return ErrSessionClosed.
type Agent interface {
	// --- Navigation ---

	// Navigate loads the given URL in the browser.
	// Blocks until the page reaches the specified load state
	// (default: "load").
	Navigate(ctx context.Context, url string, opts ...NavigateOptions) error

	// CurrentURL returns the URL of the currently loaded page.
	CurrentURL(ctx context.Context) (string, error)

	// GoBack navigates to the previous page in history.
	GoBack(ctx context.Context) error

	// GoForward navigates to the next page in history.
	GoForward(ctx context.Context) error

	// Reload reloads the current page.
	Reload(ctx context.Context) error

	// --- Interaction ---

	// Click clicks on the element matching the CSS selector.
	// The element is scrolled into view before clicking.
	Click(ctx context.Context, selector string, opts ...ClickOptions) error

	// ClickAt clicks at the specified screen coordinates.
	ClickAt(ctx context.Context, point Point, opts ...ClickOptions) error

	// Type types text into the element matching the CSS selector.
	// The element is focused before typing begins.
	Type(ctx context.Context, selector string, text string, opts ...TypeOptions) error

	// Press sends a keyboard key press (e.g., "Enter", "Tab", "Escape").
	// Key names follow the Web API KeyboardEvent.key specification.
	Press(ctx context.Context, key string) error

	// Scroll scrolls the page by the given delta (pixels).
	// Positive deltaY scrolls down, negative scrolls up.
	Scroll(ctx context.Context, deltaX, deltaY int) error

	// Hover moves the mouse over the element matching the CSS selector.
	Hover(ctx context.Context, selector string) error

	// SelectOption selects an option in a <select> element by value.
	SelectOption(ctx context.Context, selector string, values ...string) error

	// --- Observation ---

	// Screenshot captures the current viewport as an image.
	Screenshot(ctx context.Context, opts ...ScreenshotOptions) ([]byte, error)

	// GetDOM returns the page's current HTML content.
	// If selector is empty, returns the full document.
	// If selector is provided, returns the outerHTML of matching elements.
	GetDOM(ctx context.Context, selector string) (string, error)

	// GetText returns the visible text content of the element
	// matching the CSS selector.
	GetText(ctx context.Context, selector string) (string, error)

	// GetAttribute returns the value of an attribute on the element
	// matching the CSS selector.
	GetAttribute(ctx context.Context, selector string, attribute string) (string, error)

	// QuerySelector returns information about the first element
	// matching the CSS selector, or nil if not found.
	QuerySelector(ctx context.Context, selector string) (*ElementInfo, error)

	// QuerySelectorAll returns information about all elements
	// matching the CSS selector.
	QuerySelectorAll(ctx context.Context, selector string) ([]ElementInfo, error)

	// --- JavaScript ---

	// ExecuteJS executes JavaScript in the page context and returns the result.
	// The script runs in the global scope of the main frame.
	ExecuteJS(ctx context.Context, script string) (*JSResult, error)

	// --- Synchronization ---

	// WaitForSelector waits for an element matching the CSS selector
	// to appear in the DOM and become visible.
	WaitForSelector(ctx context.Context, selector string, timeout time.Duration) error

	// WaitForNavigation waits for the next navigation to complete.
	// Useful after clicking a link that triggers a page load.
	WaitForNavigation(ctx context.Context, timeout time.Duration) error

	// WaitForNetworkIdle waits until there are no network requests
	// for the specified duration.
	WaitForNetworkIdle(ctx context.Context, idleTime time.Duration, timeout time.Duration) error

	// --- Session ---

	// SessionID returns the unique identifier for this browser session.
	SessionID() string

	// Close terminates the browser session and releases resources.
	// After Close, all operations return ErrSessionClosed.
	Close(ctx context.Context) error
}

// agentImpl is the concrete implementation of the Agent interface.
// It communicates with the underlying neko browser instance via
// WebSocket and X11 input injection.
type agentImpl struct {
	sessionID string
	config    *Config
	closed    bool
}

// newAgent creates a new Agent connected to a browser instance.
// This is called internally by the Pool when acquiring an instance.
func newAgent(sessionID string, cfg *Config) Agent {
	return &agentImpl{
		sessionID: sessionID,
		config:    cfg,
	}
}

// SessionID returns the unique identifier for this browser session.
func (a *agentImpl) SessionID() string {
	return a.sessionID
}

// Navigate loads the given URL. Implementation delegates to neko's
// desktop manager via JavaScript injection for URL navigation.
func (a *agentImpl) Navigate(ctx context.Context, url string, opts ...NavigateOptions) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Implement via neko WebSocket command or ExecuteJS
	// 1. Send navigation command to browser
	// 2. Wait for load event based on opts.WaitUntil
	// 3. Return timeout error if deadline exceeded
	return errors.New("not implemented")
}

func (a *agentImpl) CurrentURL(ctx context.Context) (string, error) {
	if a.closed {
		return "", ErrSessionClosed
	}
	// TODO: Execute window.location.href via JS bridge
	return "", errors.New("not implemented")
}

func (a *agentImpl) GoBack(ctx context.Context) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Execute history.back() via JS bridge
	return errors.New("not implemented")
}

func (a *agentImpl) GoForward(ctx context.Context) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Execute history.forward() via JS bridge
	return errors.New("not implemented")
}

func (a *agentImpl) Reload(ctx context.Context) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Execute location.reload() via JS bridge
	return errors.New("not implemented")
}

func (a *agentImpl) Click(ctx context.Context, selector string, opts ...ClickOptions) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Implementation strategy:
	// 1. Find element via ExecuteJS (getBoundingClientRect)
	// 2. Scroll element into view
	// 3. Calculate center point
	// 4. Send X11 mouse move + click via xorg package
	return errors.New("not implemented")
}

func (a *agentImpl) ClickAt(ctx context.Context, point Point, opts ...ClickOptions) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Send X11 mouse move + click at coordinates
	return errors.New("not implemented")
}

func (a *agentImpl) Type(ctx context.Context, selector string, text string, opts ...TypeOptions) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Implementation strategy:
	// 1. Click on element to focus
	// 2. If opts.Clear, select all + delete
	// 3. Send X11 key events for each character
	// 4. Respect opts.Delay between keystrokes
	return errors.New("not implemented")
}

func (a *agentImpl) Press(ctx context.Context, key string) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Map Web API key name to X11 keysym, send via xorg
	return errors.New("not implemented")
}

func (a *agentImpl) Scroll(ctx context.Context, deltaX, deltaY int) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Send X11 scroll events
	return errors.New("not implemented")
}

func (a *agentImpl) Hover(ctx context.Context, selector string) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Find element center, move mouse
	return errors.New("not implemented")
}

func (a *agentImpl) SelectOption(ctx context.Context, selector string, values ...string) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Execute JS to set select value + dispatch change event
	return errors.New("not implemented")
}

func (a *agentImpl) Screenshot(ctx context.Context, opts ...ScreenshotOptions) ([]byte, error) {
	if a.closed {
		return nil, ErrSessionClosed
	}
	// TODO: Implementation strategy:
	// 1. Capture X11 display via xorg screenshot
	// 2. Encode as JPEG/PNG per opts
	// 3. Apply clip region if specified
	// 4. Use config.ScreenshotQuality as default quality
	return nil, errors.New("not implemented")
}

func (a *agentImpl) GetDOM(ctx context.Context, selector string) (string, error) {
	if a.closed {
		return "", ErrSessionClosed
	}
	// TODO: Execute document.documentElement.outerHTML or
	// document.querySelector(selector).outerHTML via JS bridge
	return "", errors.New("not implemented")
}

func (a *agentImpl) GetText(ctx context.Context, selector string) (string, error) {
	if a.closed {
		return "", ErrSessionClosed
	}
	// TODO: Execute element.textContent via JS bridge
	return "", errors.New("not implemented")
}

func (a *agentImpl) GetAttribute(ctx context.Context, selector string, attribute string) (string, error) {
	if a.closed {
		return "", ErrSessionClosed
	}
	// TODO: Execute element.getAttribute() via JS bridge
	return "", errors.New("not implemented")
}

func (a *agentImpl) QuerySelector(ctx context.Context, selector string) (*ElementInfo, error) {
	if a.closed {
		return nil, ErrSessionClosed
	}
	// TODO: Execute JS to gather element info
	return nil, errors.New("not implemented")
}

func (a *agentImpl) QuerySelectorAll(ctx context.Context, selector string) ([]ElementInfo, error) {
	if a.closed {
		return nil, ErrSessionClosed
	}
	// TODO: Execute JS to gather all matching elements
	return nil, errors.New("not implemented")
}

func (a *agentImpl) ExecuteJS(ctx context.Context, script string) (*JSResult, error) {
	if a.closed {
		return nil, ErrSessionClosed
	}
	// TODO: Implementation strategy:
	// 1. Inject script via Firefox Marionette protocol or
	//    xdotool-based address bar injection
	// 2. Capture return value
	// 3. Serialize to JSResult
	//
	// Preferred: Use Firefox's remote debugging protocol (CDP-like)
	// on localhost:9222 for reliable JS execution.
	return nil, errors.New("not implemented")
}

func (a *agentImpl) WaitForSelector(ctx context.Context, selector string, timeout time.Duration) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Poll via ExecuteJS until element found or timeout
	return errors.New("not implemented")
}

func (a *agentImpl) WaitForNavigation(ctx context.Context, timeout time.Duration) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Monitor URL changes via polling
	return errors.New("not implemented")
}

func (a *agentImpl) WaitForNetworkIdle(ctx context.Context, idleTime time.Duration, timeout time.Duration) error {
	if a.closed {
		return ErrSessionClosed
	}
	// TODO: Monitor Performance API entries via JS
	return errors.New("not implemented")
}

func (a *agentImpl) Close(ctx context.Context) error {
	if a.closed {
		return ErrSessionClosed
	}
	a.closed = true
	// TODO: Clean up session resources, notify pool
	return nil
}
