package chmeta

import "strings"

// GenerateCreateTableSQL generates a CREATE TABLE IF NOT EXISTS SQL statement for ClickHouse.
func GenerateCreateTableSQL(tableName string, columns []ColumnDef, config TableConfig, onCluster string, skipIndex string) string {
	sql := "CREATE TABLE IF NOT EXISTS " + tableName + " "

	if onCluster != "" {
		sql += "ON CLUSTER " + onCluster + " "
	}

	sql += "("

	for i, col := range columns {
		sql += "\n  " + col.Name + " " + col.Type

		if col.Default != "" {
			sql += " DEFAULT " + col.Default
		}

		// Split | and rejoin with ", " to produce CODEC(Delta(4), ZSTD(1))
		if col.Codec != "" {
			codecs := strings.Join(strings.Split(col.Codec, "|"), ", ")
			sql += " CODEC(" + codecs + ")"
		}

		if col.Comment != "" {
			sql += " COMMENT '" + col.Comment + "'"
		}

		if i < len(columns)-1 {
			sql += ","
		}

		// Add skip index string after the last column
		if i == len(columns)-1 && skipIndex != "" {
			sql += "," + skipIndex
		}
	}

	sql += "\n) ENGINE = " + string(config.Engine)

	engineStr := string(config.Engine)
	if strings.Contains(engineStr, "MergeTree") {
		if len(config.OrderBy) > 0 {
			sql += "\nORDER BY (" + joinStrings(config.OrderBy) + ")"
		}

		if len(config.PartitionBy) > 0 {
			sql += "\nPARTITION BY (" + joinStrings(config.PartitionBy) + ")"
		}

		if len(config.PrimaryKey) > 0 {
			sql += "\nPRIMARY KEY (" + joinStrings(config.PrimaryKey) + ")"
		}
	}

	if config.TTL != "" {
		sql += "\nTTL " + config.TTL
	}

	if len(config.Settings) > 0 {
		sql += "\nSETTINGS "
		first := true
		for key, val := range config.Settings {
			if !first {
				sql += ", "
			}
			sql += key + " = " + val
			first = false
		}
	}

	sql += ";"

	return sql
}

func joinStrings(strs []string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}
