// Semantic helpers for the goyacc grammar: AST builders (asX), type
// conversions, and node constructors invoked by sql.y actions.

package gparser

import (
	"strings"

	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/token"
)

// dtype is the parsed form of a SQL data type (name + optional type arguments).
type dtype struct {
	name     string
	args     []ast.Expression
	unsigned bool
}

// colAttrs accumulates the attributes of a CREATE TABLE column definition.
type colAttrs struct {
	nullable      ast.Nullable
	def           ast.Expression
	onUpdate      ast.Expression
	comment       string
	autoIncrement bool
	charset       string
	collate       string
	unsigned      bool
	zerofill      bool
	invisible     bool
	generated     ast.Expression
	genStored     bool
	hasGenerated  bool
	primaryKey    bool
	uniqueKey     bool
	ref           fkRef
	hasRef        bool
	check         ast.Expression
	srid          string
	columnFormat  string
	storage       string
	binaryAttr    bool
	visible       bool
	checkEnforced string
	checkName     string
	engineAttr    string
	secondaryAttr string
}

// asIndexCol 组装一个索引列（可带前缀长度与排序方向）。
func asIndexCol(name interface{}, desc interface{}, length interface{}) ast.IndexCol {
	c := ast.IndexCol{Name: asIdent(name), Desc: asBool(desc), HasOrder: asBool(desc)}
	if e := asExpr(length); e != nil {
		c.Length = e
	}
	return c
}

// asIndexColExpr builds a functional index column, written as ((expr)).
func asIndexColExpr(expr interface{}, desc interface{}) ast.IndexCol {
	return ast.IndexCol{Expr: asExpr(expr), Desc: asBool(desc), HasOrder: asBool(desc)}
}

// nullsOpt is the parsed NULLS FIRST/LAST ordering option.
type nullsOpt struct {
	has   bool
	first bool
}

// setOp is a parsed set operator.
type setOp struct {
	op  string
	all bool
}

// inList distinguishes an IN list from an IN subquery.
type inList struct {
	list []ast.Expression
	sub  *ast.SelectStmt
}

// callArgs is the parsed argument list of a function call.
type callArgs struct {
	distinct bool
	star     bool
	args     []ast.Expression
}

// jsonFuncOpts accumulates the trailing clauses of JSON_VALUE/JSON_QUERY.
type jsonFuncOpts struct {
	hasReturning bool
	returning    dtype
	charset      string
	onEmpty      *ast.JsonBehavior
	onError      *ast.JsonBehavior
}

// jsonBehaviors carries the ON EMPTY / ON ERROR clauses that follow RETURNING.
type jsonBehaviors struct {
	onEmpty *ast.JsonBehavior
	onError *ast.JsonBehavior
}

// asJsonBehavior converts a parsed ON EMPTY / ON ERROR clause to its AST form.
func asJsonBehavior(v interface{}) *ast.JsonBehavior {
	b, _ := v.(*ast.JsonBehavior)
	return b
}

// asJsonFuncOpts converts a parsed clause set into its AST form, returning nil
// when the call carries no JSON trailing clause.
func asJsonFuncOpts(v interface{}) *ast.JsonFuncOpts {
	o, ok := v.(jsonFuncOpts)
	if !ok {
		return nil
	}
	out := &ast.JsonFuncOpts{Charset: o.charset, OnEmpty: o.onEmpty, OnError: o.onError}
	if o.hasReturning {
		out.Returning = o.returning.name
		out.ReturningArgs = o.returning.args
		out.ReturningUnsigned = o.returning.unsigned
	}
	return out
}

// insertSource is the source of an INSERT/REPLACE.
type insertSource struct {
	rows [][]ast.Expression
	set  []ast.Assignment
	sel  *ast.SelectStmt
}

// joinCond is an ON/USING condition on a join.
type joinCond struct {
	on    ast.Expression
	using []*ast.Identifier
}

// createDefs accumulates CREATE TABLE column definitions and table constraints.
type createDefs struct {
	cols []*ast.ColumnDef
	cons []*ast.ConstraintDef
}

// tableBody is the parsed tail of a CREATE TABLE (either a column list with
// options, or a LIKE source).
type tableBody struct {
	defs     createDefs
	opts     []ast.TableOption
	part     *ast.PartitionSpec
	sel      *ast.SelectStmt
	isLike   bool
	like     *ast.Identifier
	colGroup string
}

