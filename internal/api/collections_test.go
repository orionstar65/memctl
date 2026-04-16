package api

import "testing"

func TestDomainDisplayNameForNextVersion(t *testing.T) {
	cid := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	t.Run("prefers active domain display name", func(t *testing.T) {
		col := map[string]any{"data": map[string]any{"collection_id": cid}}
		dom := map[string]any{"data": map[string]any{"display_name": "My Library"}}
		if got := DomainDisplayNameForNextVersion(col, dom, cid); got != "My Library" {
			t.Fatalf("got %q want My Library", got)
		}
	})
	t.Run("collection display name when domain has none", func(t *testing.T) {
		col := map[string]any{"data": map[string]any{"display_name": "From Collection"}}
		dom := map[string]any{"data": map[string]any{}}
		if got := DomainDisplayNameForNextVersion(col, dom, cid); got != "From Collection" {
			t.Fatalf("got %q want From Collection", got)
		}
	})
	t.Run("falls back to collection id", func(t *testing.T) {
		col := map[string]any{"data": map[string]any{}}
		dom := map[string]any{"data": map[string]any{}}
		if got := DomainDisplayNameForNextVersion(col, dom, cid); got != cid {
			t.Fatalf("got %q want %s", got, cid)
		}
	})
	t.Run("unwraps top-level domain", func(t *testing.T) {
		col := map[string]any{}
		dom := map[string]any{"display_name": "Unwrapped"}
		if got := DomainDisplayNameForNextVersion(col, dom, cid); got != "Unwrapped" {
			t.Fatalf("got %q", got)
		}
	})
}
