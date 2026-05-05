package pryonoauth

import "testing"

func TestLocalhostRedirectForPKCE_Default(t *testing.T) {
	t.Parallel()
	addr, path, err := LocalhostRedirectForPKCE("")
	if err != nil {
		t.Fatal(err)
	}
	if addr != defaultPKCECallbackAddr || path != defaultPKCECallbackPath {
		t.Fatalf("got %q %q", addr, path)
	}
}

func TestLocalhostRedirectForPKCE_Parse(t *testing.T) {
	t.Parallel()
	addr, path, err := LocalhostRedirectForPKCE("http://localhost:9876/oauth/callback")
	if err != nil {
		t.Fatal(err)
	}
	if addr != ":9876" || path != "/oauth/callback" {
		t.Fatalf("got %q %q", addr, path)
	}
}

func TestLocalhostRedirectForPKCE_RejectHTTPS(t *testing.T) {
	t.Parallel()
	_, _, err := LocalhostRedirectForPKCE("https://localhost:8080/cb")
	if err == nil {
		t.Fatal("want error")
	}
}
