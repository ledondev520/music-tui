package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseArgsVersion(t *testing.T) {
	old := version
	version = "v9.9.9"
	defer func() { version = old }()

	for _, arg := range []string{"-version", "--version", "-v"} {
		var out, errOut bytes.Buffer
		run, dir, code := parseArgs([]string{arg}, &out, &errOut)
		if run || code != 0 || dir != "" {
			t.Fatalf("%s: run=%v code=%d dir=%q", arg, run, code, dir)
		}
		if !strings.Contains(out.String(), "music-tui v9.9.9") {
			t.Fatalf("%s: output = %q", arg, out.String())
		}
	}
}

func TestParseArgsVersionDefaultDev(t *testing.T) {
	old := version
	oldInfo := buildInfoVersion
	version = "dev"
	buildInfoVersion = func() string { return "" }
	defer func() { version = old; buildInfoVersion = oldInfo }()

	var out, errOut bytes.Buffer
	_, _, code := parseArgs([]string{"--version"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "dev") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestParseArgsVersionBuildInfoFallback(t *testing.T) {
	old := version
	oldInfo := buildInfoVersion
	version = "dev"
	buildInfoVersion = func() string { return "v1.2.3" }
	defer func() { version = old; buildInfoVersion = oldInfo }()

	var out, errOut bytes.Buffer
	_, _, code := parseArgs([]string{"--version"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "music-tui v1.2.3") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestParseArgsHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		var out, errOut bytes.Buffer
		run, _, code := parseArgs([]string{arg}, &out, &errOut)
		if run || code != 0 {
			t.Fatalf("%s: run=%v code=%d", arg, run, code)
		}
		got := out.String()
		if !strings.Contains(got, "Usage: music-tui [music-dir]") || !strings.Contains(got, "--version") {
			t.Fatalf("%s: help = %q", arg, got)
		}
	}
}

func TestParseArgsUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	run, _, code := parseArgs([]string{"--nope"}, &out, &errOut)
	if run || code == 0 {
		t.Fatalf("unknown flag should fail: run=%v code=%d", run, code)
	}
}

func TestParseArgsMusicDir(t *testing.T) {
	var out, errOut bytes.Buffer
	run, dir, code := parseArgs([]string{"/music/library"}, &out, &errOut)
	if !run || code != 0 || dir != "/music/library" {
		t.Fatalf("run=%v code=%d dir=%q", run, code, dir)
	}
}

func TestParseArgsTooManyArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	run, _, code := parseArgs([]string{"/a", "/b"}, &out, &errOut)
	if run || code == 0 {
		t.Fatalf("too many args should fail: run=%v code=%d", run, code)
	}
}
