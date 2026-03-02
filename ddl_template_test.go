package main

import (
	"bytes"
	"strings"
	"testing"

	templ "github.com/cmmoran/togo/template"
)

func renderDDL(t *testing.T, dialect string) string {
	t.Helper()
	var buf bytes.Buffer
	err := templ.Execute(&buf, "ddl.tmpl", migrationParams{
		Package: "ddl",
		Dialect: dialect,
	})
	if err != nil {
		t.Fatalf("template execution failed: %v", err)
	}
	return buf.String()
}

func TestDDLTemplateOracle(t *testing.T) {
	rendered := renderDDL(t, "oracle")
	if !strings.Contains(rendered, "VALUES (:1)") {
		t.Fatalf("expected oracle bind placeholder in template output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "EXECUTE IMMEDIATE 'CREATE TABLE migrations") {
		t.Fatalf("expected oracle create table block in template output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "SQLCODE != -955") {
		t.Fatalf("expected ORA-00955 handling in template output:\n%s", rendered)
	}
}

func TestDDLTemplatePostgresPlaceholder(t *testing.T) {
	rendered := renderDDL(t, "postgres")
	if !strings.Contains(rendered, "VALUES ($1)") {
		t.Fatalf("expected postgres bind placeholder in template output:\n%s", rendered)
	}
}

func TestDDLTemplateSQLitePlaceholder(t *testing.T) {
	rendered := renderDDL(t, "sqlite3")
	if !strings.Contains(rendered, "VALUES (?)") {
		t.Fatalf("expected sqlite bind placeholder in template output:\n%s", rendered)
	}
}
