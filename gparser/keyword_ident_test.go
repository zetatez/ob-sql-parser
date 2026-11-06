package gparser

import (
	"testing"

	"github.com/zetatez/ob-sql-parser/feature"
	"github.com/zetatez/ob-sql-parser/formatter"
	"github.com/zetatez/ob-sql-parser/lexer"
	"github.com/zetatez/ob-sql-parser/version"
)

// TestNonReservedKeywordAsIdentifier covers words that are keyword terminals in
// some statements yet legal as column/table names, which OB's grammar allows by
// classifying them non-reserved. `status` is the case that surfaced this: it is
// a terminal for SHOW STATUS / FLUSH STATUS, so `WHERE status = 1` needs the
// parser to fall back to an identifier.
func TestNonReservedKeywordAsIdentifier(t *testing.T) {
	cases := []string{
		"DELETE FROM t WHERE status = 1",
		"SELECT status FROM t",
		"SELECT t.status FROM t WHERE t.status = 1",
		"UPDATE t SET status = 2 WHERE status = 1",
		"SELECT * FROM t ORDER BY status",
		"SELECT status, COUNT(*) FROM t GROUP BY status",
		"CREATE TABLE t (status INT)",
		"CREATE TABLE t (status INT, KEY idx (status))",
		// Other non-reserved words that are keyword terminals elsewhere.
		"SELECT comment, time, level, mode, query, point FROM t",
		"CREATE TABLE t (comment INT, time INT, level INT, mode INT, query INT, point INT)",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			if st[0] == nil {
				t.Fatal("nil statement")
			}
			// The fallback must keep the word intact, not drop or rename it.
			out := formatter.Format(st[0])
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reparse %q: %v", out, err)
			}
		})
	}
}

// TestKeywordPositionsStillKeywords guards the other direction: the identifier
// fallback must not stop these words from being keywords where the grammar
// needs them.
func TestKeywordPositionsStillKeywords(t *testing.T) {
	cases := []string{
		"SHOW STATUS",
		"SHOW GLOBAL STATUS",
		"SHOW SESSION STATUS",
		"SHOW TABLE STATUS",
		"SHOW FUNCTION STATUS",
		"SHOW PROCEDURE STATUS",
		"FLUSH STATUS",
		"SHOW ENGINE InnoDB STATUS",
		"CREATE TABLE t (id INT, PRIMARY KEY (id), KEY idx (id))",
		"CREATE TABLE t (id INT, INDEX idx (id))",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			if _, err := parseSQL(sql); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		})
	}
}

// TestReservedWordStillRejectedAsIdentifier ensures the retry loop does not
// turn a hard reserved word into an identifier: `SELECT select FROM t` must
// stay an error, otherwise genuinely invalid SQL would parse.
func TestReservedWordStillRejectedAsIdentifier(t *testing.T) {
	for _, sql := range []string{
		"SELECT select FROM t",
		"SELECT from FROM t",
		"CREATE TABLE t (where INT)",
		// Keyword misuse must not be laundered into an identifier by the
		// fallback: these are missing pieces, not a non-reserved keyword in
		// identifier position.
		"SHOW STATUS GARBAGE",
		"FLUSH STATUS GARBAGE",
		"CREATE TABLE t (status)",
	} {
		if _, err := parseSQL(sql); err == nil {
			t.Errorf("%s should be rejected", sql)
		}
	}
}

// TestDemoteDoesNotBypassGating makes sure the retry path cannot reach a
// statement the version gate rejected: the gate is a version verdict, not a
// syntax problem to work around.
func TestDemoteDoesNotBypassGating(t *testing.T) {
	opts := Options{Version: version.MustParse("4.0.0"), Features: feature.DefaultRegistry()}
	for _, sql := range []string{
		"EXPLAIN EXTENDED SELECT status FROM t",
		"SELECT status FROM t GROUP BY GROUPING SETS ((status))",
	} {
		toks, lexErr := lexer.LexAll(sql, lexOpts)
		if lexErr != nil {
			t.Fatalf("lex %q: %v", sql, lexErr)
		}
		if _, err := Parse(toks, opts); err == nil {
			t.Errorf("%s should be rejected at 4.0.0", sql)
		}
	}
}
