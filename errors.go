package chmeta

import "errors"

var (
	ErrNotAStruct         = errors.New("model must be a struct or struct pointer")
	ErrEmptyColumns       = errors.New("columns cannot be empty")
	ErrInvalidTableName   = errors.New("table name cannot be empty")
	ErrInvalidClusterName = errors.New("cluster name cannot be empty for replicated engine")
)