func asNodes(v interface{}) []ast.Node {
	if s, ok := v.([]ast.Node); ok {
		return s
	}
	if v == nil {
		return nil
	}
	return []ast.Node{asNode(v)}
}
func asNode(v interface{}) ast.Node {
	if n, ok := v.(ast.Node); ok {
		return n
	}
	return nil
}
func asProcParams(v interface{}) []ast.ProcParam {
	if s, ok := v.([]ast.ProcParam); ok {
		return s
	}
	return nil
}
func asPLCaseWhens(v interface{}) []ast.PLCaseWhen {
	if s, ok := v.([]ast.PLCaseWhen); ok {
		return s
	}
	return nil
}
func asPLBranches(v interface{}) []ast.PLIfBranch {
	if s, ok := v.([]ast.PLIfBranch); ok {
		return s
	}
	return nil
}
func asPLBlock(v interface{}) *ast.PLBlock {
	if b, ok := v.(*ast.PLBlock); ok {
		return b
	}
	return nil
}
func asHandlerConditions(v interface{}) []ast.HandlerCondition {
	if s, ok := v.([]ast.HandlerCondition); ok {
		return s
	}
	return nil
}

// reduceSpan computes the committed-token index at which the just-reduced rule
// began, and stamps the produced node (if any) with its source span. It is
// called from the generated parser's reduce epilogue (see genpos.go) which
// maintains a parallel start-index stack for every LALR stack frame.
func reduceSpan(yylex yyLexer, n interface{}, yyPos []int, yypt, yyR, yyTok int) int {
	start := yyTok
	if yyR > 0 && yypt-yyR+1 >= 0 && yypt-yyR+1 < len(yyPos) {
		start = yyPos[yypt-yyR+1]
	}
	if s, ok := n.(ast.Node); ok {

		if !s.Span().Start.IsValid() {
			if sp, ok2 := s.(spannable); ok2 {
				if l, ok3 := yylex.(*obLexer); ok3 {
					if start >= 0 && start < len(l.toks) && yyTok >= 0 && yyTok < len(l.toks) {
						sp.SetSpan(l.toks[start].Pos, l.toks[yyTok].EndPos)
					}
				}
			}
		}
	}
	return start
}

// lockOpt is a parsed FOR UPDATE [NOWAIT|SKIP LOCKED] / LOCK IN SHARE MODE clause.
type lockOpt struct {
	update bool
	wait   string
	share  bool
}

func asLockOpt(v interface{}) lockOpt {
	if o, ok := v.(lockOpt); ok {
		return o
	}
	return lockOpt{}
}

// partInfo is a parsed TABLE_ID = n, OBJECT_ID = m pair.
type partInfo struct {
	table ast.Expression
	obj   ast.Expression
}

// identAuth is a parsed IDENTIFIED BY/WITH clause for CREATE USER.
type identAuth struct {
	pwd    string
	plugin string
}

// colPos is a parsed FIRST | AFTER col column position.
type colPos struct {
	position string
	ref      string
}

// nameOrAll is a partition name list or ALL.
type nameOrAll struct {
	names []string
	all   bool
}

func asColumnDefs(v interface{}) []*ast.ColumnDef {
	if s, ok := v.([]*ast.ColumnDef); ok {
		return s
	}
	return nil
}

// dblinkTail is the optional HOST/PORT/CLUSTER tail of CREATE DATABASE LINK.
type dblinkTail struct {
	host    string
	port    ast.Expression
	cluster string
}

func idNamesList(ids []*ast.Identifier) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, strings.Join(id.Parts, "."))
	}
	return out
}

// recUntil is a parsed RECOVER ... UNTIL/CANCEL clause.
type recUntil struct {
	until  string
	value  ast.Expression
	cancel bool
}

func asOptPtr(v interface{}) *ast.Option {
	if o, ok := v.(*ast.Option); ok {
		return o
	}
	return nil
}

// optionValue is a parsed NAME = value | NAME = (values) option value.
type optionValue struct {
	value  ast.Expression
	values []ast.Expression
}

