package main

import (
	"testing"

	"github.com/TheTractorHacker/HassFleet/internal/connector"
)

// Everything is allowed unless the owner switches it off.
func TestSwitchOff(t *testing.T) {
	read := func(env map[string]string, options string) [4]bool {
		c := &connector.Connector{}
		switchOff(c, func(k string) string { return env[k] }, []byte(options))
		return [4]bool{c.NoRestart, c.NoInstall, c.NoNotify, c.NoBackup}
	}
	for _, x := range []struct {
		env     map[string]string
		options string
		off     [4]bool
	}{
		{nil, "", [4]bool{}},
		{nil, `{"connection_key":"x"}`, [4]bool{}},
		{map[string]string{"HASSFLEET_ALLOW_RESTART": "true", "HASSFLEET_ALLOW_BACKUP": "1"}, "", [4]bool{}},
		{map[string]string{"HASSFLEET_ALLOW_RESTART": "false", "HASSFLEET_ALLOW_NOTIFY": "no"}, "", [4]bool{true, false, true, false}},
		{nil, `{"allow_restart":true,"allow_updates":false,"allow_notify":true,"allow_backup":false}`, [4]bool{false, true, false, true}},
	} {
		if got := read(x.env, x.options); got != x.off {
			t.Errorf("env %v, options %s: off = %v, want %v", x.env, x.options, got, x.off)
		}
	}
}
