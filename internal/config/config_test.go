package config

import (
	"strings"
	"testing"
)

func TestParseAdminTokens(t *testing.T) {
	a, b := strings.Repeat("a", minAdminTokenLen), strings.Repeat("b", minAdminTokenLen)

	got, err := parseAdminTokens("alice:" + a + ", bob:" + b + ",")
	if err != nil {
		t.Fatalf("valid tokens: %v", err)
	}
	if len(got) != 2 || got["alice"] != a || got["bob"] != b {
		t.Errorf("parsed %v", got)
	}
	if got, err := parseAdminTokens(""); err != nil || len(got) != 0 {
		t.Errorf("empty = %v, %v; want no identities and no error", got, err)
	}

	for name, raw := range map[string]string{
		"no name":            a,
		"empty name":         ":" + a,
		"short token":        "alice:hunter2",
		"duplicate identity": "alice:" + a + ",alice:" + b,
		"shared token":       "alice:" + a + ",bob:" + a,
	} {
		_, err := parseAdminTokens(raw)
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		if strings.Contains(err.Error(), a) || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: error leaks the token: %v", name, err)
		}
	}
}