func asOptions(v interface{}) []ast.Option {
	if s, ok := v.([]ast.Option); ok {
		return s
	}
	return nil
}

// intoFile is a parsed SELECT ... INTO OUTFILE/DUMPFILE clause.
type intoFile struct {
	kind   string
	file   string
	vars   []*ast.Variable
	fields string
	lines  string
}
type intoFields struct {
	fields     string
	lines      string
	enclosed   string
	escaped    string
	linesStart string
}

// asIntoFields converts a parsed field/line option set to its helper form.
func asIntoFields(v interface{}) intoFields {
	f, _ := v.(intoFields)
	return f
}

// procAnalyse is a parsed PROCEDURE ANALYSE(...) clause.
type procAnalyse struct {
	has  bool
	args []ast.Expression
}

// autoPart is a parsed PARTITIONS AUTO / PARTITION SIZE n clause.
type autoPart struct {
	auto bool
	size ast.Expression
}

// subSpec is a parsed SUBPARTITION BY clause.
type subSpec struct {
	kind     ast.PartitionByKind
	expr     ast.Expression
	cols     []*ast.Identifier
	count    ast.Expression
	template bool               // SUBPARTITION TEMPLATE
	subs     []ast.PartitionDef // 模板中定义的子分区
}

func asSubSpec(v interface{}) subSpec {
	if s, ok := v.(subSpec); ok {
		return s
	}
	return subSpec{}
}

// partitionOpts collects the order-independent options of a PARTITION BY
// clause: PARTITION SIZE ... PARTITIONS AUTO, PARTITIONS n, SIZE (...),
// and the SUBPARTITION BY clause. OB accepts PARTITIONS and SUBPARTITION BY
// in either order.
type partitionOpts struct {
	auto  autoPart
	count ast.Expression
	split ast.Expression
	sub   subSpec
}

func asPartitionOpts(v interface{}) partitionOpts {
	if p, ok := v.(partitionOpts); ok {
		return p
	}
	return partitionOpts{}
}

func mergePartitionOpts(a, b partitionOpts) partitionOpts {
	if b.auto.auto || b.auto.size != nil {
		a.auto = b.auto
	}
	if b.count != nil {
		a.count = b.count
	}
	if b.split != nil {
		a.split = b.split
	}
	if b.sub.kind != "" {
		a.sub = b.sub
	}
	return a
}

// newPartitionSpec assembles a PartitionSpec from the partition key parts and
// the order-independent partition_opts.
func newPartitionSpec(kind ast.PartitionByKind, expr ast.Expression, cols []*ast.Identifier, o partitionOpts, defs []ast.PartitionDef) *ast.PartitionSpec {
	return &ast.PartitionSpec{
		Kind:          kind,
		Expr:          expr,
		Columns:       cols,
		Count:         o.count,
		Auto:          o.auto.auto,
		Size:          o.auto.size,
		SplitSize:     o.split,
		Partitions:    defs,
		SubKind:       o.sub.kind,
		SubExpr:       o.sub.expr,
		SubColumns:    o.sub.cols,
		SubCount:      o.sub.count,
		SubTemplate:   o.sub.template,
		SubPartitions: o.sub.subs,
	}
}

// partitionValues is a parsed PARTITION VALUES clause.
type partitionValues struct {
	kind     string
	values   []ast.Expression
	maxValue bool // VALUES LESS THAN MAXVALUE（无括号）
	def      bool // VALUES IN (DEFAULT)
}

// explainOpts is the parsed option block between EXPLAIN and the statement.
type explainOpts struct {
	typ     string // "", "BASIC", "OUTLINE", "EXTENDED", "EXTENDED_NOADDR", "PLANREGRESS", "PARTITIONS", "ANALYZE"
	display string // "", "PRETTY", "PRETTY_COLOR"
	format  string // FORMAT=... (lowercased)
	into    *ast.Identifier
	stmtID  string
}

func asExplainOpts(v interface{}) explainOpts {
	if o, ok := v.(explainOpts); ok {
		return o
	}
	return explainOpts{}
}

// fkRef 是 FOREIGN KEY ... REFERENCES 的完整指。
type fkRef struct {
	table    *ast.Identifier
	cols     []*ast.Identifier
	onDelete string
	onUpdate string
}

