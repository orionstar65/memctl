package metadata

import "testing"

func TestOriginValuesUsesRESTEnumNumbers(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		want   string
	}{
		{name: "default user defined", origin: "", want: "3"},
		{name: "user defined", origin: "user_defined", want: "3"},
		{name: "user selected", origin: "user_selected", want: "2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OriginValues(tt.origin).Get("origin")
			if got != tt.want {
				t.Fatalf("origin query = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOriginValuesAllOmitsOriginFilter(t *testing.T) {
	if got := OriginValues("all").Get("origin"); got != "" {
		t.Fatalf("origin query = %q, want empty", got)
	}
}

func TestParseValuesForField_integer(t *testing.T) {
	v, err := ParseValuesForField("INTEGER", false, []string{"42"})
	if err != nil {
		t.Fatal(err)
	}
	if v != float64(42) {
		t.Fatalf("%v", v)
	}
}

func TestParseValuesForField_integerInvalid(t *testing.T) {
	_, err := ParseValuesForField("INTEGER", false, []string{"abc"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseValuesForField_datetimeInvalid(t *testing.T) {
	_, err := ParseValuesForField("DATETIME", false, []string{"2026-13-01T00:00:00Z"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseValuesForField_datetimeEpochSeconds(t *testing.T) {
	v, err := ParseValuesForField("DATETIME_EPOCH", false, []string{"1775044800"})
	if err != nil {
		t.Fatal(err)
	}
	n, ok := v.(int64)
	if !ok || n != 1775044800 {
		t.Fatalf("got %v (%T), want int64(1775044800)", v, v)
	}
}

func TestParsedToValueStrings_datetimeEpochDecimal(t *testing.T) {
	v, err := ParseValuesForField("DATETIME_EPOCH", false, []string{"1776938400"})
	if err != nil {
		t.Fatal(err)
	}
	ss := ParsedToValueStrings(v, false)
	if len(ss) != 1 || ss[0] != "1776938400" {
		t.Fatalf("got %q; metadata_field_value must be decimal epoch, not scientific notation", ss)
	}
}

func TestParseValuesForField_arrayRepeated(t *testing.T) {
	v, err := ParseValuesForField("STRING", true, []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	arr, ok := v.([]any)
	if !ok || len(arr) != 2 {
		t.Fatalf("%#v", v)
	}
}
