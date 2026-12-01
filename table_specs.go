package chmeta

import (
	"fmt"
	"reflect"
	"sync"
)

// TableMeta contains cached metadata needed to generate SQL for a ClickHouse table.
// Populated once on first access and read-only thereafter.
type TableMeta struct {
	TableName string
	Columns   []ColumnDef
	Config    TableConfig
}

// chStructMap is the global cache of table metadata, keyed by reflect.Type.
type chStructMap struct {
	m sync.Map
}

func newChStructMap() *chStructMap {
	return new(chStructMap)
}

// get returns cached meta if present, otherwise lazy-initialises from the model itself and stores it.
// The model must implement TableModelMetadata for the lazy path to work.
func (s *chStructMap) get(t reflect.Type, model interface{}) (*TableMeta, error) {
	if v, ok := s.m.Load(t); ok {
		return v.(*TableMeta), nil
	}

	meta, ok := model.(TableModelMetadata)
	if !ok {
		return nil, fmt.Errorf("model %T is not registered and does not implement TableModelMetadata for lazy registration", model)
	}

	newMeta, err := buildMeta(model, meta.GetTableConfig())
	if err != nil {
		return nil, err
	}

	actual, _ := s.m.LoadOrStore(t, newMeta)
	return actual.(*TableMeta), nil
}

func buildMeta(model interface{}, config TableConfig) (*TableMeta, error) {
	namer, ok := model.(TableNamer)
	if !ok {
		return nil, fmt.Errorf("model %T does not implement TableNamer", model)
	}

	columns, err := GetStructColumns(model)
	if err != nil {
		return nil, fmt.Errorf("failed to parse columns for %T: %w", model, err)
	}

	if len(columns) == 0 {
		return nil, fmt.Errorf("no chmeta-tagged fields found in %T", model)
	}

	return &TableMeta{
		TableName: namer.GetTableName(),
		Columns:   columns,
		Config:    config,
	}, nil
}

// GetStructColumns extracts column definitions from a struct using reflection.
// Struct tag format: `chmeta:"name,type[,default[,codec[,comment[,constraint]]]]"`
func GetStructColumns(model interface{}) ([]ColumnDef, error) {
	val := reflect.ValueOf(model)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil, ErrNotAStruct
	}

	var columns []ColumnDef
	typ := val.Type()

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		tag := field.Tag.Get("chmeta")
		if tag == "" || tag == "-" {
			continue
		}

		col := parseColumnTag(field.Name, tag)
		columns = append(columns, col)
	}

	return columns, nil
}

// parseColumnTag parses a ClickHouse column tag.
// Format: "name,type[,default[,codec[,comment[,constraint]]]]"
func parseColumnTag(fieldName, tag string) ColumnDef {
	parts := splitTag(tag)

	col := ColumnDef{
		Name: parts[0],
		Type: parts[1],
	}

	if len(parts) > 2 {
		col.Default = parts[2]
	}
	if len(parts) > 3 {
		col.Codec = parts[3]
	}
	if len(parts) > 4 {
		col.Comment = parts[4]
	}
	if len(parts) > 5 {
		col.Constrain = parts[5]
	}

	if col.Name == "" {
		col.Name = fieldName
	}

	return col
}

// splitTag splits tag value by comma, handling quoted strings so expressions with commas
// can be used in defaults, codecs, or comments.
func splitTag(tag string) []string {
	var parts []string
	var current string
	var inQuotes bool

	for _, char := range tag {
		if char == '"' {
			inQuotes = !inQuotes
			continue
		}
		if char == ',' && !inQuotes {
			parts = append(parts, current)
			current = ""
			continue
		}
		current += string(char)
	}

	if current != "" {
		parts = append(parts, current)
	}

	for len(parts) < 2 {
		parts = append(parts, "")
	}

	return parts
}

var globalCHMetaMap = newChStructMap()

// GetCreateTableSQL returns the CREATE TABLE IF NOT EXISTS DDL for the given model.
// The model must be a non-nil pointer to a struct implementing TableModelMetadata with `chmeta` tags.
func GetCreateTableSQL(model interface{}) (string, error) {
	t, err := resolveStructType(model)
	if err != nil {
		return "", fmt.Errorf("chmeta.GetCreateTableSQL: %w", err)
	}

	meta, err := globalCHMetaMap.get(t, model)
	if err != nil {
		return "", fmt.Errorf("chmeta.GetCreateTableSQL: %w", err)
	}

	sql := GenerateCreateTableSQL(meta.TableName, meta.Columns, meta.Config, meta.Config.Cluster, meta.Config.SkipIndex)
	return sql, nil
}

// GetMeta exposes the cached metadata for a model, triggering lazy registration if needed.
func GetMeta(model interface{}) (*TableMeta, error) {
	t, err := resolveStructType(model)
	if err != nil {
		return nil, fmt.Errorf("chmeta.GetMeta: %w", err)
	}

	meta, err := globalCHMetaMap.get(t, model)
	if err != nil {
		return nil, fmt.Errorf("chmeta.GetMeta: %w", err)
	}

	return meta, nil
}

func resolveStructType(model interface{}) (reflect.Type, error) {
	v := reflect.ValueOf(model)

	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil, fmt.Errorf("model must be a non-nil pointer to struct, got %T", model)
	}

	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("model must be a pointer to struct, got pointer to %s", v.Kind())
	}

	return v.Type(), nil
}
