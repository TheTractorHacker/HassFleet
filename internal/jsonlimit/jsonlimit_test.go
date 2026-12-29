package jsonlimit

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCheck(t *testing.T) {
	// Commas and brackets inside strings are text, not values.
	if err := Check([]byte(`{"a":"[[[,,,{{{ \" ,,,","b":"\\"}`), 2); err != nil {
		t.Fatalf("strings counted: %v", err)
	}
	many := []byte(`[` + strings.Repeat(`{},`, 100) + `{}]`)
	if err := Check(many, 100); !errors.Is(err, ErrTooMany) {
		t.Fatalf("many values: %v", err)
	}
	if err := Check(many, 1000); err != nil {
		t.Fatalf("within the limit: %v", err)
	}
}

func TestReader(t *testing.T) {
	many := `[` + strings.Repeat(`{},`, 100) + `{}]`
	var out []struct{}
	// A byte at a time, so the state carries over between reads.
	err := json.NewDecoder(Reader(iotest.OneByteReader(strings.NewReader(many)), 100)).Decode(&out)
	if !errors.Is(err, ErrTooMany) || len(out) != 0 {
		t.Fatalf("%v, %d decoded", err, len(out))
	}
	if err := json.NewDecoder(Reader(strings.NewReader(many), 1000)).Decode(&out); err != nil || len(out) != 101 {
		t.Fatalf("%v, %d decoded", err, len(out))
	}
}
