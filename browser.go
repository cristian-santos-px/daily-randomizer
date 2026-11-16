package main

import (
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	appDirName  = "daily-randomizer"
	logFileName = "daily-randomizer.log"
)

var appBrowsers = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "brave-browser", "microsoft-edge"}

func appDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appDirName), nil
}

func findAppBrowser(lookPath func(string) (string, error)) (string, bool) {
	for _, name := range appBrowsers {
		if path, err := lookPath(name); err == nil {
			return path, true
		}
	}
	return "", false
}

func appWindowCommand(browser, url, profileDir string) *exec.Cmd {
	return exec.Command(browser, "--app="+url, "--user-data-dir="+profileDir, "--window-size=1100,900", "--no-first-run", "--no-default-browser-check")
}

func startWindow(cmd *exec.Cmd) (<-chan struct{}, error) {
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	closed := make(chan struct{})
	go func() {
		cmd.Wait()
		close(closed)
	}()
	return closed, nil
}

func openWindow(addr net.Addr, appBrowser, profileDir string) <-chan struct{} {
	if !hasDisplay() {
		return nil
	}
	if appBrowser != "" {
		closed, err := startWindow(appWindowCommand(appBrowser, browserURL(addr), profileDir))
		if err == nil {
			return closed
		}
		log.Printf("não consegui abrir a janela de app: %v", err)
	}
	openBrowser(addr)
	return nil
}

func logToFile(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, logFileName), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	log.SetOutput(f)
	return nil
}

func notifyCommand(lookPath func(string) (string, error), message string) *exec.Cmd {
	path, err := lookPath("notify-send")
	if err != nil {
		return nil
	}
	return exec.Command(path, "Roleta da daily", message)
}

func hasDisplay() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

func browserURL(addr net.Addr) string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return "http://" + addr.String()
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func browserCommand(lookPath func(string) (string, error), url string) *exec.Cmd {
	path, err := lookPath("xdg-open")
	if err != nil {
		return nil
	}
	return exec.Command(path, url)
}

func openBrowser(addr net.Addr) {
	if !hasDisplay() {
		return
	}
	cmd := browserCommand(exec.LookPath, browserURL(addr))
	if cmd == nil {
		log.Print("xdg-open não encontrado; abra o endereço no navegador")
		return
	}
	if err := cmd.Start(); err != nil {
		log.Printf("não consegui abrir o navegador: %v", err)
		return
	}
	go cmd.Wait()
}
