package main

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/auth"
	"bitbucket.org/pryoninc/memctl/internal/output"
	"bitbucket.org/pryoninc/memctl/internal/pryonoauth"
	"bitbucket.org/pryoninc/memctl/pkg/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

func newAuthCmd() *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Sign in and manage cached OAuth tokens",
	}

	authCmd.AddCommand(newAuthLoginCmd())
	authCmd.AddCommand(newAuthStatusCmd())
	authCmd.AddCommand(newAuthLogoutCmd())
	return authCmd
}

func newAuthLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Obtain tokens via browser (PKCE), client credentials, or username/password",
		RunE:  runAuthLogin,
	}
	cmd.Flags().String("flow", "pkce", "OAuth flow: pkce, client-credentials, password")
	cmd.Flags().String("email", "", "email or domain hint for IdP discovery (PKCE; default auth.email)")
	cmd.Flags().String("client-id", "", "override "+config.KeyAuthClientID)
	cmd.Flags().String("client-secret", "", "override "+config.KeyAuthClientSecret+" (discouraged; prefer config file)")
	cmd.Flags().String("token-url", "", "override "+config.KeyAuthTokenURL)
	cmd.Flags().String("username", "", "override "+config.KeyAuthUsername+" (password flow)")
	cmd.Flags().String("password", "", "override "+config.KeyAuthPassword+" (password flow; prefer config file)")
	cmd.Flags().Bool("insecure", false, "skip TLS certificate verification (overrides config if set)")
	cmd.Flags().String("audience", "", "OAuth resource audience (overrides "+config.KeyAuthAudience+" for this login; default "+config.DefaultAuthAudience+")")
	return cmd
}

func newAuthStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show auth source, token expiry when known, and optional user info",
		RunE:  runAuthStatus,
	}
	cmd.Flags().Bool("user", false, "call GET /api/access/v1alpha1/user/current when a token is available")
	cmd.Flags().Bool("insecure", false, "skip TLS certificate verification for --user (overrides config if set)")
	return cmd
}

func newAuthLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the cached OAuth token file (does not change config secrets)",
		RunE:  runAuthLogout,
	}
}

func authInsecure(cmd *cobra.Command) bool {
	if f := cmd.Flags().Lookup("insecure"); f != nil && f.Changed {
		v, err := cmd.Flags().GetBool("insecure")
		if err == nil {
			return v
		}
	}
	return viper.GetBool(config.KeyAuthInsecure)
}

