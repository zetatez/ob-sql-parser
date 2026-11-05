package gparser

import (
	"strings"
	"testing"

	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/formatter"
	jsonpkg "github.com/zetatez/ob-sql-parser/json"
	"github.com/zetatez/ob-sql-parser/lexer"
)

func parseSQL(sql string) ([]ast.Statement, error) {
	toks, err := lexer.LexAll(sql, lexOpts)
	if err != nil {
		return nil, err
	}
	return Parse(toks, Options{})
}

// TestAlterTablePartition425 covers partition maintenance statements accepted
// by OceanBase 4.2.5.
func TestAlterTablePartition425(t *testing.T) {
	cases := []string{
		"ALTER TABLE t ADD PARTITION (PARTITION p2 VALUES LESS THAN (20))",
		"ALTER TABLE t DROP PARTITION p0",
		"ALTER TABLE t DROP PARTITION p0, p1",
		"ALTER TABLE t DROP PARTITION (p0, p1)",
		"ALTER TABLE t TRUNCATE PARTITION p0",
		"ALTER TABLE t TRUNCATE PARTITION (p0, p1)",
		"ALTER TABLE t TRUNCATE PARTITION ALL",
		"ALTER TABLE t REORGANIZE PARTITION p0 INTO (PARTITION p0 VALUES LESS THAN (5), PARTITION p1 VALUES LESS THAN (10))",
		"ALTER TABLE t EXCHANGE PARTITION p0 WITH TABLE t2 WITHOUT VALIDATION",
		"ALTER TABLE t EXCHANGE PARTITION p0, p1 WITH TABLE t2 WITH VALIDATION",
		"ALTER TABLE t COALESCE PARTITION 2",
		"ALTER TABLE t PARTITION BY HASH (id) PARTITIONS 4",
		"ALTER TABLE t PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))",
		"ALTER TABLE t MODIFY PARTITION p0 ADD SUBPARTITION (SUBPARTITION sp1, SUBPARTITION sp2)",
		"ALTER TABLE t MODIFY PARTITION p0 ADD SUBPARTITION (SUBPARTITION sp1 VALUES LESS THAN (10), SUBPARTITION sp2 VALUES LESS THAN MAXVALUE)",
		"ALTER TABLE t DROP SUBPARTITION sp1",
		"ALTER TABLE t DROP SUBPARTITION (sp1, sp2)",
		"ALTER TABLE t TRUNCATE SUBPARTITION sp1",
		"ALTER TABLE t TRUNCATE SUBPARTITION (sp1, sp2)",
		"ALTER TABLE t REORGANIZE PARTITION p0, p1 INTO (PARTITION p0 VALUES LESS THAN (5), PARTITION p1 VALUES LESS THAN (10))",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			if _, ok := st[0].(*ast.AlterTableStmt); !ok {
				t.Fatalf("got %T", st[0])
			}
			// 格式化后必须仍可解析，保证 formatter 覆盖这些动作。
			out := formatter.Format(st[0])
			if _, err := parseSQL(out); err != nil {
				t.Fatalf("reformat %q: %v", out, err)
			}
		})
	}
}

// TestPartitionStrategyOrder425 covers the two accepted orders of the
// PARTITIONS count and the SUBPARTITION BY clause in OB 4.2.5.
func TestPartitionStrategyOrder425(t *testing.T) {
	cases := []string{
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITIONS 4 SUBPARTITION BY HASH (id) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10))",
		// SUBPARTITIONS n belongs to the SUBPARTITION BY clause, so the count
		// must follow it when SUBPARTITION BY comes first.
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITIONS 2 PARTITIONS 4 (PARTITION p0 VALUES LESS THAN (10))",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			ps := st[0].(*ast.CreateTableStmt).Partition
			if ps == nil || ps.Count == nil || ps.SubCount == nil {
				t.Fatalf("partition counts lost: %+v", ps)
			}
		})
	}
}

