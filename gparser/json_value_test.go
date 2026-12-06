package gparser

import (
	"testing"

	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/formatter"
	jsonpkg "github.com/zetatez/ob-sql-parser/json"
)

// TestJsonValueClauses covers the JSON_VALUE / JSON_QUERY trailing clauses reported in
// issue #1: RETURNING type [CHARSET cs], ON EMPTY and ON ERROR.
func TestJsonValueClauses(t *testing.T) {
	cases := []string{
		"SELECT json_value(`properties`, '$.a' RETURNING char(512))",
		"SELECT json_value(`properties`, '$.a' RETURNING char(512) charset utf8mb4)",
		"SELECT json_value(`properties`, '$.a' RETURNING char(512) charset utf8mb4 null on empty)",
		"SELECT json_value(`properties`, '$.a' RETURNING char(512) charset utf8mb4 null on empty null on error)",
		"SELECT json_value(`properties`, '$.a' RETURNING number(20, 6) null on empty null on error)",
		"SELECT json_value(`properties`, '$.a' null on empty)",
		"SELECT json_value(`properties`, '$.a' error on error)",
		"SELECT json_value(`properties`, '$.a' default 'x' on empty default 0 on error)",
		"SELECT json_query(`properties`, '$.a' RETURNING json null on error)",
		"SELECT json_query(`properties`, '$.a' RETURNING char(64) character set utf8mb4 error on empty)",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			fc := firstFuncCall(t, st[0])
			if fc.Json == nil {
				t.Fatalf("json clauses dropped from AST: %+v", fc)
			}
			out := formatter.Format(st[0])
			again := parseAll(t, out)
			if got := formatter.Format(again[0]); got != out {
				t.Fatalf("not idempotent\n  once: %s\n  twice: %s", out, got)
			}
			data, err := jsonpkg.Marshal(st[0])
			if err != nil {
				t.Fatalf("json marshal: %v", err)
			}
			back, err := jsonpkg.Unmarshal(data)
			if err != nil {
				t.Fatalf("json unmarshal: %v", err)
			}
			if got := formatter.Format(back); got != out {
				t.Fatalf("json not preserved\n  want: %s\n  got:  %s", out, got)
			}
		})
	}
}

// TestJsonValueClauseAST pins the parsed form of the clause set from issue #1.
func TestJsonValueClauseAST(t *testing.T) {
	sql := "SELECT json_value(`properties`, '$.a' RETURNING char(512) charset utf8mb4 null on empty null on error)"
	fc := firstFuncCall(t, parseAll(t, sql)[0])
	j := fc.Json
	if j.Returning != "char" || len(j.ReturningArgs) != 1 {
		t.Fatalf("returning = %q %v", j.Returning, j.ReturningArgs)
	}
	if j.Charset != "utf8mb4" {
		t.Fatalf("charset = %q", j.Charset)
	}
	if j.OnEmpty == nil || j.OnEmpty.Type != "NULL" {
		t.Fatalf("on empty = %+v", j.OnEmpty)
	}
	if j.OnError == nil || j.OnError.Type != "NULL" {
		t.Fatalf("on error = %+v", j.OnError)
	}
	out := formatter.Format(parseAll(t, sql)[0])
	if got := formatter.Format(parseAll(t, out)[0]); got != out {
		t.Fatalf("not idempotent\n  once: %s\n  twice: %s", out, got)
	}
}

// TestJsonValuePlainCall guards the other direction: a call with no trailing
// clause still goes through the generic argument list and carries no options.
func TestJsonValuePlainCall(t *testing.T) {
	fc := firstFuncCall(t, parseAll(t, "SELECT json_value(`properties`, '$.a')")[0])
	if fc.Json != nil {
		t.Fatalf("unexpected json clauses: %+v", fc.Json)
	}
	if len(fc.Args) != 2 {
		t.Fatalf("args = %d, want 2", len(fc.Args))
	}
}

