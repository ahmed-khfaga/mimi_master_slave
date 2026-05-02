package main

import (
	"database/sql"
	"fmt"

	_ "github.com/denisenkom/go-mssqldb"
)

var db *sql.DB

func InitDB(port string) {
	connString := fmt.Sprintf(
		"server=localhost,1433;database=node_%s;trusted_connection=yes",
		port,
	)
	var err error
	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to DB:", "node_"+port)
}
