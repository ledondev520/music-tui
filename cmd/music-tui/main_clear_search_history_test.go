package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsClearSearchHistory(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--clear-search-history"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.clearSearchHistory {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--clear-search-history", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || !cli.clearSearchHistory {
		t.Fatalf("dry cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--clear-search-history") {
		t.Fatal("help missing --clear-search-history")
	}
	for _, args := range [][]string{
		{"--clear-search-history", "--stats"},
		{"--clear-search-history", "--clear-lyrics-cache"},
		{"--clear-search-history", "--list-tracks"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunClearSearchHistory(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/h.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting(store.KeySearchHistory, `["s:miles","a:kind"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLanguage, "zh"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runClearSearchHistory(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 2 search history entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); raw == "" {
		t.Fatal("dry-run deleted setting")
	}
	out.Reset()
	if code := runClearSearchHistory(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 2 search history entries\n" {
		t.Fatalf("clear: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); raw != "" {
		t.Fatalf("setting still present: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyLanguage); raw != "zh" {
		t.Fatalf("other setting changed: %q", raw)
	}
	// Missing setting clears zero entries.
	out.Reset()
	if code := runClearSearchHistory(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 search history entries\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
}
