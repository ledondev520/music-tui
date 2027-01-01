package store

import (
	"encoding/json"
	"strings"
)

// SearchHistoryLimit is the maximum number of committed search queries kept
// in the persisted search history and in the in-session ring.
const SearchHistoryLimit = 50

// DecodeSearchHistory parses the search_history setting value: a JSON array
// of strings, newest first.  Missing, malformed or non-string values decode
// to an empty history.  Entries are trimmed, blank entries dropped, duplicates
// removed (first occurrence kept) and the result truncated to
// SearchHistoryLimit.
func DecodeSearchHistory(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, it := range items {
		q := strings.TrimSpace(it)
		if q == "" {
			continue
		}
		if _, dup := seen[q]; dup {
			continue
		}
		seen[q] = struct{}{}
		out = append(out, q)
		if len(out) == SearchHistoryLimit {
			break
		}
	}
	return out
}

// EncodeSearchHistory serialises queries (newest first) as a JSON string
// array; an empty history encodes to the empty string so the setting is
// cleared.
func EncodeSearchHistory(queries []string) string {
	if len(queries) == 0 {
		return ""
	}
	if len(queries) > SearchHistoryLimit {
		queries = queries[:SearchHistoryLimit]
	}
	b, err := json.Marshal(queries)
	if err != nil {
		return ""
	}
	return string(b)
}
