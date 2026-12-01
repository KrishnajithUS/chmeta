# chmeta

Lightweight, zero-dependency Go package for generating ClickHouse `CREATE TABLE IF NOT EXISTS` DDL statements from Go struct tags (`chmeta`) with thread-safe reflection caching.

## Features

- **Tag-driven ClickHouse DDL**: Define column names, types, defaults, compression codecs, and comments directly on your Go structs using `chmeta` tags.
- **Zero external dependencies**: Uses only the Go standard library (`reflect`, `sync`, `strings`, `fmt`, `errors`).
- **Cached reflection**: Struct metadata is parsed once per type and cached in a `sync.Map`.
- **Engine & cluster support**: Works with `MergeTree`, `ReplacingMergeTree`, `AggregatingMergeTree`, `Replicated*` engines, `ON CLUSTER`, `ORDER BY`, `PARTITION BY`, `PRIMARY KEY`, `TTL`, skip indexes, and `SETTINGS`.

## Installation


```bash
go get github.com/KrishnajithUS/chmeta
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/KrishnajithUS/chmeta"
)

type DeviceTelemetry struct {
	DeviceID       int64     `ch:"deviceId"       chmeta:"deviceId,Int64"`
	SignalStrength int32     `ch:"signalStrength" chmeta:"signalStrength,Int32,0,ZSTD,RSSI in dBm"`
	CreatedAt      time.Time `ch:"createdAt"      chmeta:"createdAt,DateTime64(3),now(),Delta|ZSTD"`
	InternalNote   string    `chmeta:"-"` // skipped
}

func (d *DeviceTelemetry) GetTableName() string {
	return "deviceTelemetry"
}

func (d *DeviceTelemetry) GetColumns() []chmeta.ColumnDef {
	cols, _ := chmeta.GetStructColumns(d)
	return cols
}

func (d *DeviceTelemetry) GetTableConfig() chmeta.TableConfig {
	return chmeta.TableConfig{
		Engine:      chmeta.EngineMergeTree,
		OrderBy:     []string{"deviceId", "createdAt"},
		PartitionBy: []string{"toYYYYMM(createdAt)"},
		TTL:         "createdAt + INTERVAL 90 DAY",
	}
}

func main() {
	ddl, err := chmeta.GetCreateTableSQL(&DeviceTelemetry{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ddl)
}
```

Output:

```sql
CREATE TABLE IF NOT EXISTS deviceTelemetry (
  deviceId Int64,
  signalStrength Int32 DEFAULT 0 CODEC(ZSTD) COMMENT 'RSSI in dBm',
  createdAt DateTime64(3) DEFAULT now() CODEC(Delta, ZSTD)
) ENGINE = MergeTree
ORDER BY (deviceId, createdAt)
PARTITION BY (toYYYYMM(createdAt))
TTL createdAt + INTERVAL 90 DAY;
```

## `chmeta` Tag Format

```text
`chmeta:"name,type[,default[,codec[,comment[,constraint]]]]"`
```

| Position | Field | Required | Notes |
| --- | --- | --- | --- |
| 0 | `name` | Yes (or empty) | Column name in ClickHouse. If left empty (`chmeta:",Int64"`), defaults to the Go struct field name. |
| 1 | `type` | Yes | ClickHouse column type (e.g. `Int64`, `String`, `DateTime64(3)`, `Array(Int32)`). |
| 2 | `default` | No | `DEFAULT` expression (e.g. `0`, `now()`). |
| 3 | `codec` | No | Compression codec(s). Separate multiple codecs with `\|` (e.g. `Delta\|ZSTD` -> `CODEC(Delta, ZSTD)`). |
| 4 | `comment` | No | Column `COMMENT` string. |
| 5 | `constraint` | No | Optional constraint metadata parsed into `ColumnDef.Constrain`. |

### Special Cases

- **Skip a field**: Omit the `chmeta` tag or use `chmeta:"-"`.
- **Commas inside tag values**: Wrap values containing commas in double quotes inside the raw tag string.

## Cluster & Replicated Engines

```go
func (d *DeviceTelemetry) GetTableConfig() chmeta.TableConfig {
	return chmeta.TableConfig{
		Engine:      chmeta.EngineType("ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/deviceTelemetry', '{replica}', createdAt)"),
		Cluster:     "my_cluster",
		OrderBy:     []string{"deviceId"},
		Settings:    map[string]string{"index_granularity": "8192"},
	}
}
```

## API Reference

- `GetCreateTableSQL(model interface{}) (string, error)` — Lazily parses/caches `model` (must be a non-nil pointer to a struct implementing `TableModelMetadata`) and returns the `CREATE TABLE IF NOT EXISTS` SQL.
- `GetMeta(model interface{}) (*TableMeta, error)` — Returns the cached `*TableMeta` (`TableName`, `Columns`, `Config`) for `model`.
- `GetStructColumns(model interface{}) ([]ColumnDef, error)` — Extracts `[]ColumnDef` from `chmeta` struct tags.
- `GenerateCreateTableSQL(tableName string, columns []ColumnDef, config TableConfig, onCluster string, skipIndex string) string` — Low-level DDL builder.
