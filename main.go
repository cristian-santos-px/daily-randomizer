package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const defaultAddr = "127.0.0.1:3030"

type config struct {
	addr      string
	dbPath    string
	soundsDir string
}

func defaultSoundsDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "sons"
	}
	return filepath.Join(filepath.Dir(exe), "sons")
}

func parseConfig(args []string) (config, error) {
	flags := flag.NewFlagSet("daily-randomizer", flag.ContinueOnError)
	addr := flags.String("addr", defaultAddr, "endereço de escuta")
	dbPath := flags.String("db", "daily.db", "arquivo SQLite")
	soundsDir := flags.String("sounds", defaultSoundsDir(), "pasta dos sons enviados")
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}
	return config{addr: *addr, dbPath: *dbPath, soundsDir: *soundsDir}, nil
}

func listen(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

func fail(err error, detached bool) {
	log.Print(err)
	if detached {
		if cmd := notifyCommand(exec.LookPath, "Não consegui iniciar: "+err.Error()); cmd != nil {
			cmd.Run()
		}
	}
	os.Exit(1)
}

func main() {
	profileDir, dirErr := appDir()
	appBrowser, found := findAppBrowser(exec.LookPath)
	appWindow := found && dirErr == nil
	if relaunchInTerminal(appWindow) {
		return
	}
	if !appWindow {
		appBrowser = ""
	}
	detached := appWindow && hasDisplay() && !hasTerminal()
	if detached {
		if err := logToFile(profileDir); err != nil {
			detached = false
		}
	}
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}
	store, err := OpenStore(cfg.dbPath)
	if err != nil {
		fail(err, detached)
	}
	defer store.Close()
	ln, err := listen(cfg.addr)
	if err != nil {
		fail(err, detached)
	}
	log.Printf("roleta da daily em http://%s", ln.Addr())
	server := &http.Server{Handler: NewHandler(store, cryptoSecret, cryptoMode, time.Now, cfg.soundsDir), ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- server.Serve(ln) }()
	select {
	case err := <-served:
		fail(err, detached)
	case <-openWindow(ln.Addr(), appBrowser, filepath.Join(profileDir, "perfil")):
		log.Print("janela fechada; encerrando")
		server.Close()
	}
}
