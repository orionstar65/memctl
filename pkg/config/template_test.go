package config

import (
	"strings"
	"testing"
)

func TestDefaultTemplateYAML_ContainsExpectedKeys(t *testing.T) {
	s := DefaultTemplateYAML()
	for _, key := range []string{
		KeyOutput,
		KeyAPIURL,
		KeyOrgID,
		KeyToken,
		"defaults:",
		"code_name:",
		"discovery:",
		"auth:",
		"client_id:",
		"MEMCTL_AUTH_CLIENT_ID",
		"never read from the environment",
	} {
		if !strings.Contains(s, key) {
			t.Fatalf("template missing %q", key)
		}
	}
}
