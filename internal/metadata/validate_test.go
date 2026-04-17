package metadata

import "testing"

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
