package ast

// ColumnDef is a CREATE TABLE column definition.
type ColumnDef struct {
	Name            string
	Type            string
	TypeParams      []Expression
	Unsigned        bool
	Zerofill        bool
	Nullable        Nullable
	Default         Expression
	OnUpdate        Expression // ON UPDATE CURRENT_TIMESTAMP[(n)] / NOW() / ...
	Comment         string
	AutoIncrement   bool
	Charset         string
	Collate         string
	Invisible       bool
	Generated       Expression // GENERATED ALWAYS AS (expr)
	GeneratedStored bool       // true = STORED, false = VIRTUAL

	// 列级约束
	PrimaryKey   bool
	UniqueKey    bool
	RefTable     *Identifier // 列级 REFERENCES
	RefColumns   []*Identifier
	OnDelete     string
	FkOnUpdate   string
	Check        Expression // 列级 CHECK (expr)
	Srid         string     // SRID n
	ColumnFormat string     // COLUMN_FORMAT DEFAULT|FIXED|DYNAMIC
	Storage      string     // STORAGE DISK|MEMORY
	BinaryAttr   bool       // 列 BINARY 属性

	// 批次6：列属性补全。
	Visible       bool   // 列级 VISIBLE（INVISIBLE 的对照）
	CheckEnforced string // "", "ENFORCED", "NOT ENFORCED"
	CheckName     string // CONSTRAINT name CHECK (...)
	EngineAttr    string // ENGINE_ATTRIBUTE '...'
	SecondaryAttr string // SECONDARY_ENGINE_ATTRIBUTE '...'
}

// Nullable is a tri-state column nullability.
type Nullable int

const (
	NullableDefault Nullable = iota
	NullableYes
	NullableNo
)

func (n Nullable) String() string {
	switch n {
	case NullableYes:
		return "NULL"
	case NullableNo:
		return "NOT NULL"
	}
	return ""
}

// ConstraintDef is a table-level constraint.
type ConstraintDef struct {
	Name        string
	Kind        string        // "PRIMARY KEY","UNIQUE","KEY","INDEX","FOREIGN KEY","CHECK"
	Columns     []*Identifier // index/pr key columns (as names)
	IndexCols   []IndexCol    // KEY/INDEX/UNIQUE 带顺序/长度的列
	Options     []string      // KEY/INDEX/UNIQUE 索引选项 (LOCAL/GLOBAL/KEY_BLOCK_SIZE/COMMENT)
	ColumnGroup string        // KEY/INDEX/UNIQUE ... WITH COLUMN GROUP (...)
	Storing     []*Identifier // STORING (b, c)
	WithOpts    []string      // WITH (...)
	Check       Expression    // CHECK (expr)
	IndexType   string
	RefTable    *Identifier   // FOREIGN KEY ... REFERENCES table
	RefColumns  []*Identifier // REFERENCES table (cols)
	OnDelete    string        // ON DELETE RESTRICT|CASCADE|SET NULL|NO ACTION|SET DEFAULT
	OnUpdate    string        // ON UPDATE ...
}

// TableOption is a generic CREATE TABLE option (ENGINE=.., COMMENT=.., ...).
type TableOption struct {
	Name  string
	Value string
	Expr  Expression // 以表达式取值的选项，如 TTL = expr
	Sep   string     // "=" when the source wrote `NAME=value`, "" for `NAME value`
}

// CreateTableStmt is CREATE [TEMPORARY] TABLE.
type CreateTableStmt struct {
	Base
	Temp        bool
	IfNotExists bool
	Table       *Identifier
	Columns     []*ColumnDef
	Constraints []*ConstraintDef
	Options     []TableOption
	Partition   *PartitionSpec
	ColumnGroup string      // 表级 WITH COLUMN GROUP (...)
	Select      *SelectStmt // CREATE TABLE ... AS SELECT
}

// PartitionByKind is the partitioning method.
type PartitionByKind string