// TestShowCreateTableJsonValueGeneratedColumn reproduces issue #1 end to end:
// SHOW CREATE TABLE item, whose generated columns call JSON_VALUE with a
// RETURNING clause, used to fail the whole statement.
func TestShowCreateTableJsonValueGeneratedColumn(t *testing.T) {
	// Verbatim from issue #1 (only the INSERT-authoring whitespace is kept as
	// written by SHOW CREATE TABLE).
	sql := "CREATE TABLE `item` (" +
		"`id` bigint(20) NOT NULL AUTO_INCREMENT," +
		"`gmt_create` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP," +
		"`gmt_modified` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP," +
		"`workspace` varchar(32) NOT NULL," +
		"`category_code` varchar(128) NOT NULL," +
		"`root_category_code` varchar(128) NOT NULL," +
		"`sn` varchar(128) NOT NULL," +
		"`properties` text DEFAULT NULL," +
		"`effective_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP," +
		"`version` int(11) NOT NULL DEFAULT '1'," +
		"`_index_a` varchar(255) GENERATED ALWAYS AS (json_value(`properties`,'$._index_a' RETURNING char(512) charset utf8mb4 null on empty null on error)) VIRTUAL," +
		"`_index_b` varchar(255) GENERATED ALWAYS AS (json_value(`properties`,'$._index_b' RETURNING char(512) charset utf8mb4 null on empty null on error)) VIRTUAL," +
		"`_index_c` varchar(255) GENERATED ALWAYS AS (json_value(`properties`,'$._index_c' RETURNING char(512) charset utf8mb4 null on empty null on error)) VIRTUAL," +
		"`_index_1` decimal(20,6) GENERATED ALWAYS AS (json_value(`properties`,'$._index_1' RETURNING number(20,6) null on empty null on error)) VIRTUAL," +
		"`_index_2` decimal(20,6) GENERATED ALWAYS AS (json_value(`properties`,'$._index_2' RETURNING number(20,6) null on empty null on error)) VIRTUAL," +
		"`_index_3` decimal(20,6) GENERATED ALWAYS AS (json_value(`properties`,'$._index_3' RETURNING number(20,6) null on empty null on error)) VIRTUAL," +
		"`expire_time` timestamp NULL DEFAULT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `idx_item_cate_a` (`workspace`, `category_code`, `_index_a`, `version`)," +
		"KEY `idx_item_cate_c` (`workspace`, `category_code`, `_index_c`, `version`)," +
		"KEY `idx_item_cat_3` (`workspace`, `category_code`, `_index_3`, `version`)," +
		"KEY `idx_item_cat_2` (`workspace`, `category_code`, `_index_2`, `version`)," +
		"KEY `idx_item_root_2` (`workspace`, `root_category_code`, `_index_2`, `version`)," +
		"KEY `idx_item_root_a` (`workspace`, `root_category_code`, `_index_a`, `version`)," +
		"KEY `idx_item_root_3` (`workspace`, `root_category_code`, `_index_3`, `version`)," +
		"KEY `idx_item_root_b` (`workspace`, `root_category_code`, `_index_b`, `version`)," +
		"KEY `idx_item_root_c` (`workspace`, `root_category_code`, `_index_c`, `version`)," +
		"KEY `idx_item_root_1` (`workspace`, `root_category_code`, `_index_1`, `version`)," +
		"KEY `root_category_code_effective_time` (`workspace`, `root_category_code`, `effective_time`)," +
		"KEY `idx_item_cat_1` (`workspace`, `category_code`, `_index_1`, `version`)," +
		"KEY `idx_item_cate_b` (`workspace`, `category_code`, `_index_b`, `version`)," +
		"KEY `idx_item_cat_sn_current` (`workspace`, `category_code`, `sn`, `expire_time`, `effective_time`)" +
		") AUTO_INCREMENT = 12636007 DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC"

	st := parseAll(t, sql)
	ct := st[0].(*ast.CreateTableStmt)
	if len(ct.Columns) != 17 {
		t.Fatalf("columns = %d, want 17", len(ct.Columns))
	}
	for _, name := range []string{"_index_a", "_index_b", "_index_c", "_index_1", "_index_2", "_index_3"} {
		var found *ast.ColumnDef
		for _, c := range ct.Columns {
			if c.Name == name {
				found = c
			}
		}
		if found == nil || found.Generated == nil {
			t.Fatalf("%s: generated expression missing", name)
		}
		fc := generatedFuncCall(t, found.Generated)
		if fc.Json == nil || fc.Json.OnEmpty == nil || fc.Json.OnError == nil {
			t.Fatalf("%s: json clauses dropped: %+v", name, fc.Json)
		}
	}

	out := formatter.Format(st[0])
	again := parseAll(t, out)
	if got := formatter.Format(again[0]); got != out {
		t.Fatalf("not idempotent\n  once: %s\n  twice: %s", out, got)
	}
}

// generatedFuncCall digs the json_value(...) call out of a generated-column
// expression: either the call itself or a single parenthesized call.
func generatedFuncCall(t *testing.T, e ast.Expression) *ast.FuncCall {
	t.Helper()
	if p, ok := e.(*ast.ParenExpr); ok {
		e = p.Expr
	}
	fc, ok := e.(*ast.FuncCall)
	if !ok {
		t.Fatalf("generated expression is %T, want *ast.FuncCall", e)
	}
	return fc
}

// TestIssue1AlterTable keeps the migration statements from issue #1 covered.
func TestIssue1AlterTable(t *testing.T) {
	cases := []string{
		"ALTER TABLE item MODIFY effective_time TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)",
		"ALTER TABLE item MODIFY expire_time TIMESTAMP(3) NULL",
		"ALTER TABLE item_relation MODIFY effective_time TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)",
		"ALTER TABLE item_relation MODIFY expire_time TIMESTAMP(3) NULL",
	}
	for _, sql := range cases {
		out := formatter.Format(parseAll(t, sql)[0])
		// The canonical form spells out MODIFY COLUMN and lowercases the
		// function name; what must hold is that it parses back unchanged.
		if got := formatter.Format(parseAll(t, out)[0]); got != out {
			t.Fatalf("not idempotent for %q\n  once: %s\n  twice: %s", sql, out, got)
		}
	}
}

// firstFuncCall returns the first *ast.FuncCall in the first select item of st.
func firstFuncCall(t *testing.T, st ast.Statement) *ast.FuncCall {
	t.Helper()
	sel, ok := st.(*ast.SelectStmt)
	if !ok || len(sel.Bodies) == 0 || len(sel.Bodies[0].Items) == 0 {
		t.Fatalf("not a select with items: %T", st)
	}
	fc, ok := sel.Bodies[0].Items[0].Expr.(*ast.FuncCall)
	if !ok {
		t.Fatalf("first select item is %T, want *ast.FuncCall", sel.Bodies[0].Items[0].Expr)
	}
	return fc
}
