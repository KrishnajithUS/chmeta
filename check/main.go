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