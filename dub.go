// Package dub is a Dub.co API client for Laravel for Go: short links (create, list, info,
// update, delete, bulk create) and click analytics, by country and by device.
package dub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// RateLimitError is a 429; RetryAfter comes from Retry-After (60 seconds when missing).
type RateLimitError struct{ RetryAfter time.Duration }

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("dub: API rate limit hit; retry in %s", e.RetryAfter)
}

// APIError is a refused call: error.message (or message), the HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string { return "dub: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// M is a JSON object.
type M = map[string]any

// Config holds the package settings.
type Config struct {
	// APIKey is DUB_API_KEY, sent as a bearer token.
	APIKey string
	// APIURL is DUB_API_URL, default https://api.dub.co.
	APIURL string
	// Timeout is DUB_TIMEOUT (seconds), default 8.
	Timeout time.Duration
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIURL: "https://api.dub.co", Timeout: 8 * time.Second} }

// Dub is the API client.
type Dub struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Dub {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Dub{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Dub { return &Dub{config: cfg} }

// Register reads DUB_*.
func (d *Dub) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("DUB_API_KEY", "")
	cfg.APIURL = env.String("DUB_API_URL", cfg.APIURL)
	cfg.Timeout = time.Duration(env.Int("DUB_TIMEOUT", 8)) * time.Second
	for _, c := range d.configure {
		c(&cfg)
	}
	d.config = cfg
	app.Services(d)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Dub { return laravel.ServicesOf[*Dub](ctx) }

func (d *Dub) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(d.config.APIURL, "/")).Timeout(d.config.Timeout).Token(d.config.APIKey).AcceptJSON()
}

func send(res *httpclient.Response, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	if res.Status == 429 {
		seconds, convErr := strconv.Atoi(strings.TrimSpace(res.Header.Get("Retry-After")))
		if convErr != nil {
			seconds = 60
		}
		return nil, &RateLimitError{RetryAfter: time.Duration(seconds) * time.Second}
	}
	var body any
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Dub API error (HTTP %d).", res.Status), Body: body}
		obj, _ := body.(map[string]any)
		inner, _ := obj["error"].(map[string]any)
		if m, ok := inner["message"].(string); ok {
			e.Message = m
		} else if m, ok := obj["message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

func object(body any, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	m, _ := body.(map[string]any)
	return m, nil
}

// Get reads a path; the answer is an object or an array.
func (d *Dub) Get(ctx context.Context, path string, filters url.Values) (any, error) {
	return send(d.http().Query(filters).Get(ctx, path))
}

// CreateLink creates a link; data is {"url", "domain", "key", "externalId", "tagIds"...}.
func (d *Dub) CreateLink(ctx context.Context, data M) (Result, error) {
	return object(send(d.http().JSON(data).Post(ctx, "/links")))
}

// ListLinks lists links (an array). Filters: domain, tagIds, search, page...
func (d *Dub) ListLinks(ctx context.Context, filters url.Values) ([]any, error) {
	body, err := d.Get(ctx, "/links", filters)
	links, _ := body.([]any)
	return links, err
}

// GetLink returns one link by domain + key, linkId or externalId.
func (d *Dub) GetLink(ctx context.Context, filters url.Values) (Result, error) {
	return object(d.Get(ctx, "/links/info", filters))
}

// UpdateLink changes a link.
func (d *Dub) UpdateLink(ctx context.Context, id string, data M) (Result, error) {
	return object(send(d.http().JSON(data).Patch(ctx, "/links/"+id)))
}

// DeleteLink deletes a link.
func (d *Dub) DeleteLink(ctx context.Context, id string) error {
	_, err := send(d.http().Delete(ctx, "/links/"+id))
	return err
}

// BulkCreateLinks creates up to 100 links.
func (d *Dub) BulkCreateLinks(ctx context.Context, links []M) ([]any, error) {
	body, err := send(d.http().JSON(links).Post(ctx, "/links/bulk"))
	created, _ := body.([]any)
	return created, err
}

// Analytics returns clicks (and leads/sales); filter by linkId, domain, interval, start, end...
// The answer is an object or an array, by groupBy.
func (d *Dub) Analytics(ctx context.Context, filters url.Values) (any, error) {
	return d.Get(ctx, "/analytics", filters)
}

// AnalyticsByCountry returns analytics grouped by country.
func (d *Dub) AnalyticsByCountry(ctx context.Context, filters url.Values) (any, error) {
	return d.Get(ctx, "/analytics/country", filters)
}

// AnalyticsByDevice returns analytics grouped by device.
func (d *Dub) AnalyticsByDevice(ctx context.Context, filters url.Values) (any, error) {
	return d.Get(ctx, "/analytics/device", filters)
}
