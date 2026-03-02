package main

import "testing"

func TestNormalizeDialect(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "sqlite", want: "sqlite3"},
		{input: "sqlite3", want: "sqlite3"},
		{input: "postgresql", want: "postgres"},
		{input: "mssql", want: "sqlserver"},
		{input: "go-ora", want: "oracle"},
		{input: "oracle", want: "oracle"},
	}
	for _, test := range tests {
		got, err := normalizeDialect(test.input)
		if err != nil {
			t.Fatalf("normalizeDialect(%q) failed: %v", test.input, err)
		}
		if got != test.want {
			t.Fatalf("normalizeDialect(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestNormalizeDialectUnsupported(t *testing.T) {
	if _, err := normalizeDialect("unknown"); err == nil {
		t.Fatal("expected unsupported dialect error")
	}
}

func TestStatementApplies(t *testing.T) {
	applies, err := statementApplies("", "oracle")
	if err != nil {
		t.Fatalf("statementApplies failed: %v", err)
	}
	if !applies {
		t.Fatal("expected untagged statement to apply")
	}

	applies, err = statementApplies("go-ora", "oracle")
	if err != nil {
		t.Fatalf("statementApplies failed: %v", err)
	}
	if !applies {
		t.Fatal("expected go-ora tag to apply to oracle dialect")
	}

	applies, err = statementApplies("postgres", "oracle")
	if err != nil {
		t.Fatalf("statementApplies failed: %v", err)
	}
	if applies {
		t.Fatal("expected postgres statement not to apply to oracle dialect")
	}
}

func TestStatementAppliesUnsupportedDriver(t *testing.T) {
	if _, err := statementApplies("invalid-driver", "oracle"); err == nil {
		t.Fatal("expected unsupported statement driver error")
	}
}
