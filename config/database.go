package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {

	dsn := "root:vansh@2002@tcp(localhost:3306)/learndb?parseTime=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error opening DB:", err)
	}


	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}
	
	fmt.Println("DB connected successfully")
	DB=db

	// defer DB.Close()
}