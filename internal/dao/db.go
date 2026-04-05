package dao

import "database/sql"

func OpenMySQL(dsn string) (*sql.DB, error) {
	return sql.Open("mysql", dsn)
}
