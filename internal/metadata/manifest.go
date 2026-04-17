package metadata

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// MetadataManifest is the memctl declarative manifest (spec §6).
type MetadataManifest struct {
	APIVersion string `yaml:"apiVersion" json:"apiVersion"`
	Kind       string `yaml:"kind" json:"kind"`
	Org        struct {
		Fields []ManifestOrgField `yaml:"fields" json:"fields"`
	} `yaml:"org" json:"org"`
	Collections []ManifestCollection `yaml:"collections" json:"collections"`
	Sync        []ManifestSync       `yaml:"sync" json:"sync"`
}

// ManifestOrgField describes an org-level metadata field.
type ManifestOrgField struct {
	Name        string `yaml:"name" json:"name"`
	DisplayName string `yaml:"displayName" json:"displayName"`
	Type        string `yaml:"type" json:"type"`
	Array       bool   `yaml:"array" json:"array"`
}

// ManifestCollection is one collection block in the manifest.
type ManifestCollection struct {
	Name   string                    `yaml:"name" json:"name"`
	ID     string                    `yaml:"id" json:"id"`
	Fields []ManifestCollectionField `yaml:"fields" json:"fields"`
	Tags   []TagEntry                `yaml:"tags" json:"tags"`
}

// ManifestCollectionField references an org field and optional per-collection data.
type ManifestCollectionField struct {
	Ref         string `yaml:"ref" json:"ref"`
	DisplayName string `yaml:"displayName" json:"displayName"`
	Description string `yaml:"description" json:"description"`
	Values      []any  `yaml:"values" json:"values"`
}

// ManifestSync describes post-apply sync RPCs.
type ManifestSync struct {
	Collection      string `yaml:"collection" json:"collection"`
	Metadata        bool   `yaml:"metadata" json:"metadata"`
	QueryExtraction bool   `yaml:"queryExtraction" json:"queryExtraction"`
}

// LoadManifest parses YAML from path.
func LoadManifest(path string) (*MetadataManifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m MetadataManifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

func validateManifest(m *MetadataManifest) error {
	if m.APIVersion != "memctl/v1" {
		return fmt.Errorf("apiVersion must be memctl/v1")
	}
	if strings.TrimSpace(m.Kind) != "MetadataManifest" {
		return fmt.Errorf("kind must be MetadataManifest")
	}
	return nil
}
