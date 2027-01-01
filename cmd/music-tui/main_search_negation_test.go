package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestListTracksQueryNegation(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	var out, errOut bytes.Buffer
	if code := runListTracks(st, "", false, false, "alpha -beta", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Alpha") || strings.Contains(out.String(), "Beta") {
		t.Fatalf("alpha -beta output = %q", out.String())
	}
	out.Reset()
	if code := runListTracks(st, "", false, false, "alpha -alpha", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if strings.Contains(out.String(), "Alpha") || strings.Contains(out.String(), "Beta") {
		t.Fatalf("alpha -alpha output = %q", out.String())
	}
	out.Reset()
	if code := runListTracks(st, "", false, false, "-s:x", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Alpha") && !strings.Contains(out.String(), "Beta") {
		t.Fatalf("-s:x output = %q", out.String())
	}
}

func TestSearchExportQueryNegation(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	var out, errOut bytes.Buffer
	if code := runSearchExport(st, "beta -zzz", t.TempDir()+"/s.m3u", false, false, "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Exported 1 tracks") {
		t.Fatalf("output = %q", out.String())
	}
	out.Reset()
	if code := runSearchExport(st, "alpha -beta", t.TempDir()+"/s.m3u", false, false, "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Exported 1 tracks") {
		t.Fatalf("output = %q", out.String())
	}
}