// refActions 是 ON DELETE / ON UPDATE 引用动作。
type refActions struct {
	onDelete string
	onUpdate string
}

// alterUserSuffix 是 ALTER USER ... 的尾部（IDENTIFIED / ACCOUNT）。
type alterUserSuffix struct {
	pwd     string
	plugin  string
	account string
}

// dbOpts accumulates CREATE DATABASE options.
type dbOpts struct {
	charset string
	collate string
}

// frameSpec is a parsed window frame (ROWS/RANGE ...).
type frameSpec struct {
	frame string
	start string
	end   string
	// exclude 是窗口帧的 EXCLUDE CURRENT ROW|GROUP|TIES|NO OTHERS 子句。
	exclude string
}

// jsonTableOn 累积 JSON_TABLE 列的 ON EMPTY / ON ERROR 子句文本。
type jsonTableOn struct {
	empty string
	err   string
}

// jsonBehaviorText 把 ON EMPTY / ON ERROR 的取值渲染成 SQL 文本。
func jsonBehaviorText(b *ast.JsonBehavior) string {
	if b == nil {
		return ""
	}
	switch b.Type {
	case "NULL":
		return "NULL"
	case "ERROR":
		return "ERROR"
	default:
		if b.Value != nil {
			return "DEFAULT " + exprText(b.Value)
		}
		return b.Type
	}
}

// asJsonTableCols 转换 JSON_TABLE 的列列表。
func asJsonTableCols(v interface{}) []ast.JsonTableCol {
	c, _ := v.([]ast.JsonTableCol)
	return c
}

// groupOpt is a parsed GROUP BY clause result.
type groupOpt struct {
	exprs  []ast.Expression
	rollup bool
}

// mlogOpts accumulates materialized-view-log options.
type mlogOpts struct {
	withPrimary  bool
	includingNew bool
}

func asMLogOpts(v interface{}) mlogOpts {
	if o, ok := v.(mlogOpts); ok {
		return o
	}
	return mlogOpts{}
}

// mviewOpts accumulates materialized-view options.
type mviewOpts struct {
	refresh string
	mode    string
}

func asMViewOpts(v interface{}) mviewOpts {
	if o, ok := v.(mviewOpts); ok {
		return o
	}
	return mviewOpts{}
}

// seqOpts accumulates CREATE SEQUENCE options.
type seqOpts struct {
	start ast.Expression
	incr  ast.Expression
	min   ast.Expression
	max   ast.Expression
	cache ast.Expression
	cycle string
	order string
}

func asSeqOpts(v interface{}) seqOpts {
	if s, ok := v.(seqOpts); ok {
		return s
	}
	return seqOpts{}
}
func mergeSeqOpts(a, b interface{}) seqOpts {
	var out seqOpts
	if x, ok := a.(seqOpts); ok {
		out = x
	}
	if y, ok := b.(seqOpts); ok {
		if y.start != nil {
			out.start = y.start
		}
		if y.incr != nil {
			out.incr = y.incr
		}
		if y.min != nil {
			out.min = y.min
		}
		if y.max != nil {
			out.max = y.max
		}
		if y.cache != nil {
			out.cache = y.cache
		}
		if y.cycle != "" {
			out.cycle = y.cycle
		}
		if y.order != "" {
			out.order = y.order
		}
	}
	return out
}
func newIdent(name string) *ast.Identifier    { return &ast.Identifier{Parts: []string{name}} }
func idParts(parts ...string) *ast.Identifier { return &ast.Identifier{Parts: parts} }
func asExpr(v interface{}) ast.Expression {
	if e, ok := v.(ast.Expression); ok {
		return e
	}
	return nil
}
func asIdent(v interface{}) *ast.Identifier {
	if i, ok := v.(*ast.Identifier); ok {
		return i
	}
	return nil
}
func asIdentName(v interface{}) string {
	if i := asIdent(v); i != nil && len(i.Parts) > 0 {
		return i.Parts[len(i.Parts)-1]
	}
	return ""
}

// withTail 是索引后缀（选项 / WITH (...) / WITH COLUMN GROUP (...)）的任意顺序载体。
type withTail struct {
	options  []string
	opts     []string
	colgroup string
	storing  []*ast.Identifier
	parser   string
}

