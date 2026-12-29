package manager

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TheTractorHacker/HassFleet/internal/ha"
	"github.com/TheTractorHacker/HassFleet/internal/hatest"
)

func TestOnlySoManyPasswordsAreHashedAtOnce(t *testing.T) {
	m := newTestManager(t)
	h := m.Handler()
	addUser(t, m, "sam", "admin", true)
	wait := bcryptWait
	bcryptWait = 20 * time.Millisecond
	t.Cleanup(func() { bcryptWait = wait })
	for range cap(m.bcrypting) {
		m.bcrypting <- struct{}{}
	}
	// A turn that does not come is no wrong password: it is not counted.
	for range maxAttempts + 1 {
		if code := login(h, "192.0.2.1", "sam", testPassword); code != 503 {
			t.Fatalf("login while all are busy: %d", code)
		}
	}
	for range cap(m.bcrypting) {
		<-m.bcrypting
	}
	if code := login(h, "192.0.2.1", "sam", testPassword); code != 200 {
		t.Fatalf("login afterwards: %d", code)
	}
}

func TestAllOfTheAuditTrailIsCapped(t *testing.T) {
	t.Parallel()
	list := []Event{{Text: "few", User: "a", UserID: "a"}}
	add := func(who string, n int) {
		for range n {
			list = trimEvents(append(list, Event{User: who, UserID: who}))
		}
	}
	for _, who := range []string{"b", "c", "d", "e"} {
		add(who, keepAudit)
	}
	if len(list) != keepAuditAll || list[0].Text != "few" {
		t.Fatalf("%d kept, the first %+v", len(list), list[0])
	}
}

// fill puts s in every string below v, and a few entries in every list.
func fill(v reflect.Value, s string) {
	switch v.Kind() {
	case reflect.String:
		v.SetString(s)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), s)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		for i := range v.Len() {
			fill(v.Index(i), s)
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[time.Time]() {
			return
		}
		for i := range v.NumField() {
			fill(v.Field(i), s)
		}
	}
}

// unbounded names the strings below v that are too long or hold s's control
// character.
func unbounded(v reflect.Value, path string) (out []string) {
	switch v.Kind() {
	case reflect.String:
		if len(v.String()) > maxLogMessage || strings.Contains(v.String(), "\x00") {
			out = []string{path}
		}
	case reflect.Pointer:
		if !v.IsNil() {
			out = unbounded(v.Elem(), path)
		}
	case reflect.Slice:
		for i := range v.Len() {
			out = append(out, unbounded(v.Index(i), path+"[]")...)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				out = append(out, unbounded(v.Field(i), path+"."+v.Type().Field(i).Name)...)
			}
		}
	}
	return out
}

// A field added to what instances send has to be bounded as well.
func TestEveryStringOfAStatusIsBounded(t *testing.T) {
	var st ha.Status
	fill(reflect.ValueOf(&st).Elem(), "\x00"+strings.Repeat("x", 100_000))
	cleanStatus(&st)
	if left := unbounded(reflect.ValueOf(st), "Status"); len(left) != 0 {
		t.Fatalf("not bounded: %v", left)
	}
}

// What a real Home Assistant says is kept as it is.
func TestAStatusOfHomeAssistantIsUnchanged(t *testing.T) {
	c := ha.New(hatest.New(t).URL, hatest.Token)
	st, err := c.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	same := func(what string, v any, clean func()) {
		before, _ := json.Marshal(v)
		clean()
		if after, _ := json.Marshal(v); string(after) != string(before) {
			t.Errorf("%s changed:\n%s\n%s", what, before, after)
		}
	}
	same("status", st, func() { cleanStatus(st) })
	logs, err := c.Logs(context.Background())
	if err != nil || len(logs) == 0 {
		t.Fatal(logs, err)
	}
	same("logs", &logs, func() { logs = cleanLogs(logs, maxLogs) })
}
