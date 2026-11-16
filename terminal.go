package main

import (
	"os"
	"os/exec"

	"github.com/mattn/go-isatty"
)

const (
	inTerminalEnv = "DAILY_RANDOMIZER_IN_TERMINAL"
	keepOpen      = `export ` + inTerminalEnv + `=1; "$0" "$@"; status=$?; echo; echo "Servidor encerrado (código $status). Pressione Enter para fechar."; read -r _`
)

var terminals = []struct{ name, flag string }{
	{"gnome-terminal", "--"},
	{"x-terminal-emulator", "-e"},
	{"konsole", "-e"},
	{"xfce4-terminal", "-x"},
	{"xterm", "-e"},
}

func shouldRelaunch(stdinTTY, stdoutTTY, hasDisplay, relaunched, appWindow bool) bool {
	return !stdinTTY && !stdoutTTY && hasDisplay && !relaunched && !appWindow
}

func hasTerminal() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsTerminal(os.Stdout.Fd())
}

func terminalCommand(lookPath func(string) (string, error), exe string, args []string) *exec.Cmd {
	for _, t := range terminals {
		path, err := lookPath(t.name)
		if err != nil {
			continue
		}
		argv := append([]string{t.flag, "sh", "-c", keepOpen, exe}, args...)
		return exec.Command(path, argv...)
	}
	return nil
}

func relaunchInTerminal(appWindow bool) bool {
	relaunched := os.Getenv(inTerminalEnv) != ""
	if !shouldRelaunch(isatty.IsTerminal(os.Stdin.Fd()), isatty.IsTerminal(os.Stdout.Fd()), hasDisplay(), relaunched, appWindow) {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	cmd := terminalCommand(exec.LookPath, exe, os.Args[1:])
	return cmd != nil && cmd.Start() == nil
}