// resolvedOAuthAudience returns --audience when set on the login command, else config-derived audience.
func resolvedOAuthAudience(cmd *cobra.Command) string {
	if f := cmd.Flags().Lookup("audience"); f != nil && f.Changed {
		if v, err := cmd.Flags().GetString("audience"); err == nil {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	}
	return config.AuthAudience()
}

func runAuthLogin(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()
	flow, err := cmd.Flags().GetString("flow")
	if err != nil {
		return err
	}
	flow = strings.ToLower(strings.TrimSpace(flow))

	path := auth.TokenCachePath()
	switch flow {
	case "pkce":
		tok, err := loginPKCE(ctx, cmd)
		if err != nil {
			return err
		}
		if err := auth.WriteCachedToken(path, tok); err != nil {
			return err
		}
		return printLoginSuccess(cmd, path)
	case "client-credentials":
		tok, err := loginClientCredentials(ctx, cmd)
		if err != nil {
			return err
		}
		if err := auth.WriteCachedToken(path, tok); err != nil {
			return err
		}
		return printLoginSuccess(cmd, path)
	case "password":
		tok, err := loginPassword(ctx, cmd)
		if err != nil {
			return err
		}
		if err := auth.WriteCachedToken(path, tok); err != nil {
			return err
		}
		return printLoginSuccess(cmd, path)
	default:
		return fmt.Errorf("unknown --flow %q (pkce, client-credentials, password)", flow)
	}
}

func printLoginSuccess(cmd *cobra.Command, path string) error {
	format := strings.ToLower(strings.TrimSpace(viper.GetString(config.KeyOutput)))
	if format == "" || format == "text" {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Logged in; token saved to %s\n", path)
		return err
	}
	return output.Render(viper.GetString(config.KeyOutput), map[string]any{
		"logged_in":   true,
		"token_cache": path,
		"message":     fmt.Sprintf("Logged in; token saved to %s", path),
	})
}

func loginPKCE(ctx context.Context, cmd *cobra.Command) (*oauth2.Token, error) {
	email, err := stringFlagOrConfig(cmd, "email", config.KeyAuthEmail)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(email) == "" {
		return nil, fmt.Errorf("PKCE login requires --email or %s in config", config.KeyAuthEmail)
	}
	base := auth.APIBaseURL()
	if base == "" {
		return nil, fmt.Errorf("api base URL is required (set %s or --api-url)", config.KeyAPIURL)
	}
	insecure := authInsecure(cmd)
	disc, err := pryonoauth.Discover(ctx, pryonoauth.DiscoverParams{
		BaseURL:      base,
		EmailAddress: email,
		OrgID:        auth.OrgID(),
		HTTPClient:   pryonoauth.OAuthHTTPClient(insecure),
		Insecure:     insecure,
	})
	if err != nil {
		return nil, err
	}
	data := disc.GetData()
	if data == nil || data.GetDiscoveryUri() == "" {
		return nil, fmt.Errorf("idp discover: missing discovery_uri in response")
	}
	clientID := strings.TrimSpace(data.GetClientId())
	cid, err := stringFlagOrConfig(cmd, "client-id", config.KeyAuthClientID)
	if err != nil {
		return nil, err
	}
	if cid != "" {
		clientID = cid
	}
	if clientID == "" {
		return nil, fmt.Errorf("OAuth client_id is required (IdP discover returned empty; set %s or --client-id)", config.KeyAuthClientID)
	}

	ep, err := pryonoauth.FetchAuthorizationServerMetadata(ctx, pryonoauth.OAuthHTTPClient(insecure), insecure, data.GetDiscoveryUri())
	if err != nil {
		return nil, err
	}
	listenAddr, cbPath, err := pryonoauth.LocalhostRedirectForPKCE(data.GetRedirectUri())
	if err != nil {
		return nil, err
	}
	return pryonoauth.TokenAuthorizationCodePKCE(ctx, pryonoauth.PKCEParams{
		TokenURL:           ep.TokenURL,
		AuthURL:            ep.AuthURL,
		ClientID:           clientID,
		OpenURL:            openBrowser,
		CallbackListenAddr: listenAddr,
		CallbackPath:       cbPath,
		HTTPClient:         pryonoauth.OAuthHTTPClient(insecure),
		Insecure:           insecure,
		Audience:           resolvedOAuthAudience(cmd),
	})
}

func loginClientCredentials(ctx context.Context, cmd *cobra.Command) (*oauth2.Token, error) {
	insecure := authInsecure(cmd)
	tokenURL, err := stringFlagOrConfig(cmd, "token-url", config.KeyAuthTokenURL)
	if err != nil {
		return nil, err
	}
	clientID, err := stringFlagOrConfig(cmd, "client-id", config.KeyAuthClientID)
	if err != nil {
		return nil, err
	}
	secret, err := stringFlagOrConfig(cmd, "client-secret", config.KeyAuthClientSecret)
	if err != nil {
		return nil, err
	}
	if tokenURL == "" || clientID == "" || secret == "" {
		return nil, fmt.Errorf("client-credentials requires %s, %s, and %s (or flags)",
			config.KeyAuthTokenURL, config.KeyAuthClientID, config.KeyAuthClientSecret)
	}
	return pryonoauth.TokenClientCredentials(ctx, pryonoauth.ClientCredentialsParams{
		TokenURL:     tokenURL,
		ClientID:     clientID,
		ClientSecret: secret,
		Audience:     resolvedOAuthAudience(cmd),
		HTTPClient:   pryonoauth.OAuthHTTPClient(insecure),
		Insecure:     insecure,
	})
}

func loginPassword(ctx context.Context, cmd *cobra.Command) (*oauth2.Token, error) {
	insecure := authInsecure(cmd)
	tokenURL, err := stringFlagOrConfig(cmd, "token-url", config.KeyAuthTokenURL)
	if err != nil {
		return nil, err
	}
	clientID, err := stringFlagOrConfig(cmd, "client-id", config.KeyAuthClientID)
	if err != nil {
		return nil, err
	}
	username, err := stringFlagOrConfig(cmd, "username", config.KeyAuthUsername)
	if err != nil {
		return nil, err
	}
	password, err := stringFlagOrConfig(cmd, "password", config.KeyAuthPassword)
	if err != nil {
		return nil, err
	}
	if tokenURL == "" || clientID == "" || username == "" || password == "" {
		return nil, fmt.Errorf("password flow requires %s, %s, %s, and %s (or flags)",
			config.KeyAuthTokenURL, config.KeyAuthClientID, config.KeyAuthUsername, config.KeyAuthPassword)
	}
	return pryonoauth.TokenResourceOwnerPassword(ctx, pryonoauth.ResourceOwnerPasswordParams{
		TokenURL:   tokenURL,
		ClientID:   clientID,
		Username:   username,
		Password:   password,
		HTTPClient: pryonoauth.OAuthHTTPClient(insecure),
		Insecure:   insecure,
	})
}

func stringFlagOrConfig(cmd *cobra.Command, flagName, viperKey string) (string, error) {
	if f := cmd.Flags().Lookup(flagName); f != nil && f.Changed {
		return cmd.Flags().GetString(flagName)
	}
	return strings.TrimSpace(viper.GetString(viperKey)), nil
}

func openBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	return c.Start()
}

