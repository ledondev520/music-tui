package main

import (
	"strings"
	"testing"
)

const sampleREADME = "# Title\n\nintro\n\n" + begin + "\n\nold table\n\n" + end + "\n\nfooter\n"

func TestReplaceGeneratedBlockUpdatesTable(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "### Section\n\n| a | b |\n")
	if err != nil {
		t.Fatalf("replaceGeneratedBlock: %v", err)
	}
	if !strings.Contains(out, "### Section") {
		t.Errorf("table not inserted: %q", out)
	}
	if strings.Contains(out, "old table") {
		t.Errorf("old table left behind: %q", out)
	}
	if !strings.HasPrefix(out, "# Title\n\nintro\n\n"+begin+"\n\n") {
		t.Errorf("prefix before marker changed: %q", out)
	}
	if !strings.HasSuffix(out, "\n\n"+end+"\n\nfooter\n") {
		t.Errorf("suffix after marker changed: %q", out)
	}
}

func TestReplaceGeneratedBlockIsIdempotent(t *testing.T) {
	table := "### S\n\n| k | v |\n"
	first, err := replaceGeneratedBlock(sampleREADME, table)
	if err != nil {
		t.Fatal(err)
	}
	second, err := replaceGeneratedBlock(first, table)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("not idempotent:\nfirst:  %q\nsecond: %q", first, second)
	}
}

func TestReplaceGeneratedBlockTrimsTrailingNewlines(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "row\n\n\n")
	if err != nil {
		t.Fatal(err)
	}
	want := begin + "\n\nrow\n\n" + end
	if !strings.Contains(out, want) {
		t.Fatalf("block = %q, want to contain %q", out, want)
	}
}

func TestReplaceGeneratedBlockPreservesEmptyTable(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "")
	if err != nil {
		t.Fatal(err)
	}
	want := begin + "\n\n\n\n" + end
	if !strings.Contains(out, want) {
		t.Fatalf("empty table block = %q, want %q", out, want)
	}
}

func TestReplaceGeneratedBlockErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"no markers", "# README\n"},
		{"missing end", startOnly()},
		{"missing begin", endOnly()},
		{"end before begin", end + "\n" + begin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := replaceGeneratedBlock(tc.src, "x"); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func startOnly() string { return "a\n" + begin + "\nb\n" }
func endOnly() string   { return "a\n" + end + "\nb\n" }