const (
	PartitionRange        PartitionByKind = "RANGE"
	PartitionRangeColumns PartitionByKind = "RANGE COLUMNS"
	PartitionList         PartitionByKind = "LIST"
	PartitionListColumns  PartitionByKind = "LIST COLUMNS"
	PartitionHash         PartitionByKind = "HASH"
	PartitionKey          PartitionByKind = "KEY"
	PartitionRandom       PartitionByKind = "RANDOM"
)

// PartitionSpec is a PARTITION BY clause on CREATE TABLE.
type PartitionSpec struct {
	Kind       PartitionByKind
	Expr       Expression    // RANGE/LIST/HASH key expression
	Columns    []*Identifier // RANGE/LIST COLUMNS, KEY columns
	Count      Expression    // PARTITIONS n
	Auto       bool          // PARTITIONS AUTO
	Size       Expression    // PARTITION SIZE n (auto partition)
	SplitSize  Expression    // SIZE ('1G') 自动分裂 tablet 大小（RANGE/RANGE COLUMNS）
	Partitions []PartitionDef

	// SUBPARTITION BY ...
	SubKind       PartitionByKind
	SubExpr       Expression
	SubColumns    []*Identifier
	SubCount      Expression
	SubTemplate   bool           // SUBPARTITION TEMPLATE
	SubPartitions []PartitionDef // SUBPARTITION TEMPLATE 中定义的模板子分区
}

// PartitionDef is one PARTITION p... definition.
type PartitionDef struct {
	Name      string
	ValueKind string // "LESS THAN" or "IN"
	Values    []Expression
	MaxValue  bool // VALUES LESS THAN MAXVALUE (无括号)
	Default   bool // VALUES IN (DEFAULT) 默认分区
	Options   []TableOption
	Subs      []PartitionDef // 分区内 SUBPARTITION sp0, sp1
}

// CreateDatabaseStmt is CREATE DATABASE/SCHEMA.
type CreateDatabaseStmt struct {
	Base
	IfNotExists bool
	Name        string
	Charset     string
	Collate     string
}

// DropDatabaseStmt is DROP DATABASE/SCHEMA.
type DropDatabaseStmt struct {
	Base
	IfExists bool
	Name     string
}

// AlterDatabaseStmt is ALTER DATABASE/SCHEMA.
type AlterDatabaseStmt struct {
	Base
	Name    string
	Charset string
	Collate string
}

// TransferPartitionStmt is ALTER SYSTEM [CANCEL] TRANSFER PARTITION.
type TransferPartitionStmt struct {
	Base
	Cancel   bool
	All      bool
	TableID  Expression
	ObjectID Expression
	LS       Expression
	Tenant   string
}

// AlterSystemStmt is ALTER SYSTEM SET name = value.
type AlterSystemStmt struct {
	Base
	Name  string
	Value Expression
}

// CreateSequenceStmt is CREATE SEQUENCE.
type CreateSequenceStmt struct {
	Base
	IfNotExists bool
	Name        string
	StartWith   Expression
	IncrementBy Expression
	MinValue    Expression
	MaxValue    Expression
	Cache       Expression
	Cycle       string // "", "CYCLE", "NOCYCLE"
	Order       string // "", "ORDER", "NOORDER"
}

// DropSequenceStmt is DROP SEQUENCE.
type DropSequenceStmt struct {
	Base
	IfExists bool
	Name     string
}

// CreateViewStmt is CREATE [OR REPLACE] VIEW.
type CreateViewStmt struct {
	Base
	OrReplace   bool
	Algorithm   string // "", "UNDEFINED", "MERGE", "TEMPTABLE"
	Definer     string // 'u'@'h'
	Security    string // "", "DEFINER", "INVOKER"
	Name        *Identifier
	Columns     []*Identifier
	Select      *SelectStmt
	CheckOption string // "", "CASCADED", "LOCAL"
}

// DropViewStmt is DROP VIEW.
type DropViewStmt struct {
	Base
	IfExists bool
	Names    []*Identifier
}