func runAuthStatus(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()
	wantUser, err := cmd.Flags().GetBool("user")
	if err != nil {
		return err
	}

	out := map[string]any{
		"logged_in": false,
	}

	if v := strings.TrimSpace(viper.GetString(config.KeyToken)); v != "" {
		out["logged_in"] = true
		out["source"] = "token"
		out["hint"] = "explicit JWT from flag, MEMCTL_TOKEN, or config"
	} else {
		path := auth.TokenCachePath()
		cached, rerr := auth.ReadCachedToken(path)
		if rerr != nil {
			return rerr
		}
		if cached != nil && cached.AccessToken != "" {
			out["logged_in"] = true
			out["source"] = "cache"
			out["token_cache"] = path
			if !cached.Expiry.IsZero() {
				out["access_token_expires_at"] = cached.Expiry.UTC().Format("2006-01-02T15:04:05Z")
			}
			if cached.RefreshToken != "" {
				out["has_refresh_token"] = true
			}
		}
	}

	if wantUser {
		tok, src, err := auth.ResolveAccessToken(ctx)
		out["effective_source"] = src
		if err != nil {
			out["user_current_error"] = err.Error()
			return output.Render(viper.GetString(config.KeyOutput), out)
		}
		insecure := authInsecure(cmd)
		hc := pryonoauth.OAuthHTTPClient(insecure)
		u, uerr := auth.FetchCurrentUser(ctx, auth.APIBaseURL(), tok, hc)
		if uerr != nil {
			out["user_current_error"] = uerr.Error()
		} else {
			out["user"] = u
		}
	}

	return output.Render(viper.GetString(config.KeyOutput), out)
}

func runAuthLogout(cmd *cobra.Command, _ []string) error {
	path := auth.TokenCachePath()
	if err := auth.RemoveCachedToken(path); err != nil {
		return err
	}
	format := strings.ToLower(strings.TrimSpace(viper.GetString(config.KeyOutput)))
	if format == "" || format == "text" {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Removed token cache if present: %s\n", path)
		return err
	}
	return output.Render(viper.GetString(config.KeyOutput), map[string]any{
		"logged_out":  true,
		"token_cache": path,
		"message":     fmt.Sprintf("Removed token cache if present: %s", path),
	})
}
