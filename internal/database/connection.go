package database

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
)

func Conectar() (*sql.DB, error) {
	dsn := "root:12345678@tcp(localhost:3306)/testego"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Conectado ao MySQL com sucesso!")
	return db, nil
}