// CreateTablegroupStmt is CREATE TABLEGROUP.
type CreateTablegroupStmt struct {
	Base
	IfNotExists bool
	Name        string
	Options     []Option
}

// DropTablegroupStmt is DROP TABLEGROUP.
type DropTablegroupStmt struct {
	Base
	IfExists bool
	Name     string
}

// CreateTablespaceStmt is CREATE TABLESPACE.
type CreateTablespaceStmt struct {
	Base
	Name    string
	Options []Option
}

// DropTablespaceStmt is DROP TABLESPACE.
type DropTablespaceStmt struct {
	Base
	IfExists bool
	Name     string
}

// AlterMViewStmt is ALTER MATERIALIZED VIEW.
type AlterMViewStmt struct {
	Base
	Name    *Identifier
	Refresh string // "FAST","COMPLETE","FORCE",""
	Mode    string // "ON DEMAND","ON COMMIT",""
}

// MLogStmt is CREATE|ALTER|DROP MATERIALIZED VIEW LOG ON table.
type MLogStmt struct {
	Base
	Action       string // "CREATE","ALTER","DROP"
	IfExists     bool
	Table        *Identifier
	WithPrimary  bool
	IncludingNew bool
}

// CreateOutlineStmt is CREATE OUTLINE.
type CreateOutlineStmt struct {
	Base
	Name   *Identifier
	Text   string // ON 'sql text'
	Select *SelectStmt
}

// AlterOutlineStmt is ALTER OUTLINE.
type AlterOutlineStmt struct {
	Base
	Name   *Identifier
	Text   string
	Select *SelectStmt
}

// DropOutlineStmt is DROP OUTLINE.
type DropOutlineStmt struct {
	Base
	IfExists bool
	Name     *Identifier
}

// AlterTablespaceStmt is ALTER TABLESPACE.
type AlterTablespaceStmt struct {
	Base
	Name    string
	Options []Option
}

// AlterTablegroupStmt is ALTER TABLEGROUP.
type AlterTablegroupStmt struct {
	Base
	Name     string
	Options  []Option
	AddTable *Identifier // ALTER TABLEGROUP ... ADD TABLE t
}

// CreateMViewStmt is CREATE MATERIALIZED VIEW.
type CreateMViewStmt struct {
	Base
	Name    *Identifier
	Columns []*Identifier
	Refresh string // "FAST","COMPLETE","FORCE",""
	Mode    string // "ON DEMAND","ON COMMIT",""
	Select  *SelectStmt
}

// DropMViewStmt is DROP MATERIALIZED VIEW.
type DropMViewStmt struct {
	Base
	IfExists bool
	Names    []*Identifier
}

// FlashbackTableStmt is FLASHBACK TABLE ... TO BEFORE DROP | TO SNAPSHOT ... .
type FlashbackTableStmt struct {
	Base
	Tables       []*Identifier
	ToBeforeDrop bool
	Snapshot     string
	RenameTo     *Identifier
}

// RenamePair is one "a TO b" mapping in RENAME TABLE.
type RenamePair struct {
	From *Identifier
	To   *Identifier
}

// RenameTableStmt is RENAME TABLE a TO b[, c TO d, …].
type RenameTableStmt struct {
	Base
	Pairs []RenamePair
}

// CreateTableLikeStmt is CREATE TABLE t LIKE src.
type CreateTableLikeStmt struct {
	Base
	Table *Identifier
	Like  *Identifier
}

// CreateIndexStmt is CREATE [UNIQUE] INDEX.
// CreateIndexStmt is CREATE [UNIQUE] INDEX.
type CreateIndexStmt struct {
	Base
	Unique      bool
	Fulltext    bool
	Spatial     bool
	IfNotExists bool
	Name        *Identifier
	Table       *Identifier
	Columns     []IndexCol
	Method      string   // USING BTREE/HASH
	Options     []string // GLOBAL/LOCAL/KEY_BLOCK_SIZE/COMMENT/...
	Parser      string   // WITH PARSER ngram
	Visibility  string   // "", "VISIBLE", "INVISIBLE"
	Algorithm   string   // ALGORITHM=INPLACE
	Lock        string   // LOCK=NONE
	Partition   *PartitionSpec
	ColumnGroup string        // WITH COLUMN GROUP (...)
	Storing     []*Identifier // STORING (b, c)
	WithOpts    []string      // WITH (cf='default', ...)
}

