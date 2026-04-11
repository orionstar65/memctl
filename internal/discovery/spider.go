package discovery

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
	"golang.org/x/net/html"
	"golang.org/x/time/rate"
)

func runSpider(ctx context.Context, root string, opts Options) ([]string, error) {
	root = strings.TrimSpace(root)
	u, err := url.Parse(root)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, err
	}
	host := strings.ToLower(u.Hostname())
	rootNorm := normalizeHTTPURL(root)
	if rootNorm == "" {
		return nil, err
	}

	if opts.Concurrency < 1 {
		opts.Concurrency = 1
	}
	if opts.RateLimitRPS <= 0 {
		opts.RateLimitRPS = 2.0
	}
	lim := rate.NewLimiter(rate.Limit(opts.RateLimitRPS), 1)
	client := &http.Client{Timeout: 45 * time.Second}

	robotsCache := map[string]*robotstxt.RobotsData{}
	var robotsMu sync.Mutex
	getRobots := func(origin string) *robotstxt.RobotsData {
		robotsMu.Lock()
		defer robotsMu.Unlock()
		if r, ok := robotsCache[origin]; ok {
			return r
		}
		if !opts.RespectRobots {
			robotsCache[origin] = nil
			return nil
		}
		b, err := fetchBytes(ctx, client, origin+"/robots.txt")
		if err != nil || len(b) == 0 {
			robotsCache[origin] = nil
			return nil
		}
		r, err := robotstxt.FromBytes(b)
		if err != nil {
			robotsCache[origin] = nil
			return nil
		}
		robotsCache[origin] = r
		return r
	}

	var (
		mu    sync.Mutex
		seen  = make(map[string]struct{})
		out   []string
		queue = []string{rootNorm}
	)

	for depth := 0; depth <= opts.MaxDepth && len(queue) > 0; depth++ {
		mu.Lock()
		full := len(seen) >= opts.MaxURLs
		mu.Unlock()
		if full {
			break
		}

		batch := dedupeStringSlice(queue)
		queue = nil

		var wg sync.WaitGroup
		sem := make(chan struct{}, opts.Concurrency)
		for _, raw := range batch {
			raw := raw
			wg.Add(1)
			sem <- struct{}{}
			go func(depth int) {
				defer wg.Done()
				defer func() { <-sem }()

				pageURL := normalizeHTTPURL(raw)
				if pageURL == "" {
					return
				}
				pu, err := url.Parse(pageURL)
				if err != nil || !strings.EqualFold(pu.Hostname(), host) {
					return
				}

				mu.Lock()
				if len(seen) >= opts.MaxURLs {
					mu.Unlock()
					return
				}
				if _, ok := seen[pageURL]; ok {
					mu.Unlock()
					return
				}
				mu.Unlock()

				if err := lim.Wait(ctx); err != nil {
					return
				}
				origin := pu.Scheme + "://" + pu.Host
				path := pu.Path
				if path == "" {
					path = "/"
				}
				if rdata := getRobots(origin); rdata != nil && !rdata.TestAgent(path, "memctl") {
					return
				}

				req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
				if err != nil {
					return
				}
				req.Header.Set("User-Agent", "memctl-discovery/1.0")
				res, err := client.Do(req)
				if err != nil {
					return
				}

				ct := strings.ToLower(res.Header.Get("Content-Type"))
				body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
				res.Body.Close()
				if err != nil {
					return
				}
				if res.StatusCode != http.StatusOK {
					return
				}

				var links []string
				if depth < opts.MaxDepth && (ct == "" || strings.Contains(ct, "html") || strings.Contains(ct, "text")) {
					links = extractHTTPLinks(body, pageURL)
				}

				mu.Lock()
				defer mu.Unlock()
				if len(seen) >= opts.MaxURLs {
					return
				}
				if _, ok := seen[pageURL]; ok {
					return
				}
				seen[pageURL] = struct{}{}
				out = append(out, pageURL)
				if depth >= opts.MaxDepth {
					return
				}
				for _, lk := range links {
					if len(seen) >= opts.MaxURLs {
						break
					}
					queue = append(queue, lk)
				}
			}(depth)
		}
		wg.Wait()
		queue = dedupeStringSlice(queue)
	}

	mu.Lock()
	defer mu.Unlock()
	return dedupe(append([]string(nil), out...)), nil
}

func extractHTTPLinks(body []byte, base string) []string {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil
	}
	var out []string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key != "href" {
					continue
				}
				u, err := baseURL.Parse(strings.TrimSpace(a.Val))
				if err != nil {
					break
				}
				if u.Scheme != "http" && u.Scheme != "https" {
					break
				}
				u.Fragment = ""
				out = append(out, u.String())
				break
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	return out
}
