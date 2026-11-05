package gparser

import (
	"testing"

	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/formatter"
)

// TestPartitionSelection425 covers partition/subpartition selection in DML and
// TRUNCATE, which OceanBase 4.2.5 accepts on every partitioned table.
func TestPartitionSelection425(t *testing.T) {
	cases := []string{
		"INSERT INTO t PARTITION (p0) VALUES (1)",
		"INSERT INTO t PARTITION (p0, p1) (id, v) VALUES (1, 2)",
		"INSERT INTO t PARTITION (p0) SET id = 1",
		"REPLACE INTO t PARTITION (p0) VALUES (1)",
		"SELECT * FROM t PARTITION (p0, p1)",
		"SELECT * FROM t PARTITION (p0) AS x WHERE x.id = 1",
		"SELECT * FROM t SUBPARTITION (sp0, sp1)",
		"UPDATE t PARTITION (p0) SET id = 1 WHERE id = 2",
		"DELETE FROM t PARTITION (p0, p1) WHERE id = 1",
		"TRUNCATE TABLE t PARTITION (p0)",
		"TRUNCATE TABLE t PARTITION (p0, p1)",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			out := formatter.Format(st[0])
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reformat %q: %v", out, err)
			}
		})
	}

	st := parseAll(t, "TRUNCATE TABLE t PARTITION (p0, p1)")
	if tr := st[0].(*ast.TruncateStmt); len(tr.Partitions) != 2 {
		t.Fatalf("truncate partitions: %+v", tr)
	}
}

// TestRandomPartition425 covers RANDOM partitioning with a count or a tablet
// size, both accepted by OceanBase 4.2.5.
func TestRandomPartition425(t *testing.T) {
	cases := []struct {
		sql   string
		count bool
		size  bool
	}{
		{"CREATE TABLE t (id INT) PARTITION BY RANDOM", false, false},
		{"CREATE TABLE t (id INT) PARTITION BY RANDOM PARTITIONS 4", true, false},
		{"CREATE TABLE t (id INT) PARTITION BY RANDOM SIZE ('16M')", false, true},
		{"CREATE TABLE t (id INT) PARTITION BY RANDOM PARTITIONS 4 SIZE ('16M')", true, true},
	}
	for _, c := range cases {
		t.Run(c.sql, func(t *testing.T) {
			st := parseAll(t, c.sql)
			ct := st[0].(*ast.CreateTableStmt)
			ps := ct.Partition
			if ps == nil || ps.Kind != ast.PartitionRandom {
				t.Fatalf("random spec: %+v", ps)
			}
			if (ps.Count != nil) != c.count || (ps.Size != nil) != c.size {
				t.Fatalf("count/size: %+v", ps)
			}
			out := formatter.Format(ct)
			again := parseAll(t, out)
			if got := formatter.Format(again[0]); got != out {
				t.Fatalf("format round trip: %q -> %q", out, got)
			}
		})
	}
}

// TestFunctionalIndex425 covers expression index columns such as
// KEY idx ((CAST(v->'$.k' AS CHAR(32)))) used for JSON indexing.
func TestFunctionalIndex425(t *testing.T) {
	cases := []string{
		"CREATE TABLE t (id INT, KEY idx ((id + 1)))",
		"CREATE TABLE t (id INT PRIMARY KEY, v JSON, KEY idx ((CAST(v->'$.k' AS CHAR(32)))))",
		"CREATE INDEX idx ON t ((id + 1))",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			out := formatter.Format(st[0])
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reformat %q: %v", out, err)
			}
		})
	}

	st := parseAll(t, "CREATE TABLE t (id INT, KEY idx ((id + 1) DESC))")
	ct := st[0].(*ast.CreateTableStmt)
	var cols []ast.IndexCol
	for _, c := range ct.Constraints {
		if len(c.IndexCols) > 0 {
			cols = c.IndexCols
		}
	}
	if len(cols) != 1 || cols[0].Expr == nil || !cols[0].Desc {
		t.Fatalf("functional index column: %+v", cols)
	}
}