// identsJoin 把标识符列表拼成 "a, b"。
func identsJoin(ids []*ast.Identifier) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != nil {
			parts = append(parts, id.Parts[len(id.Parts)-1])
		}
	}
	return strings.Join(parts, ", ")
}

// litText 返回字面量的源文本（带引号），保证格式化后可再解析。
func litText(v interface{}) string {
	if l, ok := v.(*ast.Literal); ok {
		return l.Text
	}
	return ""
}
func asIdentList(v interface{}) []*ast.Identifier {
	if s, ok := v.([]*ast.Identifier); ok {
		return s
	}
	return nil
}
func asExprList(v interface{}) []ast.Expression {
	if s, ok := v.([]ast.Expression); ok {
		return s
	}
	return nil
}
func asItems(v interface{}) []ast.ColumnItem {
	if s, ok := v.([]ast.ColumnItem); ok {
		return s
	}
	return nil
}
func asItem(v interface{}) ast.ColumnItem {
	if it, ok := v.(ast.ColumnItem); ok {
		return it
	}
	return ast.ColumnItem{}
}
func asBool(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

// eqSep renders the separator of an `opt_equal` value as it appeared in the
// source: "=" for `ENGINE = InnoDB`, "" for the bare `ENGINE InnoDB` form.
func eqSep(v interface{}) string {
	if asBool(v) {
		return "="
	}
	return ""
}

func asStr(v interface{}) string {
	s, _ := v.(string)
	return s
}
func asStmt(v interface{}) ast.Statement {
	if s, ok := v.(ast.Statement); ok {
		return s
	}
	return nil
}
func asTableRef(v interface{}) *ast.TableRef {
	if r, ok := v.(*ast.TableRef); ok {
		return r
	}
	return nil
}
func asSelect(v interface{}) *ast.SelectStmt {
	if s, ok := v.(*ast.SelectStmt); ok {
		return s
	}
	return nil
}
func asBody(v interface{}) *ast.SelectBody {
	if s, ok := v.(*ast.SelectBody); ok {
		return s
	}
	return nil
}
func asDType(v interface{}) dtype {
	if d, ok := v.(dtype); ok {
		return d
	}
	return dtype{}
}
func asLitValue(v interface{}) string {
	if l, ok := v.(*ast.Literal); ok {
		return l.Value
	}
	return ""
}

// normalizeFuncStar rewrites f(*) parsed as a single bare-star argument into
// the dedicated Star form, so both spellings produce the same AST.
func normalizeFuncStar(fc *ast.FuncCall) {
	if fc.Star || len(fc.Args) != 1 {
		return
	}
	if s, ok := fc.Args[0].(*ast.StarLiteral); ok && s.Qualifier == "" {
		fc.Star = true
		fc.Args = nil
	}
}
func bin(op string, l, r ast.Expression) *ast.BinaryExpr {
	return &ast.BinaryExpr{Op: op, Left: l, Right: r}
}
func un(op string, x ast.Expression) *ast.UnaryExpr {
	return &ast.UnaryExpr{Op: op, Operand: x}
}
func mkIn(e ast.Expression, in interface{}, not bool) *ast.InExpr {
	il, _ := in.(inList)
	return &ast.InExpr{Expr: e, List: il.list, Subquery: il.sub, Not: not}
}
func mkJoin(left, right *ast.TableRef, joinType string, cond interface{}) *ast.TableRef {
	ref := &ast.TableRef{RefKind: ast.RefJoin, JoinType: joinType, Left: left, Right: right}
	if c, ok := cond.(joinCond); ok {
		ref.On = c.on
		ref.Using = c.using
	}
	return ref
}
func appendDef(d interface{}, v interface{}) createDefs {
	var out createDefs
	if prev, ok := d.(createDefs); ok {
		out = prev
	}
	switch x := v.(type) {
	case *ast.ColumnDef:
		out.cols = append(out.cols, x)
	case *ast.ConstraintDef:
		out.cons = append(out.cons, x)
	}
	return out
}
func buildColumnDef(name interface{}, dt interface{}, attrs interface{}) *ast.ColumnDef {
	d := asDType(dt)
	cd := &ast.ColumnDef{Name: asIdentName(name), Type: d.name, TypeParams: d.args, Unsigned: d.unsigned}
	if a, ok := attrs.(*colAttrs); ok && a != nil {
		cd.Nullable = a.nullable
		cd.Default = a.def
		cd.OnUpdate = a.onUpdate
		cd.Comment = a.comment
		cd.AutoIncrement = a.autoIncrement
		cd.Charset = a.charset
		cd.Collate = a.collate
		cd.Unsigned = cd.Unsigned || a.unsigned
		cd.Zerofill = a.zerofill
		cd.Invisible = a.invisible
		if a.hasGenerated {
			cd.Generated = a.generated
			cd.GeneratedStored = a.genStored
		}
		cd.PrimaryKey = a.primaryKey
		cd.UniqueKey = a.uniqueKey
		if a.hasRef {
			cd.RefTable = a.ref.table
			cd.RefColumns = a.ref.cols
			cd.OnDelete = a.ref.onDelete
			cd.FkOnUpdate = a.ref.onUpdate
		}
		cd.Check = a.check
		cd.Srid = a.srid
		cd.ColumnFormat = a.columnFormat
		cd.Storage = a.storage
		cd.BinaryAttr = a.binaryAttr
		cd.Visible = a.visible
		cd.CheckName = a.checkName
		cd.CheckEnforced = a.checkEnforced
		cd.EngineAttr = a.engineAttr
		cd.SecondaryAttr = a.secondaryAttr
	}
	return cd
}
func asOrderList(v interface{}) []ast.OrderItem {
	if s, ok := v.([]ast.OrderItem); ok {
		return s
	}
	return nil
}
func asLimit(v interface{}) *ast.LimitClause {
	if l, ok := v.(*ast.LimitClause); ok {
		return l
	}
	return nil
}
func asAssignList(v interface{}) []ast.Assignment {
	if s, ok := v.([]ast.Assignment); ok {
		return s
	}
	return nil
}
func asTableRefList(v interface{}) []*ast.TableRef {
	if s, ok := v.([]*ast.TableRef); ok {
		return s
	}
	return nil
}
func asCaseWhens(v interface{}) []ast.CaseClause {
	if s, ok := v.([]ast.CaseClause); ok {
		return s
	}
	return nil
}
func asTableOptions(v interface{}) []ast.TableOption {
	if s, ok := v.([]ast.TableOption); ok {
		return s
	}
	return nil
}
func asDefs(v interface{}) createDefs {
	if d, ok := v.(createDefs); ok {
		return d
	}
	return createDefs{}
}
func asTableName(v interface{}) *ast.Identifier {
	return asIdent(v)
}
func asAlterActions(v interface{}) []ast.AlterAction {
	if s, ok := v.([]ast.AlterAction); ok {
		return s
	}
	return nil
}
func asIndexHints(v interface{}) []ast.IndexHint {
	if s, ok := v.([]ast.IndexHint); ok {
		return s
	}
	return nil
}
func stringListText(v interface{}) string {
	if s, ok := v.([]string); ok {
		return strings.Join(s, ", ")
	}
	return ""
}

func asStringList(v interface{}) []string {
	if s, ok := v.([]string); ok {
		return s
	}
	return nil
}
func asPartition(v interface{}) *ast.PartitionSpec {
	if p, ok := v.(*ast.PartitionSpec); ok {
		return p
	}
	return nil
}
func asSignalItems(v interface{}) []ast.SignalItem {
	if s, ok := v.([]ast.SignalItem); ok {
		return s
	}
	return nil
}
func asDiagItems(v interface{}) []ast.DiagItem {
	if s, ok := v.([]ast.DiagItem); ok {
		return s
	}
	return nil
}
func asMergeWhens(v interface{}) []ast.MergeWhen {
	if s, ok := v.([]ast.MergeWhen); ok {
		return s
	}
	return nil
}
func asExprSets(v interface{}) [][]ast.Expression {
	if s, ok := v.([][]ast.Expression); ok {
		return s
	}
	return nil
}
func asRenamePairs(v interface{}) []ast.RenamePair {
	if s, ok := v.([]ast.RenamePair); ok {
		return s
	}
	return nil
}
func asVariableList(v interface{}) []*ast.Variable {
	if s, ok := v.([]*ast.Variable); ok {
		return s
	}
	return nil
}
func asUserSpecs(v interface{}) []ast.UserSpec {
	if s, ok := v.([]ast.UserSpec); ok {
		return s
	}
	return nil
}
func joinIdentNames(ids []*ast.Identifier) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, asIdentName(id))
	}
	return strings.Join(names, ", ")
}
func asLockTables(v interface{}) []ast.LockTable {
	if s, ok := v.([]ast.LockTable); ok {
		return s
	}
	return nil
}
func asPartitionDefs(v interface{}) []ast.PartitionDef {
	if s, ok := v.([]ast.PartitionDef); ok {
		return s
	}
	return nil
}
func asPartitionValues(v interface{}) partitionValues {
	if p, ok := v.(partitionValues); ok {
		return p
	}
	return partitionValues{}
}

