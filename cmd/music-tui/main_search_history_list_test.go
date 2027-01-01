package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsListSearchHistory(t *testing.T) {
	for _, args := range [][]string{
		{"--list-search-history"},
		{"--list-search-history-json"},
		{"--list-search-history", "--query", "kind", "--limit", "3", "--sort-by", "text"},
		{"--list-search-history-json", "--sort-by", "length"},
	} {
		var out, errOut bytes.Buffer
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || (!cli.listSearchHistory && !cli.listSearchHistoryJSON) {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	var out, errOut bytes.Buffer
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, flag := range []string{"--list-search-history", "--list-search-history-json"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatalf("help missing %s", flag)
		}
	}
	bad := [][]string{
		{"--list-search-history", "--sort-by", "bogus"},
		{"--list-search-history-json", "--sort-by", "offset"},
		{"--list-search-history", "--stats"},
		{"--list-search-history-json", "--clear-search-history"},
		{"--list-search-history", "--list-search-history-json"},
		{"--list-search-history", "--query", ""},
	}
	for _, args := range bad {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	var o, e bytes.Buffer
	if got := parseArgsFull([]string{"--sort-by", "text"}, &o, &e); got.run || got.code != 2 {
		t.Fatalf("--sort-by alone should fail: %+v", got)
	}
	if got := parseArgsFull([]string{"--limit", "2"}, &o, &e); got.run || got.code != 2 {
		t.Fatalf("--limit alone should fail: %+v", got)
	}
}

func TestRunListSearchHistory(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/h.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	// Empty/missing setting prints zero entries and [].
	var out, errOut bytes.Buffer
	if code := runListSearchHistory(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 search history entries\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListSearchHistoryJSON(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "[]\n" {
		t.Fatalf("empty json: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Invalid JSON decodes to empty.
	if err := st.SetSetting(store.KeySearchHistory, "not-json"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListSearchHistory(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 search history entries\n" {
		t.Fatalf("invalid: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if err := st.SetSetting(store.KeySearchHistory, `["s:miles","a:kind","t:blue","  ","a:kind"]`); err != nil {
		t.Fatal(err)
	}
	// Default order: stored newest first, blank/dedup dropped by DecodeSearchHistory.
	out.Reset()
	if code := runListSearchHistory(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "s:miles\na:kind\nt:blue\n3 search history entries\n" {
		t.Fatalf("default: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// --sort-by text (case-insensitive, stable) and length.
	out.Reset()
	if code := runListSearchHistory(st, "", "text", 0, &out, &errOut); code != 0 || out.String() != "a:kind\ns:miles\nt:blue\n3 search history entries\n" {
		t.Fatalf("text: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListSearchHistory(st, "", "length", 0, &out, &errOut); code != 0 || out.String() != "a:kind\nt:blue\ns:miles\n3 search history entries\n" {
		t.Fatalf("length: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// --query and --limit.
	out.Reset()
	if code := runListSearchHistoryJSON(st, "kind", "", 0, &out, &errOut); code != 0 || out.String() != "[\n  \"a:kind\"\n]\n" {
		t.Fatalf("query json: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListSearchHistory(st, "", "", 2, &out, &errOut); code != 0 || out.String() != "s:miles\na:kind\n2 search history entries\n" {
		t.Fatalf("limit: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListSearchHistoryJSON(st, "missing", "", 0, &out, &errOut); code != 0 || out.String() != "[]\n" {
		t.Fatalf("no match json: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Read-only: the setting and other settings stay untouched.
	if err := st.SetSetting(store.KeyLanguage, "zh"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListSearchHistory(st, "miles", "", 0, &out, &errOut); code != 0 || out.String() != "s:miles\n1 search history entries\n" {
		t.Fatalf("filter: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeySearchHistory); !strings.Contains(raw, "t:blue") {
		t.Fatalf("setting changed: %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyLanguage); raw != "zh" {
		t.Fatalf("other setting changed: %q", raw)
	}
}
