package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsRemoveSearchHistory(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--remove-search-history", "s:miles", "--remove-search-history", "a:kind"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.searchHistoryRemove) != 2 {
		t.Fatalf("cli=%+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--remove-search-history", "x", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.searchHistoryRemove) != 1 {
		t.Fatalf("dry cli=%+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--remove-search-history") {
		t.Fatal("help missing --remove-search-history")
	}
	for _, args := range [][]string{
		{"--remove-search-history"},
		{"--remove-search-history", ""},
		{"--remove-search-history", "  "},
		{"--remove-search-history", "x", "--stats"},
		{"--remove-search-history", "x", "--clear-search-history"},
		{"--remove-search-history", "x", "--list-search-history"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRemoveSearchHistory(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/h.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting(store.KeyLanguage, "zh"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeySearchHistory, `["s:miles","a:kind","t:blue","a:kind"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// dry-run reports without writing.
	if code := runRemoveSearchHistory(st, []string{"a:kind"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 1 search history entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); !strings.Contains(raw, "a:kind") {
		t.Fatalf("dry-run modified setting: %q", raw)
	}
	out.Reset()
	// trimmed match, duplicate queries in one call are counted once.
	if code := runRemoveSearchHistory(st, []string{" a:kind ", "a:kind"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 search history entries\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); raw != `["s:miles","t:blue"]` {
		t.Fatalf("after remove = %q", raw)
	}
	// miss leaves setting alone.
	out.Reset()
	if code := runRemoveSearchHistory(st, []string{"missing"}, false, &out, &errOut); code != 0 || out.String() != "Removed 0 search history entries\n" {
		t.Fatalf("miss: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); raw != `["s:miles","t:blue"]` {
		t.Fatalf("miss modified setting: %q", raw)
	}
	// removing every entry clears the setting.
	out.Reset()
	if code := runRemoveSearchHistory(st, []string{"s:miles", "t:blue"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 search history entries\n" {
		t.Fatalf("all: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); raw != "" {
		t.Fatalf("setting not cleared: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyLanguage); raw != "zh" {
		t.Fatalf("other setting changed: %q", raw)
	}
	// invalid JSON reads as empty.
	if err := st.SetSetting(store.KeySearchHistory, "bad"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runRemoveSearchHistory(st, []string{"x"}, false, &out, &errOut); code != 0 || out.String() != "Removed 0 search history entries\n" {
		t.Fatalf("invalid: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
