package client

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bbernhard/signal-cli-rest-api/utils"
)

func TestCliLogsOmitMessageText(t *testing.T) {
	for _, mode := range []SignalCliMode{Normal, Native} {
		for _, exitCode := range []string{"0", "1"} {
			t.Run(map[SignalCliMode]string{Normal: "normal", Native: "native"}[mode]+"/exit"+exitCode, func(t *testing.T) {
				hook := captureDebugLogs(t)
				dir := t.TempDir()
				script := "#!/bin/sh\nprintf 'private-message-text\\n'\nprintf 'INFO private-message-text\\nWARN private-message-text\\n' >&2\nexit " + exitCode + "\n"
				for _, binary := range []string{"signal-cli", "signal-cli-native"} {
					if err := os.WriteFile(filepath.Join(dir, binary), []byte(script), 0700); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
				c := NewCliClient(mode, utils.NewSignalCliApiConfig())
				output, err := c.Execute(true, []string{"send", "private-message-text"}, "private-message-text")
				if exitCode == "0" {
					if err != nil || !strings.Contains(output, "private-message-text") || strings.Contains(output, "INFO") || strings.Contains(output, "WARN") {
						t.Fatal("command result was not preserved")
					}
				} else if err == nil || !strings.Contains(err.Error(), "private-message-text") {
					t.Fatal("command error was not preserved")
				}
				assertNoMessageText(t, hook, "private-message-text")
			})
		}
	}
}
