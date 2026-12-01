package chmeta

// EngineType represents a ClickHouse table engine.
type EngineType string

const (
	EngineMergeTree                    EngineType = "MergeTree"
	EngineReplicatedMergeTree          EngineType = "ReplicatedMergeTree"
	EngineReplacingMergeTree           EngineType = "ReplacingMergeTree"
	EngineReplicatedReplacingMergeTree EngineType = "ReplicatedReplacingMergeTree"
	EngineAggregatingMergeTree         EngineType = "AggregatingMergeTree"
)

// TableConfig holds ClickHouse table configuration.
type TableConfig struct {
	Engine      EngineType        // Table engine (MergeTree, ReplicatedMergeTree, etc.)
	OrderBy     []string          // ORDER BY clause columns
	PartitionBy []string          // PARTITION BY clause columns
	PrimaryKey  []string          // PRIMARY KEY columns
	Cluster     string            // Cluster name for replication (ON CLUSTER)
	TTL         string            // Time-to-live expression (optional)
	SkipIndex   string            // Skip index clause to include (optional)
	Settings    map[string]string // Engine-specific settings (optional)
}

// ColumnDef defines a ClickHouse column.
type ColumnDef struct {
	Name      string
	Type      string
	Default   string // DEFAULT expression (optional)
	Codec     string // Compression codec (optional, pipe-delimited e.g. "Delta|ZSTD")
	Comment   string // Column comment (optional)
	Constrain string // Column constraint (optional, e.g. "NOT NULL")
}

// TableNamer provides the ClickHouse table name for a model.
type TableNamer interface {
	GetTableName() string
}

// TableModelMetadata provides table name, column definitions, and engine config for a model.
type TableModelMetadata interface {
	TableNamer
	GetColumns() []ColumnDef
	GetTableConfig() TableConfig
}