// TestCreateTableOptions425 covers table options accepted by OceanBase 4.2.5.
func TestCreateTableOptions425(t *testing.T) {
	cases := []string{
		"CREATE TABLE t (id INT) ENGINE = InnoDB",
		"CREATE TABLE t (id INT) REPLICA_NUM = 3",
		"CREATE TABLE t (id INT) COMPRESSION = 'zstd_1.3.8'",
		"CREATE TABLE t (id INT) ROW_FORMAT = DYNAMIC",
		"CREATE TABLE t (id INT) STORAGE_FORMAT_VERSION = 4",
		"CREATE TABLE t (id INT) USE_BLOOM_FILTER = TRUE",
		"CREATE TABLE t (id INT) PROGRESSIVE_MERGE_NUM = 2",
		"CREATE TABLE t (id INT) BLOCK_SIZE = 16384",
		"CREATE TABLE t (id INT) TABLET_SIZE = 134217728",
		"CREATE TABLE t (id INT) PCTFREE = 10",
		"CREATE TABLE t (id INT) TABLE_MODE = 'NORMAL'",
		"CREATE TABLE t (id INT) DUPLICATE_SCOPE = 'CLUSTER'",
		"CREATE TABLE t (id INT) AUTO_INCREMENT_MODE = 'ORDER'",
		"CREATE TABLE t (id INT) ENABLE_EXTENDED_ROWID = TRUE",
		"CREATE TABLE t (id INT) MAX_ROWS = 1000",
		"CREATE TABLE t (id INT) MIN_ROWS = 1",
		"CREATE TABLE t (id INT) DATA DIRECTORY = '/tmp/data'",
		"CREATE TABLE t (id INT) INDEX DIRECTORY = '/tmp/idx'",
		"CREATE TABLE t (id INT) ENCRYPTION = 'y'",
		"CREATE TABLE t (id INT) LOB_INROW_THRESHOLD = 4096",
		"CREATE TABLE t (id INT) DEFAULT_LOB_INROW_THRESHOLD = 4096",
		"CREATE TABLE t (id INT) KV_ATTRIBUTES = 'k=v'",
		"CREATE TABLE t (id INT) TTL = 1 + INTERVAL 1 DAY",
		"CREATE TABLE t (id INT) READ ONLY",
		"CREATE TABLE t (id INT) READ WRITE",
		"CREATE TABLE t (id INT) PARALLEL 4",
		"CREATE TABLE t (id INT) TABLEGROUP = tg1",
		"CREATE TABLE t (id INT) TABLESPACE ts1",
		"CREATE TABLE t (id INT) ENGINE = InnoDB REPLICA_NUM = 3 COMPRESSION = 'zstd_1.3.8' BLOCK_SIZE = 16384 USE_BLOOM_FILTER = TRUE",
		"CREATE TABLE t (id INT) TABLE_MODE = 'NORMAL', DUPLICATE_SCOPE = 'CLUSTER'",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st, err := parseSQL(sql)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := st[0].(*ast.CreateTableStmt); !ok {
				t.Fatalf("got %T", st[0])
			}
		})
	}
}

