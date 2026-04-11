package discovery

import (
	"context"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/connector"
)

// Strategy selects web discovery behaviour.
type Strategy string

const (
	StrategyAuto    Strategy = "auto"
	StrategySitemap Strategy = "sitemap"
	StrategySpider  Strategy = "spider"
)

// Options configures web discovery (defaults match docs/design.md).
type Options struct {
	Strategy      Strategy
	MaxDepth      int
	MaxURLs       int
	RateLimitRPS  float64
	Concurrency   int
	RespectRobots bool
}

// Result is a discovery outcome for CLI or TUI.
type Result struct {
	Backend string   `json:"backend"`
	URLs    []string `json:"urls"`
}

// DefaultOptions returns design defaults.
func DefaultOptions() Options {
	return Options{
		Strategy:      StrategyAuto,
		MaxDepth:      3,
		MaxURLs:       1000,
		RateLimitRPS:  2.0,
		Concurrency:   5,
		RespectRobots: true,
	}
}

// ParseStrategy normalizes --strategy flag.
func ParseStrategy(s string) (Strategy, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return StrategyAuto, nil
	case "sitemap":
		return StrategySitemap, nil
	case "spider":
		return StrategySpider, nil
	default:
		return "", fmt.Errorf("strategy must be auto, sitemap, or spider")
	}
}

// DiscoverRoot either crawls the web (http/https) or lists connector contents via the API.
func DiscoverRoot(ctx context.Context, client *api.Client, rootURL string, opts Options) (*Result, error) {
	rootURL = strings.TrimSpace(rootURL)
	if rootURL == "" {
		return nil, fmt.Errorf("root URL is required")
	}
	if connector.DetectServiceType(rootURL) == connector.Webpage {
		urls, err := discoveryWeb(ctx, rootURL, opts)
		if err != nil {
			return nil, err
		}
		return &Result{Backend: "web", URLs: urls}, nil
	}
	urls, err := discoverConnector(ctx, client, rootURL, "")
	if err != nil {
		return nil, err
	}
	return &Result{Backend: "connector", URLs: urls}, nil
}

// DiscoverConnectorWithServiceID lists remote contents using an explicit service_id (UUID).
func DiscoverConnectorWithServiceID(ctx context.Context, client *api.Client, rootURL, serviceID string) (*Result, error) {
	rootURL = strings.TrimSpace(rootURL)
	if rootURL == "" {
		return nil, fmt.Errorf("root URL is required")
	}
	if strings.TrimSpace(serviceID) == "" {
		return nil, fmt.Errorf("service_id is required")
	}
	urls, err := discoverConnector(ctx, client, rootURL, serviceID)
	if err != nil {
		return nil, err
	}
	return &Result{Backend: "connector", URLs: urls}, nil
}

func discoveryWeb(ctx context.Context, root string, opts Options) ([]string, error) {
	switch opts.Strategy {
	case StrategySitemap:
		urls, err := discoverSitemap(ctx, root, opts)
		if err != nil {
			return nil, err
		}
		return dedupe(urls), nil
	case StrategySpider:
		urls, err := runSpider(ctx, root, opts)
		if err != nil {
			return nil, err
		}
		return dedupe(urls), nil
	default:
		urls, err := discoverSitemap(ctx, root, opts)
		if err != nil {
			return nil, err
		}
		if len(urls) > 0 {
			return dedupe(urls), nil
		}
		urls, err = runSpider(ctx, root, opts)
		if err != nil {
			return nil, err
		}
		return dedupe(urls), nil
	}
}
