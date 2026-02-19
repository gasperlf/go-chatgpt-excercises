package db

import (
	"database/sql"
)

type Mysql struct {
	Conn *sql.DB
}

type Postgres struct {
	Conn *sql.DB
}

type ORM struct {
	db DB
}

func New(db DB) *ORM {
	return &ORM{db: db}
}

type DB interface {
	Insert(table string, data map[string]interface{}) error
}

func (o *ORM) Insert(table string, data map[string]interface{}) error {
	return o.db.Insert(table, data)
}

func (m *Mysql) Insert(table string, data map[string]interface{}) error {
	// Insert data into MySQL database
	return nil
}

func (p *Postgres) Insert(table string, data map[string]interface{}) error {
	// Insert data into PostgreSQL database
	return nil
}
