package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/discovery"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func registerDiscoveryFlags(cmd *cobra.Command) {
	cmd.Flags().String("strategy", "auto", "discovery strategy: auto, sitemap, or spider")
	cmd.Flags().Int("max-depth", 0, "max spider depth (default: config discovery.spider_max_depth or 3)")
	cmd.Flags().Int("max-urls", 0, "max URLs (default: config discovery.max_urls or 1000)")
	cmd.Flags().Float64("rate-limit", 0, "requests per second for spider (default: config discovery.rate_limit_rps or 2.0)")
	cmd.Flags().Int("concurrency", 0, "parallel spider workers (default: config discovery.concurrency or 5)")
	cmd.Flags().Bool("no-robots", false, "do not fetch or honor robots.txt")
}

func newSourcesDiscoverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "discover URL",
		Short: "Preview discovered URLs for a root (dry run; does not create sources)",
		Args:  cobra.ExactArgs(1),
		RunE:  runSourcesDiscover,
	}
	registerDiscoveryFlags(cmd)
	cmd.Flags().String("connector", "", "service_id for connector-backed roots (skips org service matching)")
	return cmd
}

func runSourcesDiscover(cmd *cobra.Command, args []string) error {
	rawURL := args[0]
	strategyStr, _ := cmd.Flags().GetString("strategy")
	strat, err := discovery.ParseStrategy(strategyStr)
	if err != nil {
		return err
	}
	opts := discoveryOptsFromFlags(cmd)

	opts.Strategy = strat

	ctx := context.Background()
	client, err := api.NewClient(ctx)
	if err != nil {
		return mapAPIErr(err)
	}

	var res *discovery.Result
	if c, _ := cmd.Flags().GetString("connector"); c != "" {
		res, err = discovery.DiscoverConnectorWithServiceID(ctx, client, rawURL, c)
	} else {
		res, err = discovery.DiscoverRoot(ctx, client, rawURL, opts)
	}
	if err != nil {
		return err
	}

	format := viper.GetString("output")
	switch format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	case "yaml", "yml":
		return output.Render(format, res)
	default:
		fmt.Printf("backend=%s count=%d\n", res.Backend, len(res.URLs))
		discovery.PrintURLList(os.Stdout, res.URLs)
		return nil
	}
}

func discoveryOptsFromFlags(cmd *cobra.Command) discovery.Options {
	o := discovery.DefaultOptions()
	if v, _ := cmd.Flags().GetInt("max-depth"); v > 0 {
		o.MaxDepth = v
	} else if viper.IsSet("discovery.spider_max_depth") {
		o.MaxDepth = viper.GetInt("discovery.spider_max_depth")
	}
	if v, _ := cmd.Flags().GetInt("max-urls"); v > 0 {
		o.MaxURLs = v
	} else if viper.IsSet("discovery.max_urls") {
		o.MaxURLs = viper.GetInt("discovery.max_urls")
	}
	if v, _ := cmd.Flags().GetFloat64("rate-limit"); v > 0 {
		o.RateLimitRPS = v
	} else if viper.IsSet("discovery.rate_limit_rps") {
		o.RateLimitRPS = viper.GetFloat64("discovery.rate_limit_rps")
	}
	if v, _ := cmd.Flags().GetInt("concurrency"); v > 0 {
		o.Concurrency = v
	} else if viper.IsSet("discovery.concurrency") {
		o.Concurrency = viper.GetInt("discovery.concurrency")
	}
	if viper.IsSet("discovery.respect_robots_txt") {
		o.RespectRobots = viper.GetBool("discovery.respect_robots_txt")
	}
	if nr, _ := cmd.Flags().GetBool("no-robots"); nr {
		o.RespectRobots = false
	}
	return o
}