func asPartitionSpec(v interface{}) *ast.PartitionSpec {
	if p, ok := v.(*ast.PartitionSpec); ok {
		return p
	}
	return nil
}

func asIndexCols(v interface{}) []ast.IndexCol {
	if s, ok := v.([]ast.IndexCol); ok {
		return s
	}
	return nil
}
func asGroupOpt(v interface{}) groupOpt {
	if g, ok := v.(groupOpt); ok {
		return g
	}
	return groupOpt{}
}

// exprText renders a simple expression to text (used for window frame bounds).
func exprText(e ast.Expression) string {
	switch v := e.(type) {
	case *ast.Literal:
		if v.Text != "" {
			return v.Text
		}
		return v.Value
	case *ast.Identifier:
		return strings.Join(v.Parts, ".")
	}
	if e == nil {
		return ""
	}
	return ""
}
func asColumnDef(v interface{}) *ast.ColumnDef {
	if c, ok := v.(*ast.ColumnDef); ok {
		return c
	}
	return nil
}
func asRows(v interface{}) [][]ast.Expression {
	if s, ok := v.([][]ast.Expression); ok {
		return s
	}
	return nil
}
func asNamedWindows(v interface{}) []*ast.NamedWindow {
	if s, ok := v.([]*ast.NamedWindow); ok {
		return s
	}
	return nil
}
func asTableBody(v interface{}) tableBody {
	if b, ok := v.(tableBody); ok {
		return b
	}
	return tableBody{}
}
func asDBOpts(v interface{}) dbOpts {
	if o, ok := v.(dbOpts); ok {
		return o
	}
	return dbOpts{}
}
func mergeAttrs(a, b *colAttrs) *colAttrs {
	if a == nil {
		a = &colAttrs{}
	}
	if b == nil {
		return a
	}
	if b.nullable != ast.NullableDefault {
		a.nullable = b.nullable
	}
	if b.def != nil {
		a.def = b.def
	}
	if b.onUpdate != nil {
		a.onUpdate = b.onUpdate
	}
	if b.comment != "" {
		a.comment = b.comment
	}
	if b.autoIncrement {
		a.autoIncrement = true
	}
	if b.charset != "" {
		a.charset = b.charset
	}
	if b.collate != "" {
		a.collate = b.collate
	}
	if b.unsigned {
		a.unsigned = true
	}
	if b.zerofill {
		a.zerofill = true
	}
	if b.primaryKey {
		a.primaryKey = true
	}
	if b.uniqueKey {
		a.uniqueKey = true
	}
	if b.hasRef {
		a.ref = b.ref
		a.hasRef = true
	}
	if b.check != nil {
		a.check = b.check
	}
	if b.srid != "" {
		a.srid = b.srid
	}
	if b.columnFormat != "" {
		a.columnFormat = b.columnFormat
	}
	if b.storage != "" {
		a.storage = b.storage
	}
	if b.binaryAttr {
		a.binaryAttr = true
	}
	if b.invisible {
		a.invisible = true
	}
	if b.visible {
		a.visible = true
	}
	if b.checkName != "" {
		a.checkName = b.checkName
	}
	if b.checkEnforced != "" {
		a.checkEnforced = b.checkEnforced
	}
	if b.engineAttr != "" {
		a.engineAttr = b.engineAttr
	}
	if b.secondaryAttr != "" {
		a.secondaryAttr = b.secondaryAttr
	}
	if b.hasGenerated {
		a.hasGenerated = true
		a.generated = b.generated
		a.genStored = b.genStored
	}
	return a
}
func appendOpts(v interface{}, o ast.TableOption) []ast.TableOption {
	var out []ast.TableOption
	if s, ok := v.([]ast.TableOption); ok {
		out = s
	}
	return append(out, o)
}
func variableFromToken(t token.Token) *ast.Variable {
	v := &ast.Variable{}
	if t.Type == token.SYSVARIABLE {
		v.IsSystem = true
		name := strings.TrimPrefix(t.Literal, "@@")
		low := strings.ToLower(name)
		for _, scope := range []string{"global", "session", "local"} {
			if strings.HasPrefix(low, scope+".") {
				v.Scope = scope
				name = name[len(scope)+1:]
				break
			}
		}
		v.Name = name
	} else {
		v.Name = strings.TrimPrefix(t.Literal, "@")
	}
	return v
}
func variableText(v *ast.Variable) string {
	if v.IsSystem {
		if v.Scope != "" {
			return "@@" + v.Scope + "." + v.Name
		}
		return "@@" + v.Name
	}
	return "@" + v.Name
}

