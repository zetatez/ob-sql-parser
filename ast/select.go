package ast

// OrderItem is an ORDER BY item.
type OrderItem struct {
	Expr       Expression
	Desc       bool
	HasNulls   bool
	NullsFirst bool
}

// WindowSpec describes an OVER (...) clause.
type WindowSpec struct {
	Name        string
	PartitionBy []Expression
	OrderBy     []OrderItem
	Frame       string // "", "ROWS", "RANGE"
	FrameStart  string
	FrameEnd    string
	Exclude     string // EXCLUDE CURRENT ROW|GROUP|TIES|NO OTHERS
}

// TableRefKind discriminates table references.
type TableRefKind string

const (
	RefTable     TableRefKind = "table"
	RefSubquery  TableRefKind = "subquery"
	RefJoin      TableRefKind = "join"
	RefJsonTable TableRefKind = "json_table"
)

// JsonTableSpec is JSON_TABLE(expr, path COLUMNS (...)).
type JsonTableSpec struct {
	Base
	Expr    Expression
	Path    string
	Columns []JsonTableCol
}

// JsonTableCol is one column definition inside JSON_TABLE(... COLUMNS (...)).
type JsonTableCol struct {
	Name    string
	Type    string
	Path    string
	OnEmpty string
	OnError string
}

// TableRef is a FROM/UPDATE/DELETE source: a table, a derived subquery, or a join.
type TableRef struct {
	Base
	RefKind  TableRefKind
	Name     *Identifier // for RefTable
	Alias    string
	HasAlias bool
	Only     bool // FROM ONLY t (OceanBase shared-nothing read)

	// RefTable: MySQL index hints (USE/FORCE/IGNORE INDEX ...) and an optional
	// partition selection PARTITION (p0, p1).
	IndexHints []IndexHint
	Partitions []string
	SubParts   []string // SUBPARTITION (sp0, sp1)

	// RefSubquery
	Subquery *SelectStmt
	Lateral  bool // LATERAL (subquery)

	// RefJsonTable: JSON_TABLE(expr, path COLUMNS (...)) 表函数。
	JsonTable *JsonTableSpec

	// AsOfSnapshot 是 OB 闪回查询后缀 AS OF SNAPSHOT <expr>；HasAsOfSnapshot
	// 区分「没写该子句」与「写了但取值为 NULL 字面量」。
	AsOfSnapshot    Expression
	HasAsOfSnapshot bool

	// RefJoin
	JoinType string // "JOIN","INNER JOIN","LEFT [OUTER] JOIN","RIGHT","CROSS","STRAIGHT_JOIN","NATURAL ..."
	Left     *TableRef
	Right    *TableRef
	On       Expression
	Using    []*Identifier
}

// IndexHintType is the kind of an index hint.
type IndexHintType string

const (
	IndexHintUse    IndexHintType = "USE"
	IndexHintForce  IndexHintType = "FORCE"
	IndexHintIgnore IndexHintType = "IGNORE"
)

// IndexHint is a MySQL index hint: USE|FORCE|IGNORE INDEX [FOR ...] (...).
type IndexHint struct {
	Type    IndexHintType
	For     string   // "", "JOIN", "ORDER BY", "GROUP BY"
	Indexes []string // index names, or "PRIMARY"
}

// ColumnItem is a SELECT projection item.
type ColumnItem struct {
	Expr     Expression
	Alias    string
	HasAlias bool
}

// LimitClause is LIMIT [offset,] count or LIMIT count OFFSET offset.
type LimitClause struct {
	Count     Expression
	Offset    Expression
	HasOffset bool
}

// SelectBody is a single SELECT (before any set operator).
type SelectBody struct {
	Base
	Distinct    bool
	Items       []ColumnItem
	From        []*TableRef
	Where       Expression
	GroupBy     []Expression
	Rollup      bool // GROUP BY ... WITH ROLLUP
	Having      Expression
	Qualify     Expression // QUALIFY expr (window filter)
	OrderBy     []OrderItem
	Limit       *LimitClause
	ForUpdate   bool
	LockWait    string // "","NOWAIT","SKIP LOCKED"
	InShareMode bool   // LOCK IN SHARE MODE
	NamedWindow []*NamedWindow

	// SELECT ... INTO @a, @b (the mid-position spelling, before FROM).
	IntoVars []*Variable

	// PROCEDURE ANALYSE(...) (legacy MySQL, kept for completeness).
	HasProcAnalyse bool
	ProcAnalyse    []Expression
}

// NamedWindow is WINDOW name AS (spec) clause.
type NamedWindow struct {
	Name string
	Spec *WindowSpec
}

// SetOp is a UNION/EXCEPT/INTERSECT joining two SelectBodies.
type SetOp struct {
	Op    string // "UNION","EXCEPT","INTERSECT"
	All   bool
	Right *SelectBody
}

// SelectStmt is a complete SELECT, possibly composed of several bodies via set
// operators, with optional trailing ORDER BY / LIMIT / INTO.
type SelectStmt struct {
	Base
	Bodies  []*SelectBody
	SetOps  []*SetOp
	OrderBy []OrderItem
	Limit   *LimitClause

	// With holds the leading WITH [RECURSIVE] clause of common table
	// expressions, nil when the statement has none.
	With *WithClause

	// INTO OUTFILE/DUMPFILE.
	IntoKind   string // "","OUTFILE","DUMPFILE","@vars"
	IntoFile   string
	IntoVars   []*Variable // SELECT ... INTO @a, @b
	IntoFields string      // FIELDS TERMINATED BY
	IntoLines  string
}

// WithClause is the leading WITH [RECURSIVE] list of common table expressions.
type WithClause struct {
	Base
	Recursive bool
	CTEs      []*CTE
}

// CTE is one `name [(cols)] AS (select)` entry of a WITH clause.
type CTE struct {
	Base
	Name    *Identifier
	Columns []*Identifier
	Select  *SelectStmt
}