// TestCreateTablePartition425 covers partition strategies accepted by OceanBase 4.2.5.
func TestCreateTablePartition425(t *testing.T) {
	cases := []string{
		// range
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE)",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITIONS 4",
		// range columns (multi-column)
		"CREATE TABLE t (a INT, b INT) PARTITION BY RANGE COLUMNS (a, b) (PARTITION p0 VALUES LESS THAN (1, 2), PARTITION p1 VALUES LESS THAN (MAXVALUE, MAXVALUE))",
		// list
		"CREATE TABLE t (id INT) PARTITION BY LIST (id) (PARTITION p0 VALUES IN (1, 2), PARTITION p1 VALUES IN (DEFAULT))",
		"CREATE TABLE t (a INT, b INT) PARTITION BY LIST COLUMNS (a, b) (PARTITION p0 VALUES IN ((1, 2), (3, 4)))",
		// hash / key
		"CREATE TABLE t (id INT) PARTITION BY HASH (id) PARTITIONS 16",
		"CREATE TABLE t (id INT) PARTITION BY KEY (id) PARTITIONS 8",
		"CREATE TABLE t (a INT, PRIMARY KEY (a)) PARTITION BY KEY () PARTITIONS 4",
		// subpartition: individual
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE)",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY KEY (id) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10))",
		// subpartition: template
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITION TEMPLATE (SUBPARTITION sp0, SUBPARTITION sp1) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE)",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY KEY (id) SUBPARTITION TEMPLATE (SUBPARTITION sp0, SUBPARTITION sp1) (PARTITION p0 VALUES LESS THAN (10))",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITIONS 2 SUBPARTITION TEMPLATE (SUBPARTITION sp0, SUBPARTITION sp1) (PARTITION p0 VALUES LESS THAN (10))",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY RANGE (id) SUBPARTITION TEMPLATE (SUBPARTITION sp0 VALUES LESS THAN (10), SUBPARTITION sp1 VALUES LESS THAN MAXVALUE) (PARTITION p0 VALUES LESS THAN (100))",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY LIST (id) SUBPARTITION TEMPLATE (SUBPARTITION sp0 VALUES IN (1), SUBPARTITION sp1 VALUES IN (2)) (PARTITION p0 VALUES LESS THAN (10))",
		"CREATE TABLE t (a INT, b INT) PARTITION BY RANGE COLUMNS (a) SUBPARTITION BY RANGE COLUMNS (b) SUBPARTITION TEMPLATE (SUBPARTITION sp0 VALUES LESS THAN (10), SUBPARTITION sp1 VALUES LESS THAN MAXVALUE) (PARTITION p0 VALUES LESS THAN (100))",
		"CREATE TABLE t (a INT, b INT) PARTITION BY RANGE COLUMNS (a) SUBPARTITION BY LIST COLUMNS (b) SUBPARTITION TEMPLATE (SUBPARTITION sp0 VALUES IN (1), SUBPARTITION sp1 VALUES IN (2)) (PARTITION p0 VALUES LESS THAN (100))",
		// named subpartitions without template
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION sp0, SUBPARTITION sp1))",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION sp0 VALUES LESS THAN (5), SUBPARTITION sp1 VALUES LESS THAN MAXVALUE))",
		// named hash/key partitions (no VALUES clause)
		"CREATE TABLE t (id INT) PARTITION BY HASH (id) (PARTITION p0, PARTITION p1)",
		"CREATE TABLE t (id INT) PARTITION BY KEY (id) (PARTITION p0, PARTITION p1)",
		// per-partition and per-subpartition storage options
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) DATA DIRECTORY = '/tmp/d0', PARTITION p1 VALUES LESS THAN MAXVALUE INDEX DIRECTORY = '/tmp/i1')",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION sp0 DATA DIRECTORY = '/tmp/d0', SUBPARTITION sp1 COMMENT = 'c1'))",
		// auto partition
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITION SIZE 100 PARTITIONS AUTO",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITIONS AUTO",
		// random partition
		"CREATE TABLE t (id INT) PARTITION BY RANDOM",
		"CREATE TABLE t (id INT) PARTITION BY RANDOM SIZE ('16M')",
		// auto split tablet size on range partition
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITIONS 4 SIZE ('1G')",
		"CREATE TABLE t (id INT) PARTITION BY RANGE COLUMNS (id) PARTITIONS 4 SIZE ('1G')",
		// storage cache policy per partition / subpartition
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) STORAGE_CACHE_POLICY = 'hot', PARTITION p1 VALUES LESS THAN MAXVALUE)",
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION sp0 STORAGE_CACHE_POLICY = 'hot'))",
		// partition-level ENGINE option
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) ENGINE = InnoDB, PARTITION p1 VALUES LESS THAN MAXVALUE ENGINE = InnoDB)",
		// per-partition common options
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10) MAX_ROWS = 100 COMMENT = 'p0' TABLESPACE ts1)",
		// SUBPARTITION BY after the partition count
		"CREATE TABLE t (id INT) PARTITION BY RANGE (id) PARTITIONS 4 SUBPARTITION BY HASH (id) SUBPARTITIONS 2",
		// table option list with commas combined with partitioning
		"CREATE TABLE t (id INT) TABLE_MODE = 'NORMAL', DUPLICATE_SCOPE = 'CLUSTER' PARTITION BY HASH (id) PARTITIONS 4",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st, err := parseSQL(sql)
			if err != nil {
				t.Fatal(err)
			}
			ct, ok := st[0].(*ast.CreateTableStmt)
			if !ok {
				t.Fatalf("got %T", st[0])
			}
			if ct.Partition == nil {
				t.Fatal("partition lost")
			}
			// The formatter must round-trip every strategy, otherwise the AST
			// loses information the grammar accepted.
			out := formatter.Format(ct)
			again, err := parseSQL(out)
			if err != nil {
				t.Fatalf("reparse %q: %v", out, err)
			}
			if got := formatter.Format(again[0]); got != out {
				t.Fatalf("format round trip: %q -> %q", out, got)
			}
		})
	}
}

