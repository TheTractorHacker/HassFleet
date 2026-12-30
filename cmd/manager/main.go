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
//	HASSFLEET_PROXY_PROTOCOL_FROM  TCP proxies in front of the connector port
//	                           that send the PROXY protocol, written the same
//	                           way (default none)
//	HASSFLEET_REQUIRE_HTTPS  "true" or "false" overrides the dashboard's
//	                         Require HTTPS setting (default: the setting)
//	HASSFLEET_SECRET_KEY_FILE  file with the key that encrypts stored secrets,
//	                           such as a Docker secret (default: secret.key in
//	                           the data directory)
//	HASSFLEET_ALLOW_LOCAL_DIRECT  "true" lets direct connections lead to
//	                         loopback and link-local addresses, for a Home
//	                         Assistant on this machine (default: refused)
//
// As a Home Assistant app, the trusted_proxies and proxy_protocol_from options
// in <data>/options.json take the place of those two variables.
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
	proxyProtocol := flag.String("proxy-protocol-from", env("HASSFLEET_PROXY_PROTOCOL_FROM", ""), "TCP proxies whose PROXY protocol header on the connector port is believed, and required")
	flag.Parse()
	m, err := manager.New(manager.Config{
		DataDir:           *data,
		HTTPAddr:          *httpAddr,
		ControlAddr:       *controlAddr,
		Version:           version,
		TrustedProxies:    trustedProxies(*data, *proxies),
		ProxyProtocolFrom: proxyProtocolFrom(*data, *proxyProtocol),
		RequireHTTPS:      strings.ToLower(os.Getenv("HASSFLEET_REQUIRE_HTTPS")),
		SecretKeyFile:     os.Getenv("HASSFLEET_SECRET_KEY_FILE"),
		AllowLocalDirect:  strings.EqualFold(os.Getenv("HASSFLEET_ALLOW_LOCAL_DIRECT"), "true"),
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
	return optionList(dataDir, "trusted_proxies", def)
}

// proxyProtocolFrom does the same for the proxies that send the PROXY protocol.
func proxyProtocolFrom(dataDir, def string) string {
	return optionList(dataDir, "proxy_protocol_from", def)
}

func optionList(dataDir, name, def string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "options.json"))
	if err != nil {
		return def
	}
	var opts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &opts); err != nil {
		log.Printf("options.json not read: %v", err)
		return def
	}
	var list []string
	if v, ok := opts[name]; ok {
		if err := json.Unmarshal(v, &list); err != nil {
			log.Printf("options.json: %s not read: %v", name, err)
		}
	}
	if len(list) == 0 {
		return def
	}
	return strings.Join(list, ",")
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
