package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestShouldRelaunchOnlyWithoutTerminalAndWithDisplay(t *testing.T) {
	cases := []struct {
		name                                                string
		stdinTTY, stdoutTTY, hasDisplay, already, appWindow bool
		want                                                bool
	}{
		{"duplo clique", false, false, true, false, false, true},
		{"stdin em terminal", true, false, true, false, false, false},
		{"stdout em terminal", false, true, true, false, false, false},
		{"sem tela", false, false, false, false, false, false},
		{"ja reaberto", false, false, true, true, false, false},
		{"duplo clique com janela de app", false, false, true, false, true, false},
	}
	for _, c := range cases {
		if got := shouldRelaunch(c.stdinTTY, c.stdoutTTY, c.hasDisplay, c.already, c.appWindow); got != c.want {
			t.Errorf("%s: shouldRelaunch = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTerminalCommandUsesFirstAvailableTerminal(t *testing.T) {
	available := map[string]string{"konsole": "/usr/bin/konsole", "xterm": "/usr/bin/xterm"}
	lookPath := func(name string) (string, error) {
		if path, ok := available[name]; ok {
			return path, nil
		}
		return "", errors.New("not found")
	}
	cmd := terminalCommand(lookPath, "/opt/daily-randomizer", []string{"-addr", "127.0.0.1:9000"})
	if cmd == nil {
		t.Fatal("no command built")
	}
	want := []string{"/usr/bin/konsole", "-e", "sh", "-c", keepOpen, "/opt/daily-randomizer", "-addr", "127.0.0.1:9000"}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("args %q, want %q", cmd.Args, want)
	}
}

func TestTerminalCommandNilWithoutTerminal(t *testing.T) {
	lookPath := func(string) (string, error) { return "", errors.New("not found") }
	if cmd := terminalCommand(lookPath, "/opt/daily-randomizer", nil); cmd != nil {
		t.Fatalf("want nil, got %q", cmd.Args)
	}
}

func TestKeepOpenWaitsForEnterAndMarksRelaunch(t *testing.T) {
	if !strings.Contains(keepOpen, "read -r") {
		t.Error("terminal would close as soon as the server stops")
	}
	if !strings.Contains(keepOpen, inTerminalEnv+"=1") {
		t.Error("relaunched binary would not know it is already in a terminal")
	}
}
