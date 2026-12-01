package chmeta

import (
	"strings"
	"testing"
	"time"
)

type sampleDeviceStat struct {
	DeviceID       int64     `ch:"deviceId"       chmeta:"deviceId,Int64"`
	SignalStrength int32     `ch:"signalStrength" chmeta:"signalStrength,Int32,0,ZSTD,RSSI in dBm"`
	CreatedAt      time.Time `ch:"createdAt"      chmeta:"createdAt,DateTime64(3),now(),Delta|ZSTD"`
	Ignored        string    `chmeta:"-"`
	Untagged       string
}

func (s *sampleDeviceStat) GetTableName() string {
	return "deviceNetworkStats"
}

func (s *sampleDeviceStat) GetColumns() []ColumnDef {
	cols, _ := GetStructColumns(s)
	return cols
}

func (s *sampleDeviceStat) GetTableConfig() TableConfig {
	return TableConfig{
		Engine:      EngineMergeTree,
		OrderBy:     []string{"deviceId", "createdAt"},
		PartitionBy: []string{"toYYYYMM(createdAt)"},
		TTL:         "createdAt + INTERVAL 90 DAY",
	}
}

type sampleReplicatedModel struct {
	ID   int64  `chmeta:",Int64"`
	Note string `chmeta:"note,String,,LZ4"`
}

func (r *sampleReplicatedModel) GetTableName() string {
	return "replicatedEvents"
}

func (r *sampleReplicatedModel) GetColumns() []ColumnDef {
	cols, _ := GetStructColumns(r)
	return cols
}

func (r *sampleReplicatedModel) GetTableConfig() TableConfig {
	return TableConfig{
		Engine:    EngineType("ReplicatedMergeTree('/clickhouse/tables/{shard}/replicatedEvents', '{replica}')"),
		Cluster:   "analytics_cluster",
		OrderBy:   []string{"ID"},
		SkipIndex: "\n  INDEX idx_note note TYPE tokenbf_v1(256, 2, 0) GRANULARITY 4",
		Settings:  map[string]string{"index_granularity": "8192"},
	}
}

type noTagsModel struct {
	Name string
}

func (n *noTagsModel) GetTableName() string        { return "noTags" }
func (n *noTagsModel) GetColumns() []ColumnDef     { return nil }
func (n *noTagsModel) GetTableConfig() TableConfig { return TableConfig{Engine: EngineMergeTree} }

func TestGetCreateTableSQL_MergeTree(t *testing.T) {
	sql, err := GetCreateTableSQL(&sampleDeviceStat{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := []string{
		"CREATE TABLE IF NOT EXISTS deviceNetworkStats (",
		"deviceId Int64,",
		"signalStrength Int32 DEFAULT 0 CODEC(ZSTD) COMMENT 'RSSI in dBm',",
		"createdAt DateTime64(3) DEFAULT now() CODEC(Delta, ZSTD)",
		") ENGINE = MergeTree",
		"ORDER BY (deviceId, createdAt)",
		"PARTITION BY (toYYYYMM(createdAt))",
		"TTL createdAt + INTERVAL 90 DAY;",
	}

	for _, want := range checks {
		if !strings.Contains(sql, want) {
			t.Errorf("generated SQL missing %q\nGot:\n%s", want, sql)
		}
	}

	if strings.Contains(sql, "Ignored") || strings.Contains(sql, "Untagged") {
		t.Errorf("generated SQL should skip untagged and '-' fields\nGot:\n%s", sql)
	}
}

func TestGetCreateTableSQL_ReplicatedWithClusterAndSkipIndex(t *testing.T) {
	sql, err := GetCreateTableSQL(&sampleReplicatedModel{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := []string{
		"CREATE TABLE IF NOT EXISTS replicatedEvents ON CLUSTER analytics_cluster (",
		"ID Int64,",
		"note String CODEC(LZ4),",
		"INDEX idx_note note TYPE tokenbf_v1(256, 2, 0) GRANULARITY 4",
		"ORDER BY (ID)",
		"SETTINGS index_granularity = 8192;",
	}

	for _, want := range checks {
		if !strings.Contains(sql, want) {
			t.Errorf("generated SQL missing %q\nGot:\n%s", want, sql)
		}
	}
}

func TestGetCreateTableSQL_Errors(t *testing.T) {
	if _, err := GetCreateTableSQL(nil); err == nil {
		t.Error("expected error for nil model")
	}

	if _, err := GetCreateTableSQL(sampleDeviceStat{}); err == nil {
		t.Error("expected error for non-pointer struct")
	}

	if _, err := GetCreateTableSQL(&noTagsModel{}); err == nil {
		t.Error("expected error for struct with no chmeta tags")
	}
}

func TestGetMeta(t *testing.T) {
	meta, err := GetMeta(&sampleDeviceStat{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.TableName != "deviceNetworkStats" {
		t.Errorf("expected table name deviceNetworkStats, got %s", meta.TableName)
	}
	if len(meta.Columns) != 3 {
		t.Errorf("expected 3 columns, got %d", len(meta.Columns))
	}
}
