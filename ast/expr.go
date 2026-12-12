package ast

// LiteralKind describes the literal category.
type LiteralKind string

const (
	LitString  LiteralKind = "string"
	LitInt     LiteralKind = "int"
	LitDecimal LiteralKind = "decimal"
	LitFloat   LiteralKind = "float"
	LitHex     LiteralKind = "hex"
	LitBit     LiteralKind = "bit"
	LitNull    LiteralKind = "null"
	LitBool    LiteralKind = "bool"
)

// Literal is a constant literal.
type Literal struct {
	Base
	LitType LiteralKind
	Value   string // unescaped value (for hex/bit keeps textual digits)
	Text    string // exact source text including quote/introducer
	Charset string // charset introducer, if any (e.g. "utf8mb4")
	Prefix  string // national-string prefix, if any (e.g. "N")
}

// Identifier is a (possibly qualified) name such as a, a.b, a.b.c.
type Identifier struct {
	Base
	Parts []string
}

// StarLiteral is `*` or `tbl.*`.
type StarLiteral struct {
	Base
	Qualifier string // empty, or a table alias prefix like "t"
}

// ParamMarker is a prepared-statement placeholder `?`.
type ParamMarker struct {
	Base
	Index int // 1-based position, assigned during parse
}

// Variable is `@x`, `@@x`, `@@session.x`, `@@global.x`.
type Variable struct {
	Base
	Name     string
	IsSystem bool
	Scope    string // "global", "session", or ""
}

// UnaryExpr applies a unary operator.
type UnaryExpr struct {
	Base
	Op      string
	Operand Expression
}

// BinaryExpr applies a binary operator.
type BinaryExpr struct {
	Base
	Op    string
	Left  Expression
	Right Expression
}

// FuncCall is a function invocation (ordinary, aggregate, or windowed).
type FuncCall struct {
	Base
	Name         string
	Distinct     bool
	Args         []Expression
	Star         bool        // count(*) style
	Over         *WindowSpec // window function if non-nil
	DistinctFlag bool
	// Json carries the trailing clauses of JSON_VALUE / JSON_QUERY (nil for
	// every other function).
	Json *JsonFuncOpts
}

// JsonFuncOpts is the tail of JSON_VALUE / JSON_QUERY:
//
//	[RETURNING type [CHARSET cs]] [<behavior> ON EMPTY] [<behavior> ON ERROR]
type JsonFuncOpts struct {
	Returning         string       // empty when RETURNING is absent
	ReturningArgs     []Expression // type arguments, e.g. CHAR(512)
	ReturningUnsigned bool
	Charset           string // CHARSET / CHARACTER SET name
	OnEmpty           *JsonBehavior
	OnError           *JsonBehavior
}

// JsonBehavior is one ON EMPTY / ON ERROR clause of JSON_VALUE / JSON_QUERY.
type JsonBehavior struct {
	Type  string     // "NULL", "ERROR", or "DEFAULT"
	Value Expression // DEFAULT <expr>
}

// CastExpr is CAST(x AS T) or CONVERT(x, T).
type CastExpr struct {
	Base
	Expr      Expression
	TypeName  string
	TypeArgs  []Expression
	IsConvert bool
	// Charset is the optional `CAST(x AS type CHARSET cs)` tail.
	Charset string
	// ConvertUsing marks `CONVERT(x USING cs)`.
	ConvertUsing bool
}

// CaseClause is one WHEN ... THEN ... branch.
type CaseClause struct {
	When Expression
	Then Expression
}

// CaseExpr is a CASE expression.
type CaseExpr struct {
	Base
	Operand Expression
	Whens   []CaseClause
	Else    Expression
}

// BetweenExpr is expr [NOT] BETWEEN low AND high.
type BetweenExpr struct {
	Base
	Expr Expression
	Low  Expression
	High Expression
	Not  bool
}

// InExpr is expr [NOT] IN (list | subquery).
type InExpr struct {
	Base
	Expr     Expression
	List     []Expression
	Subquery *SelectStmt
	Not      bool
}

// LikeExpr is expr [NOT] LIKE pattern [ESCAPE e].
type LikeExpr struct {
	Base
	Expr    Expression
	Pattern Expression
	Escape  Expression
	Not     bool
}

// IsExpr is expr IS [NOT] (NULL | TRUE | FALSE).
type IsExpr struct {
	Base
	Expr  Expression
	Not   bool
	Truth string // "null", "true", "false"
}

// IntervalExpr is INTERVAL n UNIT.
type IntervalExpr struct {
	Base
	Value Expression
	Unit  string
}

// MemberOfExpr is expr MEMBER OF (json_array).
type MemberOfExpr struct {
	Base
	Expr Expression
	List []Expression
}

// QuantifiedExpr is `expr op ANY|SOME|ALL (SELECT ...)`.
type QuantifiedExpr struct {
	Base
	Expr       Expression
	Op         string // "=", ">", ...
	Quantifier string // "ANY", "SOME", "ALL"
	Query      *SelectStmt
}

// MatchAgainstExpr is MATCH (cols) AGAINST (expr [modifier]).
type MatchAgainstExpr struct {
	Base
	Columns  []*Identifier
	Against  Expression
	Modifier string // "", "IN BOOLEAN MODE", "WITH QUERY EXPANSION"
}

// GroupingSetExpr is GROUPING SETS ((...),(...)) | CUBE(...) | ROLLUP(...).
type GroupingSetExpr struct {
	Base
	Kind  string // "GROUPING SETS", "CUBE", "ROLLUP"
	Sets  [][]Expression
	Exprs []Expression
}

// ExistsExpr is [NOT] EXISTS (subquery).
type ExistsExpr struct {
	Base
	Query *SelectStmt
	Not   bool
}

// SubqueryExpr is a scalar subquery used as an expression.
type SubqueryExpr struct {
	Base
	Query *SelectStmt
}

// ParenExpr wraps a parenthesized expression (kept to preserve grouping).
type ParenExpr struct {
	Base
	Expr Expression
}

// TupleExpr is a row value such as (1, 'a'), used by partition bounds.
type TupleExpr struct {
	Base
	Items []Expression
}