// IndexCol 是索引列：可带前缀长度与排序方向。
type IndexCol struct {
	Name     *Identifier
	Length   Expression // a(10)
	Desc     bool
	HasOrder bool       // 显式 ASC/DESC
	Expr     Expression // 函数索引列：KEY idx ((expr))
}

// DropTableStmt is DROP TABLE.
type DropTableStmt struct {
	Base
	IfExists bool
	Tables   []*Identifier
}

// DropIndexStmt is DROP INDEX.
type DropIndexStmt struct {
	Base
	Name  *Identifier
	Table *Identifier
}

// AlterActionKind enumerates ALTER TABLE sub-actions.
type AlterActionKind string

const (
	AlterAddColumn      AlterActionKind = "ADD COLUMN"
	AlterDropColumn     AlterActionKind = "DROP COLUMN"
	AlterModifyColumn   AlterActionKind = "MODIFY COLUMN"
	AlterChangeColumn   AlterActionKind = "CHANGE COLUMN"
	AlterRenameColumn   AlterActionKind = "RENAME COLUMN"
	AlterRenameTable    AlterActionKind = "RENAME TABLE"
	AlterAddIndex       AlterActionKind = "ADD INDEX"
	AlterDropIndex      AlterActionKind = "DROP INDEX"
	AlterRenameIndex    AlterActionKind = "RENAME INDEX"
	AlterDropPrimaryKey AlterActionKind = "DROP PRIMARY KEY"
	AlterAddConstraint  AlterActionKind = "ADD CONSTRAINT"
	AlterSetDefault     AlterActionKind = "ALTER COLUMN SET DEFAULT"
	AlterDropDefault    AlterActionKind = "ALTER COLUMN DROP DEFAULT"

	AlterAddPartition         AlterActionKind = "ADD PARTITION"
	AlterDropPartition        AlterActionKind = "DROP PARTITION"
	AlterTruncatePartition    AlterActionKind = "TRUNCATE PARTITION"
	AlterAddSubpartition      AlterActionKind = "ADD SUBPARTITION"
	AlterDropSubpartition     AlterActionKind = "DROP SUBPARTITION"
	AlterTruncateSubpartition AlterActionKind = "TRUNCATE SUBPARTITION"
	AlterCoalescePartition    AlterActionKind = "COALESCE PARTITION"
	AlterExchangePartition    AlterActionKind = "EXCHANGE PARTITION"
	AlterReorganizePartition  AlterActionKind = "REORGANIZE PARTITION"
	AlterRemovePartitioning   AlterActionKind = "REMOVE PARTITIONING"

	AlterAddColumns         AlterActionKind = "ADD COLUMNS"
	AlterConvertCharset     AlterActionKind = "CONVERT TO CHARACTER SET"
	AlterAutoIncrement      AlterActionKind = "AUTO_INCREMENT"
	AlterVisibleIndex       AlterActionKind = "ALTER INDEX VISIBLE"
	AlterInvisibleIndex     AlterActionKind = "ALTER INDEX INVISIBLE"
	AlterEnableKeys         AlterActionKind = "ENABLE KEYS"
	AlterDisableKeys        AlterActionKind = "DISABLE KEYS"
	AlterDropCheck          AlterActionKind = "DROP CHECK"
	AlterDropConstraint     AlterActionKind = "DROP CONSTRAINT"
	AlterDropForeignKey     AlterActionKind = "DROP FOREIGN KEY"
	AlterSetColumnVisible   AlterActionKind = "ALTER COLUMN SET VISIBLE"
	AlterSetColumnInvisible AlterActionKind = "ALTER COLUMN SET INVISIBLE"
	AlterAddFulltextIndex   AlterActionKind = "ADD FULLTEXT INDEX"
	AlterAddSpatialIndex    AlterActionKind = "ADD SPATIAL INDEX"
	AlterForce              AlterActionKind = "FORCE"
	AlterRepartition        AlterActionKind = "PARTITION BY"
	AlterAlgorithm          AlterActionKind = "ALGORITHM"
	AlterLock               AlterActionKind = "LOCK"
	AlterAssignTablespace   AlterActionKind = "TABLESPACE"
	// 批次3：表选项入口、RENAME AS、分区维护动词、TABLESPACE 运维、ORDER BY、RLS。
	AlterTableOption       AlterActionKind = "TABLE OPTION"
	AlterRenameAs          AlterActionKind = "RENAME AS"
	AlterAnalyzePartition  AlterActionKind = "ANALYZE PARTITION"
	AlterCheckPartition    AlterActionKind = "CHECK PARTITION"
	AlterOptimizePartition AlterActionKind = "OPTIMIZE PARTITION"
	AlterRebuildPartition  AlterActionKind = "REBUILD PARTITION"
	AlterRepairPartition   AlterActionKind = "REPAIR PARTITION"
	AlterDiscardTablespace AlterActionKind = "DISCARD TABLESPACE"
	AlterImportTablespace  AlterActionKind = "IMPORT TABLESPACE"
	AlterOrderBy           AlterActionKind = "ORDER BY"
	AlterEnableRLS         AlterActionKind = "ENABLE ROW LEVEL SECURITY"
)

