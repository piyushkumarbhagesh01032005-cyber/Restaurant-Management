package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() {
	user := "root"
	pass := "piyush@63"
	dbname := "restaurant"

	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s", user, pass, dbname)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Panic(err)
	}

	err = DB.Ping()
	if err != nil {
		log.Panic(err)
	}

	fmt.Println("Database connected!")
}
