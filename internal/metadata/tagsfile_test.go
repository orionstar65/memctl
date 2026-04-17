package metadata

import (
	"strings"
	"testing"
)

func TestParseTagFileBytes_yaml(t *testing.T) {
	raw := `
collection: kb1
entries:
  - field: dept
    values: ["a"]
    content:
      ids: ["c1"]
`
	f, err := ParseTagFileBytes([]byte(raw), "yaml")
	if err != nil {
		t.Fatal(err)
	}
	if f.Collection != "kb1" || len(f.Entries) != 1 {
		t.Fatalf("%+v", f)
	}
}

func TestParseTagCSV(t *testing.T) {
	s := "field,value,content_id,content_url\ndept,R&D,c1,\n"
	rows, err := ParseTagCSV(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Field != "dept" {
		t.Fatalf("%+v", rows)
	}
}

func TestParseTagCSV_bothContentRefs(t *testing.T) {
	s := "field,value,content_id,content_url\ndept,R&D,c1,http://x\n"
	_, err := ParseTagCSV(strings.NewReader(s))
	if err == nil {
		t.Fatal("expected error")
	}
}
