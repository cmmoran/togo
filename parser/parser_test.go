package parser

import (
	"strings"
	"testing"
)

func TestParsePrefixWithDriver(t *testing.T) {
	name, driver := parsePrefix("-- name: user-select oracle", prefix)
	if name != "user-select" {
		t.Fatalf("unexpected name: %q", name)
	}
	if driver != "oracle" {
		t.Fatalf("unexpected driver: %q", driver)
	}
}

func TestParseStatementWithDriver(t *testing.T) {
	raw := `-- name: user-select-all postgres
SELECT username FROM users;
`
	stmts, err := New().Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(stmts) != 1 {
		t.Fatalf("unexpected statement count: %d", len(stmts))
	}
	if stmts[0].Name != "user-select-all" {
		t.Fatalf("unexpected name: %q", stmts[0].Name)
	}
	if stmts[0].Driver != "postgres" {
		t.Fatalf("unexpected driver: %q", stmts[0].Driver)
	}
}
