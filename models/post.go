package models

import "database/sql"

type Post struct {
	ID          int
	Approve     bool
	Autor       string
	Category    string
	AltName     string
	AllowMain   bool
	RelatedJSON sql.NullString
	Fixed       int
}
