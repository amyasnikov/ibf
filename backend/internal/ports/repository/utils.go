package repository

// Field represents a single database column update.
type Field struct {
	Name  string // db column name
	Value any
}
