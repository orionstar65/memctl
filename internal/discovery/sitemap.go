package discovery

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var locRE = regexp.MustCompile(`(?i)<loc[^>]*>\s*([^<\s]+)\s*</loc>`)

func discoverSitemap(ctx context.Context, root string, opts Options) ([]string, error) {
	base, err := url.Parse(strings.TrimSpace(root))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid root URL")
	}
	origin := base.Scheme + "://" + base.Host
	client := &http.Client{Timeout: 45 * time.Second}

	var seeds []string
	rb, err := fetchBytes(ctx, client, origin+"/robots.txt")
	if err == nil && len(rb) > 0 {
		for _, line := range strings.Split(string(rb), "\n") {
			line = strings.TrimSpace(line)
			lower := strings.ToLower(line)
			if !strings.HasPrefix(lower, "sitemap:") {
				continue
			}
			idx := strings.Index(line, ":")
			if idx < 0 {
				continue
			}
			u := strings.TrimSpace(line[idx+1:])
			if u != "" {
				seeds = append(seeds, u)
			}
		}
	}
	seeds = append(seeds,
		origin+"/sitemap.xml",
		origin+"/sitemap_index.xml",
		strings.TrimSuffix(origin, "/")+"/sitemap.xml",
	)

	seenSeed := make(map[string]struct{})
	var queue []string
	for _, s := range seeds {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seenSeed[s]; ok {
			continue
		}
		seenSeed[s] = struct{}{}
		queue = append(queue, s)
	}

	var out []string
	const maxSitemapFiles = 64
	files := 0
	for len(queue) > 0 && files < maxSitemapFiles && len(out) < opts.MaxURLs {
		u := queue[0]
		queue = queue[1:]
		files++
		body, err := fetchBytes(ctx, client, u)
		if err != nil || len(body) == 0 {
			continue
		}
		locs := locRE.FindAllStringSubmatch(string(body), -1)
		if len(locs) == 0 {
			continue
		}
		for _, m := range locs {
			if len(m) < 2 {
				continue
			}
			loc := strings.TrimSpace(m[1])
			if loc == "" {
				continue
			}
			if strings.HasSuffix(strings.ToLower(loc), ".xml") && (strings.Contains(strings.ToLower(loc), "sitemap") || strings.Count(loc, "/") > 2) {
				if _, ok := seenSeed[loc]; !ok {
					seenSeed[loc] = struct{}{}
					queue = append(queue, loc)
				}
				continue
			}
			if sameSite(base, loc) {
				out = append(out, loc)
				if len(out) >= opts.MaxURLs {
					break
				}
			}
		}
	}
	return out, nil
}

func sameSite(base *url.URL, loc string) bool {
	u, err := url.Parse(loc)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), base.Hostname())
}

func fetchBytes(ctx context.Context, client *http.Client, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "memctl-discovery/1.0")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil, fmt.Errorf("http %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(body, []byte{0x1f, 0x8b}) {
		zr, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return body, nil
		}
		defer zr.Close()
		decompressed, err := io.ReadAll(io.LimitReader(zr, 32<<20))
		if err != nil {
			return body, nil
		}
		return decompressed, nil
	}
	return body, nil
}
