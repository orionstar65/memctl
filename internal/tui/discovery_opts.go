package tui

import (
	"github.com/spf13/viper"

	"bitbucket.org/pryoninc/memctl/internal/discovery"
)

func discoveryOptsFromConfig() discovery.Options {
	o := discovery.DefaultOptions()
	if viper.IsSet("discovery.spider_max_depth") {
		o.MaxDepth = viper.GetInt("discovery.spider_max_depth")
	}
	if viper.IsSet("discovery.max_urls") {
		o.MaxURLs = viper.GetInt("discovery.max_urls")
	}
	if viper.IsSet("discovery.rate_limit_rps") {
		o.RateLimitRPS = viper.GetFloat64("discovery.rate_limit_rps")
	}
	if viper.IsSet("discovery.concurrency") {
		o.Concurrency = viper.GetInt("discovery.concurrency")
	}
	if viper.IsSet("discovery.respect_robots_txt") {
		o.RespectRobots = viper.GetBool("discovery.respect_robots_txt")
	}
	return o
}
