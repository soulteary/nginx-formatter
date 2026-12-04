package cmd

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulteary/nginx-formatter/internal/updater"
)

func TestFormatStdinModes(t *testing.T) {
	const dirty = "events {\nworker_connections 1024;\n}\n"
	const clean = "events {\n  worker_connections 1024;\n}\n"
	for _, tc := range []struct {
		name, input, output string
		mode                updater.Mode
		wantErr             error
	}{
		{"write", dirty, clean, updater.ModeWrite, nil},
		{"check dirty", dirty, "<stdin>\n", updater.ModeCheck, updater.ErrNeedsFormatting},
		{"check clean", clean, "", updater.ModeCheck, nil},
		{"diff dirty", dirty, "--- <stdin>\n+++ <stdin>\n", updater.ModeDiff, updater.ErrNeedsFormatting},
		{"diff clean", clean, "", updater.ModeDiff, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stdin.conf")
			if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
				t.Fatal(err)
			}
			input, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			previous := os.Stdin
			t.Cleanup(func() { os.Stdin = previous })
			os.Stdin = input
			display := captureStdout(t, func() { err = runFormatMode("-", "", 2, "space", tc.mode) })
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("format stdin error = %v, want %v", err, tc.wantErr)
			}
			if tc.mode == updater.ModeDiff && tc.wantErr != nil {
				if !strings.HasPrefix(display, tc.output) || !strings.Contains(display, "+  worker_connections 1024;") {
					t.Fatalf("wrong patch: %q", display)
				}
			} else if display != tc.output {
				t.Fatalf("output = %q, want %q", display, tc.output)
			}
		})
	}
}

func TestRunFormatReportsMissingInput(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.conf")
	if err := runFormatMode(missing, "", 2, "tab", updater.ModeDiff); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v, want missing input", err)
	}
}

func TestRunServeReportsOccupiedPort(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	output := captureStdout(t, func() { err = runServe("127.0.0.1", port, 2, " ") })
	if err == nil || !strings.Contains(output, "Enable WebUI") {
		t.Errorf("serve returned %v and output %q", err, output)
	}
}

func TestFormatStdinReportsReadAndParseErrors(t *testing.T) {
	for _, closed := range []bool{false, true} {
		file, err := os.CreateTemp(t.TempDir(), "stdin-")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.WriteString("events {"); err != nil {
			t.Fatal(err)
		}
		if _, err := file.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		if closed {
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
		}
		previous := os.Stdin
		os.Stdin = file
		output := captureStdout(t, func() { err = formatStdin(2, " ", updater.ModeWrite) })
		os.Stdin = previous
		_ = file.Close()
		if err == nil || (closed && !errors.Is(err, os.ErrClosed)) || output != "" {
			t.Errorf("closed=%v: error = %v, output = %q", closed, err, output)
		}
	}
}
