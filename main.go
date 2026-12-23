package main

import (
	"dle-static-generator/internal/mysql"
	"dle-static-generator/internal/scanner"
	"log"

	"github.com/joho/godotenv"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	db, err := mysql.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s := scanner.New(db)

	if err := s.Scan(); err != nil {
		log.Fatal(err)
	}
}
