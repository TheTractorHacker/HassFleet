package proto

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/jsonlimit"
)

// A small message of empty list items would become a great many structs.
func TestFrameOfTooManyValuesRefused(t *testing.T) {
	raw := `{"ok":true,"status":{"updates":[` + strings.Repeat(`{},`, maxValues) + `{}]}}`
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(raw)))
	var resp Response
	err := Read(bytes.NewReader(append(frame, raw...)), &resp)
	if !errors.Is(err, jsonlimit.ErrTooMany) || resp.Status != nil {
		t.Fatalf("%v", err)
	}
}
