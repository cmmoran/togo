package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/urfave/cli"

	"github.com/cmmoran/togo/parser"
	"github.com/cmmoran/togo/template"
)

type sqlParams struct {
	Package    string
	Dialect    string
	Statements []*parser.Statement
}

var sqlCommand = cli.Command{
	Name:   "sql",
	Usage:  "embed sql statements",
	Action: sqlAction,
	Flags: []cli.Flag{
		cli.StringFlag{
			Name:  "package",
			Value: "sql",
		},
		cli.StringFlag{
			Name:  "dialect",
			Value: "sqlite3",
		},
		cli.StringFlag{
			Name:  "input",
			Value: "files/*.sql",
		},
		cli.StringFlag{
			Name:  "output",
			Value: "sql_gen.go",
		},
	},
}

func sqlAction(c *cli.Context) error {
	pattern := c.Args().First()
	if pattern == "" {
		pattern = c.String("input")
	}

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}

	dialect, err := normalizeDialect(c.String("dialect"))
	if err != nil {
		return err
	}

	params := sqlParams{
		Package: c.String("package"),
		Dialect: dialect,
	}

	parse := parser.New()
	for _, match := range matches {
		statements, perr := parse.ParseFile(match)
		if perr != nil {
			return perr
		}
		for _, stmt := range statements {
			applies, ferr := statementApplies(stmt.Driver, dialect)
			if ferr != nil {
				return fmt.Errorf("%s: statement %q: %w", match, stmt.Name, ferr)
			}
			if applies {
				params.Statements = append(params.Statements, stmt)
			}
		}
	}

	wr := os.Stdout
	if output := c.String("output"); output != "" {
		wr, err = os.Create(output)
		if err != nil {
			return err
		}
		defer wr.Close()
	}

	return template.Execute(wr, "sql.tmpl", params)
}
