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
	} {
		if !strings.Contains(s, key) {
			t.Fatalf("template missing %q", key)
		}
	}
}
