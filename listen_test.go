package main

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestDefaultAddrIsLoopback(t *testing.T) {
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	host, _, err := net.SplitHostPort(cfg.addr)
	if err != nil || host != "127.0.0.1" {
		t.Fatalf("default addr %q, want host 127.0.0.1 (err %v)", cfg.addr, err)
	}
}

func TestListenerRefusesNonLoopback(t *testing.T) {
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	host, _, _ := net.SplitHostPort(cfg.addr)
	ln, err := listen(net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go http.Serve(ln, http.NewServeMux())
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), time.Second)
	if err != nil {
		t.Fatalf("loopback must be served: %v", err)
	}
	conn.Close()
	var other string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			other = ipnet.IP.String()
			break
		}
	}
	if other == "" {
		t.Skip("no non-loopback IPv4 address on this machine")
	}
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(other, port), time.Second); err == nil {
		conn.Close()
		t.Fatalf("connection through %s was accepted", other)
	}
}
