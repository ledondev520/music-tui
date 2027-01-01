package store

import (
	"fmt"
	"testing"
)

func TestDecodeSearchHistory(t *testing.T) {
	if got := DecodeSearchHistory(""); len(got) != 0 {
		t.Fatalf("empty = %v", got)
	}
	for _, bad := range []string{"not json", `{"a":1}`, `[1,2]`} {
		if got := DecodeSearchHistory(bad); len(got) != 0 {
			t.Fatalf("bad %q decoded to %v", bad, got)
		}
	}
	got := DecodeSearchHistory(`[" s:miles ","a:kind","","s:miles","x"]`)
	want := []string{"s:miles", "a:kind", "x"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("decoded = %v, want %v", got, want)
	}
	// Cap at SearchHistoryLimit.
	items := make([]string, SearchHistoryLimit+10)
	for i := range items {
		items[i] = fmt.Sprintf("q%d", i)
	}
	capped := DecodeSearchHistory(EncodeSearchHistory(items))
	if len(capped) != SearchHistoryLimit || capped[0] != "q0" {
		t.Fatalf("capped len=%d first=%q", len(capped), capped[0])
	}
	if EncodeSearchHistory(nil) != "" {
		t.Fatal("empty encode should be blank")
	}
	round := []string{"one", `two "quoted"`}
	if fmt.Sprint(DecodeSearchHistory(EncodeSearchHistory(round))) != fmt.Sprint(round) {
		t.Fatalf("round trip failed")
	}
}