// TestCreateTablePartitionAST425 asserts the parsed structure of template subpartitions.
func TestCreateTablePartitionAST425(t *testing.T) {
	st := parseAll(t, "CREATE TABLE t (id INT) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) SUBPARTITION TEMPLATE (SUBPARTITION sp0, SUBPARTITION sp1) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE)")
	ps := st[0].(*ast.CreateTableStmt).Partition
	if ps.SubKind != ast.PartitionHash || !ps.SubTemplate || len(ps.SubPartitions) != 2 {
		t.Fatalf("subpartition template: %+v", ps)
	}
	if len(ps.Partitions) != 2 || !ps.Partitions[1].MaxValue {
		t.Fatalf("partitions: %+v", ps.Partitions)
	}

	st = parseAll(t, "CREATE TABLE t (id INT) PARTITION BY LIST (id) (PARTITION p0 VALUES IN (1, 2), PARTITION p1 VALUES IN (DEFAULT))")
	ps = st[0].(*ast.CreateTableStmt).Partition
	if len(ps.Partitions) != 2 || !ps.Partitions[1].Default {
		t.Fatalf("list default: %+v", ps.Partitions)
	}
}

// TestCreateTableOptionRoundTrip425 ensures the 4.2.5 table options survive
// formatting and JSON round-trips, not just parsing.
func TestCreateTableOptionRoundTrip425(t *testing.T) {
	cases := []string{
		"CREATE TABLE t (id INT) DATA DIRECTORY = '/tmp/data'",
		"CREATE TABLE t (id INT) INDEX DIRECTORY = '/tmp/idx'",
		"CREATE TABLE t (id INT) TTL = 1 + INTERVAL 1 DAY",
		"CREATE TABLE t (id INT) READ ONLY",
		"CREATE TABLE t (id INT) READ WRITE",
		"CREATE TABLE t (id INT) PARALLEL 4",
		"CREATE TABLE t (id INT) TABLE_MODE = 'NORMAL', DUPLICATE_SCOPE = 'CLUSTER'",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			st := parseAll(t, sql)
			ct, ok := st[0].(*ast.CreateTableStmt)
			if !ok {
				t.Fatalf("got %T", st[0])
			}
			if len(ct.Options) == 0 {
				t.Fatal("options lost")
			}

			out := formatter.Format(ct)
			again := parseAll(t, out)
			ct2, ok := again[0].(*ast.CreateTableStmt)
			if !ok {
				t.Fatalf("reparse got %T", again[0])
			}
			if got := formatter.Format(ct2); got != out {
				t.Fatalf("format round trip: %q -> %q", out, got)
			}

			data, err := jsonpkg.Marshal(ct)
			if err != nil {
				t.Fatal(err)
			}
			node, err := jsonpkg.Unmarshal(data)
			if err != nil {
				t.Fatal(err)
			}
			ct3, ok := node.(*ast.CreateTableStmt)
			if !ok {
				t.Fatalf("json got %T", node)
			}
			if got := formatter.Format(ct3); got != out {
				t.Fatalf("json round trip: %q -> %q", out, got)
			}
		})
	}

	// "data" remains usable as an ordinary identifier; quoted identifiers are
	// never treated as keywords.
	for _, sql := range []string{
		"CREATE TABLE data (id INT)",
		"SELECT data FROM data",
		"SELECT `index`, `data`, `order` FROM t",
	} {
		if _, err := parseSQL(strings.TrimSpace(sql)); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
}
