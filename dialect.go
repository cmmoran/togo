package main

import (
	"fmt"
	"strings"
)

// normalizeDialect converts supported aliases into canonical dialect names.
func normalizeDialect(raw string) (string, error) {
	dialect := strings.TrimSpace(strings.ToLower(raw))
	switch dialect {
	case "sqlite", "sqlite3":
		return "sqlite3", nil
	case "postgres", "postgresql":
		return "postgres", nil
	case "mysql":
		return "mysql", nil
	case "mariadb":
		return "mariadb", nil
	case "sqlserver", "sql-server", "mssql":
		return "sqlserver", nil
	case "oracle", "ora", "go-ora", "goora":
		return "oracle", nil
	default:
		return "", fmt.Errorf("unsupported dialect %q", raw)
	}
}

// statementApplies reports whether a statement tagged with stmtDriver should be
// included for the target dialect.
func statementApplies(stmtDriver, targetDialect string) (bool, error) {
	if strings.TrimSpace(stmtDriver) == "" {
		return true, nil
	}
	driver, err := normalizeDialect(stmtDriver)
	if err != nil {
		return false, fmt.Errorf("unsupported statement driver %q", stmtDriver)
	}
	return driver == targetDialect, nil
}
