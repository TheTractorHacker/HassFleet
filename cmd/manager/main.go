// Command manager runs the HassFleet manager: the dashboard and the control
// port that HassFleet connectors dial into.
//
// Environment:
//
//	HASSFLEET_DATA          data directory (default /data)
//	HASSFLEET_HTTP_ADDR     dashboard address (default :8080)
//	HASSFLEET_CONTROL_ADDR  connector control port (default :7443)
//	HASSFLEET_TRUSTED_PROXIES  reverse proxies whose X-Forwarded-For is
//	                           believed: addresses or networks, separated by
//	                           commas (default none)
//
// As a Home Assistant app, the trusted_proxies option in
// <data>/options.json takes the place of HASSFLEET_TRUSTED_PROXIES.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	_ "time/tzdata" // time zones where the system has none

	"github.com/TheTractorHacker/HassFleet/internal/manager"
)

var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[hassfleet] ")
	data := flag.String("data", env("HASSFLEET_DATA", "/data"), "data directory")
	httpAddr := flag.String("http", env("HASSFLEET_HTTP_ADDR", ":8080"), "dashboard address")
	controlAddr := flag.String("control", env("HASSFLEET_CONTROL_ADDR", ":7443"), "connector control port address")
	proxies := flag.String("trusted-proxies", env("HASSFLEET_TRUSTED_PROXIES", ""), "reverse proxies whose X-Forwarded-For is believed")
	flag.Parse()
	m, err := manager.New(manager.Config{
		DataDir:        *data,
		HTTPAddr:       *httpAddr,
		ControlAddr:    *controlAddr,
		Version:        version,
		TrustedProxies: trustedProxies(*data, *proxies),
	})
	if err != nil {
		log.Fatal(err)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		m.Close()
		log.Print("stopped")
		os.Exit(0)
	}()
	log.Printf("HassFleet %s starting", version)
	log.Fatal(m.Run())
}

// trustedProxies takes the list from the app's configuration when there is
// one, and otherwise def.
func trustedProxies(dataDir, def string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "options.json"))
	if err != nil {
		return def
	}
	var opts struct {
		TrustedProxies []string `json:"trusted_proxies"`
	}
	if err := json.Unmarshal(raw, &opts); err != nil {
		log.Printf("options.json not read: %v", err)
		return def
	}
	if len(opts.TrustedProxies) == 0 {
		return def
	}
	return strings.Join(opts.TrustedProxies, ",")
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
