package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/auth"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

func newAuthCmd() *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Sign in and manage credentials",
	}

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate (browser PKCE by default)",
		RunE:  runAuthLogin,
	}
	loginCmd.Flags().Bool("client-credentials", false, "use OAuth2 client credentials instead of browser PKCE")
	loginCmd.Flags().String("client-id", "", "OAuth client id (overrides config)")
	loginCmd.Flags().String("client-secret", "", "client secret for client-credentials (or MEMCTL_AUTH_CLIENT_SECRET)")

	authCmd.AddCommand(loginCmd)
	authCmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show auth state and current user",
		RunE:  runAuthStatus,
	})
	authCmd.AddCommand(&cobra.Command{
		Use:   "logout",
		Short: "Remove stored token file",
		RunE:  runAuthLogout,
	})
	return authCmd
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	base := auth.APIBaseURL()
	if base == "" {
		return fmt.Errorf("api base URL is required (set --api-url or api.url in config)")
	}
	orgID := auth.OrgID()
	if orgID == "" {
		return fmt.Errorf("organization id is required (set --org-id or auth.org_id in config)")
	}

	useCC, _ := cmd.Flags().GetBool("client-credentials")
	clientID, _ := cmd.Flags().GetString("client-id")
	if clientID == "" {
		clientID = auth.ClientID()
	}
	if clientID == "" {
		return fmt.Errorf("OAuth client id is required (set --client-id or auth.client_id / MEMCTL_AUTH_CLIENT_ID)")
	}

	meta, err := auth.Discover(ctx, base, orgID, nil)
	if err != nil {
		return err
	}

	var tok *oauth2.Token
	if useCC {
		secret, _ := cmd.Flags().GetString("client-secret")
		if secret == "" {
			secret = os.Getenv("MEMCTL_AUTH_CLIENT_SECRET")
		}
		if secret == "" {
			return fmt.Errorf("client secret is required for client-credentials (use --client-secret or MEMCTL_AUTH_CLIENT_SECRET)")
		}
		tok, err = auth.LoginClientCredentials(ctx, meta, clientID, secret)
	} else {
		tok, err = auth.LoginPKCE(ctx, meta, clientID, auth.OpenBrowser)
	}
	if err != nil {
		return err
	}

	store, err := auth.NewStore()
	if err != nil {
		return err
	}
	if err := store.Save(auth.FromOAuth2(tok)); err != nil {
		return err
	}
	fmt.Println("Logged in. Token saved to ~/.config/memctl/token.json")
	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	base := auth.APIBaseURL()
	if base == "" {
		return fmt.Errorf("api base URL is required (set --api-url or api.url in config)")
	}

	switch {
	case viper.GetString("token") != "":
		fmt.Println("token source: --token")
	case os.Getenv("MEMCTL_TOKEN") != "":
		fmt.Println("token source: MEMCTL_TOKEN")
	default:
		fmt.Println("token source: file (or none)")
	}

	access, source, err := auth.ResolveAccessToken(ctx, nil)
	if err != nil {
		return err
	}
	fmt.Printf("effective token source: %s\n", source)

	store, err := auth.NewStore()
	if err != nil {
		return err
	}
	if f, _ := store.Load(); f != nil && !f.Expiry.IsZero() && source == "file" {
		fmt.Printf("stored token expiry: %s\n", f.Expiry.Format(time.RFC3339))
	}

	user, err := auth.FetchCurrentUser(ctx, base, access, nil)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(user)
}

func runAuthLogout(cmd *cobra.Command, args []string) error {
	store, err := auth.NewStore()
	if err != nil {
		return err
	}
	if err := store.Delete(); err != nil {
		return err
	}
	fmt.Println("Logged out (token file removed).")
	return nil
}
