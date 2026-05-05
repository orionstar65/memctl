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
		"MEMCTL_AUTH_EMAIL",
		"MEMCTL_AUTH_AUDIENCE",
		"MEMCTL_AUTH_ORG_ID",
		"audience:",
		"never read from the environment",
	} {
		if !strings.Contains(s, key) {
			t.Fatalf("template missing %q", key)
		}
	}
}