// AlterAction is one comma-separated action in an ALTER TABLE statement.
type AlterAction struct {
	Kind       AlterActionKind
	Column     *ColumnDef  // ADD/MODIFY/CHANGE COLUMN definition
	OldName    string      // CHANGE COLUMN old name
	Name       string      // index/constraint/column name; RENAME INDEX old name
	NewName    string      // RENAME INDEX new name
	Target     *Identifier // RENAME TO table
	Columns    []*Identifier
	Unique     bool
	Constraint *ConstraintDef
	Default    Expression

	// column position / convert charset
	Position     string // "","FIRST","AFTER"
	RefCol       string
	IfNotExists  bool           // ADD COLUMN IF NOT EXISTS
	IfExists     bool           // DROP COLUMN IF EXISTS
	Partition    *PartitionSpec // ALTER ... PARTITION BY
	ColumnDefs   []*ColumnDef
	Charset      string
	Collate      string
	IndexOptions []string // ADD INDEX ... LOCAL/GLOBAL/COMMENT '..'/KEY_BLOCK_SIZE=n
	Visible      bool     // ALTER INDEX ... VISIBLE/INVISIBLE
	IndexCols    []IndexCol
	ColumnGroup  string        // ADD INDEX ... WITH COLUMN GROUP (...)
	Storing      []*Identifier // ADD INDEX ... STORING (b, c)
	WithOpts     []string      // ADD INDEX ... WITH (...)

	// partition operations
	PartitionDefs []PartitionDef
	Names         []string
	All           bool
	Count         Expression
	With          *Identifier
	PartitionName string // MODIFY PARTITION p ADD SUBPARTITION
	Validation    string // EXCHANGE PARTITION ... [WITH|WITHOUT] VALIDATION

	// 批次3：表选项（ENGINE/ROW_FORMAT/COMMENT/DEFAULT COLLATE ...）与 ORDER BY。
	TableOption *TableOption
	OrderBy     []OrderItem
}

// AlterTableStmt is ALTER TABLE with one or more actions.
type AlterTableStmt struct {
	Base
	Table   *Identifier
	Actions []AlterAction
}

// TruncateStmt is TRUNCATE TABLE.
type TruncateStmt struct {
	Base
	Table      *Identifier
	Partitions []string // TRUNCATE TABLE t PARTITION (p0, p1)
}