// asCTEs converts a parsed CTE list into its AST form.
func asCTEs(v interface{}) []*ast.CTE {
	c, _ := v.([]*ast.CTE)
	return c
}

// asWith converts a parsed WITH clause into its AST form, nil when absent.
func asWith(v interface{}) *ast.WithClause {
	w, _ := v.(*ast.WithClause)
	return w
}

// appendFeature accumulates one routine characteristic, preserving source order.
func appendFeature(v interface{}, f ast.RoutineFeature) []ast.RoutineFeature {
	cur, _ := v.([]ast.RoutineFeature)
	return append(cur, f)
}

// asUserSpec converts a parsed user_spec into its AST form.
func asUserSpec(v interface{}) ast.UserSpec {
	u, _ := v.(ast.UserSpec)
	return u
}

// userSpecText renders a user/host pair in the canonical quoted form
// ('u'@'h'), which is what DEFINER clauses carry.
func userSpecText(u ast.UserSpec) string {
	s := "'" + strings.ReplaceAll(u.Name, "'", "''") + "'"
	if u.HasHost {
		s += "@'" + strings.ReplaceAll(u.Host, "'", "''") + "'"
	}
	return s
}

// createOpts accumulates the CREATE prefix options shared by routines,
// triggers, events and views: ALGORITHM=, DEFINER= and SQL SECURITY.
type createOpts struct {
	algorithm string
	definer   string
	security  string
}

