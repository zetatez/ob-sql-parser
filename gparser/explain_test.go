package gparser

import (
	"testing"

	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/formatter"
)

// TestExplainModes covers every explain mode OB 4.2.5 accepts
// (sql_parser_mysql_mode.y:12741-12787), including the display suffix and the
// FORMAT=/INTO/SET STATEMENT_ID forms.
func TestExplainModes(t *testing.T) {
	cases := []struct {
		sql    string
		typ    string
		disp   string
		format string
	}{
		{"EXPLAIN SELECT 1", "", "", ""},
		{"EXPLAIN BASIC SELECT 1", "BASIC", "", ""},
		{"EXPLAIN OUTLINE SELECT 1", "OUTLINE", "", ""},
		{"EXPLAIN EXTENDED SELECT 1", "EXTENDED", "", ""},
		{"EXPLAIN EXTENDED_NOADDR SELECT 1", "EXTENDED_NOADDR", "", ""},
		{"EXPLAIN PLANREGRESS SELECT 1", "PLANREGRESS", "", ""},
		{"EXPLAIN PARTITIONS SELECT 1", "PARTITIONS", "", ""},
		{"EXPLAIN PRETTY SELECT 1", "", "PRETTY", ""},
		{"EXPLAIN PRETTY_COLOR SELECT 1", "", "PRETTY_COLOR", ""},
		{"EXPLAIN BASIC PRETTY SELECT 1", "BASIC", "PRETTY", ""},
		{"EXPLAIN OUTLINE PRETTY_COLOR SELECT 1", "OUTLINE", "PRETTY_COLOR", ""},
		{"EXPLAIN EXTENDED PRETTY SELECT 1", "EXTENDED", "PRETTY", ""},
		{"EXPLAIN PARTITIONS PRETTY SELECT 1", "PARTITIONS", "PRETTY", ""},
		{"EXPLAIN FORMAT = JSON SELECT 1", "", "", "json"},
		{"EXPLAIN FORMAT = TRADITIONAL SELECT 1", "", "", "traditional"},
		// ANALYZE is expressed as a bare word by OB (superset here).
		{"EXPLAIN ANALYZE SELECT 1", "ANALYZE", "", ""},
	}
	for _, c := range cases {
		t.Run(c.sql, func(t *testing.T) {
			st := parseAll(t, c.sql)
			ex, ok := st[0].(*ast.ExplainStmt)
			if !ok {
				t.Fatalf("got %T", st[0])
			}
			if ex.ExplainType != c.typ || ex.DisplayType != c.disp || ex.Format != c.format {
				t.Fatalf("type/display/format = %q/%q/%q, want %q/%q/%q",
					ex.ExplainType, ex.DisplayType, ex.Format, c.typ, c.disp, c.format)
			}
			if ex.Stmt == nil {
				t.Fatal("explained statement lost")
			}
			// The formatter must reproduce the mode so the output re-parses.
			out := formatter.Format(ex)
			back := parseAll(t, out)
			if got := formatter.Format(back[0]); got != out {
				t.Fatalf("format round trip: %q -> %q", out, got)
			}
		})
	}
}

// TestExplainTargets covers the explainable statements and the plan-cache
// forms (EXPLAIN INTO t SET STATEMENT_ID = '...') plus FOR CONNECTION.
func TestExplainTargets(t *testing.T) {
	cases := []string{
		"EXPLAIN SELECT * FROM t WHERE a = 1",
		"EXPLAIN INSERT INTO t VALUES (1)",
		"EXPLAIN UPDATE t SET a = 1",
		"EXPLAIN DELETE FROM t",
		"EXPLAIN FOR CONNECTION 7",
		"EXPLAIN INTO plan_table SELECT 1",
		"EXPLAIN INTO plan_table SET STATEMENT_ID = 'st1' SELECT 1",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			ex, ok := st[0].(*ast.ExplainStmt)
			if !ok {
				t.Fatalf("got %T", st[0])
			}
			out := formatter.Format(ex)
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reparse %q: %v", out, err)
			}
		})
	}

	st := parseAll(t, "EXPLAIN INTO plan_table SET STATEMENT_ID = 'st1' SELECT 1")
	ex := st[0].(*ast.ExplainStmt)
	if ex.Into == nil || ex.Into.Parts[0] != "plan_table" || ex.StatementID != "st1" {
		t.Fatalf("into/statement id: %+v", ex)
	}
}

// TestExplainTableIsDescribe covers OB's explain_or_desc: a bare table name
// after EXPLAIN/DESC/DESCRIBE means "show columns", with an optional column
// name or LIKE pattern (sql_parser_mysql_mode.y:13539).
func TestExplainTableIsDescribe(t *testing.T) {
	cases := []struct {
		sql  string
		want string // formatter output; DESCRIBE carries the optional filter
	}{
		{"DESC t", "DESCRIBE t"},
		{"DESCRIBE t", "DESCRIBE t"},
		{"EXPLAIN t", "DESCRIBE t"},
		{"DESC t col", "DESCRIBE t col"},
		{"DESCRIBE db.t col", "DESCRIBE db.t col"},
		{"EXPLAIN t 'c%'", "DESCRIBE t 'c%'"},
	}
	for _, c := range cases {
		t.Run(c.sql, func(t *testing.T) {
			st := parseAll(t, c.sql)
			sh, ok := st[0].(*ast.ShowStmt)
			if !ok {
				t.Fatalf("got %T", st[0])
			}
			if sh.Kind != "describe table" || sh.Target == nil {
				t.Fatalf("describe: %+v", sh)
			}
			out := formatter.Format(sh)
			if out != c.want {
				t.Fatalf("format = %q, want %q", out, c.want)
			}
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reparse %q: %v", out, err)
			}
		})
	}
}
