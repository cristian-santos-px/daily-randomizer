package main

import (
	"errors"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func lookPathOf(available map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		if path, ok := available[name]; ok {
			return path, nil
		}
		return "", errors.New("not found")
	}
}

func TestBrowserURL(t *testing.T) {
	cases := []struct{ addr, want string }{
		{"127.0.0.1:3030", "http://127.0.0.1:3030"},
		{"0.0.0.0:8080", "http://127.0.0.1:8080"},
		{"[::]:8080", "http://127.0.0.1:8080"},
		{"192.168.0.5:9000", "http://192.168.0.5:9000"},
	}
	for _, c := range cases {
		tcp, err := net.ResolveTCPAddr("tcp", c.addr)
		if err != nil {
			t.Fatal(err)
		}
		if got := browserURL(tcp); got != c.want {
			t.Errorf("browserURL(%s) = %q, want %q", c.addr, got, c.want)
		}
	}
}

func TestBrowserCommandOpensURLWithXdgOpen(t *testing.T) {
	lookPath := func(name string) (string, error) {
		if name == "xdg-open" {
			return "/usr/bin/xdg-open", nil
		}
		return "", errors.New("not found")
	}
	cmd := browserCommand(lookPath, "http://127.0.0.1:3030")
	if cmd == nil {
		t.Fatal("no command built")
	}
	want := []string{"/usr/bin/xdg-open", "http://127.0.0.1:3030"}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("args %q, want %q", cmd.Args, want)
	}
}

func TestBrowserCommandNilWithoutXdgOpen(t *testing.T) {
	lookPath := func(string) (string, error) { return "", errors.New("not found") }
	if cmd := browserCommand(lookPath, "http://127.0.0.1:3030"); cmd != nil {
		t.Fatalf("want nil, got %q", cmd.Args)
	}
}

func TestFindAppBrowserPrefersChromeOverOthers(t *testing.T) {
	path, ok := findAppBrowser(lookPathOf(map[string]string{
		"brave-browser": "/usr/bin/brave-browser",
		"chromium":      "/usr/bin/chromium",
		"google-chrome": "/usr/bin/google-chrome",
		"firefox":       "/usr/bin/firefox",
	}))
	if !ok || path != "/usr/bin/google-chrome" {
		t.Fatalf("findAppBrowser = %q, %v", path, ok)
	}
}

func TestFindAppBrowserFallsBackToBrave(t *testing.T) {
	path, ok := findAppBrowser(lookPathOf(map[string]string{"brave-browser": "/usr/bin/brave-browser", "firefox": "/usr/bin/firefox"}))
	if !ok || path != "/usr/bin/brave-browser" {
		t.Fatalf("findAppBrowser = %q, %v", path, ok)
	}
}

func TestFindAppBrowserIgnoresBrowsersWithoutAppMode(t *testing.T) {
	if path, ok := findAppBrowser(lookPathOf(map[string]string{"firefox": "/usr/bin/firefox"})); ok {
		t.Fatalf("firefox has no app mode, got %q", path)
	}
}

func TestAppWindowCommandOpensAppWindowWithOwnProfile(t *testing.T) {
	cmd := appWindowCommand("/usr/bin/google-chrome", "http://127.0.0.1:3030", "/cfg/perfil")
	if cmd.Path != "/usr/bin/google-chrome" {
		t.Fatalf("path %q", cmd.Path)
	}
	for _, want := range []string{"--app=http://127.0.0.1:3030", "--user-data-dir=/cfg/perfil", "--no-first-run"} {
		if !slices.Contains(cmd.Args, want) {
			t.Errorf("args %q lack %q", cmd.Args, want)
		}
	}
}

func TestStartWindowClosesChannelWhenProcessExits(t *testing.T) {
	closed, err := startWindow(exec.Command("sh", "-c", "exit 0"))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("channel never closed after the process exited")
	}
}

func TestStartWindowStaysOpenWhileProcessRuns(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	closed, err := startWindow(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	select {
	case <-closed:
		t.Fatal("channel closed while the process was still running")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestStartWindowReportsStartFailure(t *testing.T) {
	if _, err := startWindow(exec.Command("/nonexistent/browser")); err == nil {
		t.Fatal("want an error for a binary that does not exist")
	}
}

func TestNotifyCommandShowsMessageWithNotifySend(t *testing.T) {
	cmd := notifyCommand(lookPathOf(map[string]string{"notify-send": "/usr/bin/notify-send"}), "porta em uso")
	if cmd == nil {
		t.Fatal("no command built")
	}
	want := []string{"/usr/bin/notify-send", "Roleta da daily", "porta em uso"}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("args %q, want %q", cmd.Args, want)
	}
}

func TestNotifyCommandNilWithoutNotifySend(t *testing.T) {
	if cmd := notifyCommand(lookPathOf(nil), "porta em uso"); cmd != nil {
		t.Fatalf("want nil, got %q", cmd.Args)
	}
}

func TestAppDirIsInsideUserConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	dir, err := appDir()
	if err != nil || dir != "/cfg/daily-randomizer" {
		t.Fatalf("appDir = %q, %v", dir, err)
	}
}

func TestLogToFileKeepsOnlyTheLastRun(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "novo")
	defer log.SetOutput(os.Stderr)
	for _, line := range []string{"primeira execução", "segunda execução"} {
		if err := logToFile(dir); err != nil {
			t.Fatal(err)
		}
		log.Print(line)
	}
	got, err := os.ReadFile(filepath.Join(dir, logFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "segunda execução") || strings.Contains(string(got), "primeira execução") {
		t.Fatalf("log = %q", got)
	}
}