func asCreateOpts(v interface{}) createOpts {
	o, _ := v.(createOpts)
	return o
}

// mergeCreateOpts folds one option into the accumulated set.
func mergeCreateOpts(cur, next interface{}) createOpts {
	a := asCreateOpts(cur)
	b := asCreateOpts(next)
	if b.algorithm != "" {
		a.algorithm = b.algorithm
	}
	if b.definer != "" {
		a.definer = b.definer
	}
	if b.security != "" {
		a.security = b.security
	}
	return a
}

// indexKind is the optional UNIQUE/FULLTEXT/SPATIAL qualifier of CREATE INDEX.
type indexKind struct {
	unique   bool
	fulltext bool
	spatial  bool
}

// asRoutineFeatures converts a parsed routine characteristic list.
func asRoutineFeatures(v interface{}) []ast.RoutineFeature {
	f, _ := v.([]ast.RoutineFeature)
	return f
}

// triggerOrder is the optional FOLLOWS/PRECEDES clause of a trigger.
type triggerOrder struct {
	kind string
	ref  *ast.Identifier
}

// tableAliasAsOf 是表引用的「别名 + AS OF SNAPSHOT」组合结果。
// hasAsOf 区分未写该子句与写成 NULL 字面量。
type tableAliasAsOf struct {
	alias    string
	hasAlias bool
	asOf     ast.Expression
	hasAsOf  bool
}

// asTableAliasAsOf 转换「别名 + AS OF SNAPSHOT」组合结果。
func asTableAliasAsOf(v interface{}) tableAliasAsOf {
	t, _ := v.(tableAliasAsOf)
	return t
}
