package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueueMissingLast(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-missing-last"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queueMissingLast {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--queue-missing-last", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.queueMissingLast || !cli.dryRun {
		t.Fatalf("dry cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-missing-last") {
		t.Fatal("help missing --queue-missing-last")
	}
	for _, args := range [][]string{
		{"--queue-missing-last", "--queue-reverse"},
		{"--queue-missing-last", "--stats"},
		{"--queue-missing-last", "--queue-prune"},
		{"--queue-missing-last", "--clear-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueMissingLast(t *testing.T) {
	st, _ := queueInsertStore(t)
	// Queue: a, missing1, b, missing2, c.
	if err := saveQueueIDs(st, []string{"a", "missing1", "b", "missing2", "c"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueMissingLast(st, true, &out, &errOut); code != 0 || out.String() != "Would move 2 missing entries to the end of the queue\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","missing1","b","missing2","c"]` {
		t.Fatalf("dry changed queue: %s", raw)
	}
	out.Reset()
	if code := runQueueMissingLast(st, false, &out, &errOut); code != 0 || out.String() != "Moved 2 missing entries to the end of the queue\n" {
		t.Fatalf("run: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","c","missing1","missing2"]` {
		t.Fatalf("queue = %s", raw)
	}
	// Second run: already ordered, reports 0, order unchanged.
	out.Reset()
	if code := runQueueMissingLast(st, false, &out, &errOut); code != 0 || out.String() != "Moved 0 missing entries to the end of the queue\n" {
		t.Fatalf("second: code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","c","missing1","missing2"]` {
		t.Fatalf("queue after second = %s", raw)
	}
	// All-present queue unchanged.
	if err := saveQueueIDs(st, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueMissingLast(st, false, &out, &errOut); code != 0 || out.String() != "Moved 0 missing entries to the end of the queue\n" {
		t.Fatalf("present: code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b"]` {
		t.Fatalf("present queue = %s", raw)
	}
}
