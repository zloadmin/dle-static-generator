package mysql

import (
	"database/sql"
	"dle-static-generator/config"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func Connect(config *config.SiteConfig) (*sql.DB, error) {
	//dsn := os.Getenv("MYSQL_DSN")

	host := config.Database.Host
	port := config.Database.Port
	name := config.Database.Name
	username := config.Database.Username
	password := config.Database.Password

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username,
		password,
		host,
		port,
		name,
	)

	if dsn == "" {
		return nil, fmt.Errorf("MYSQL_DSN environment variable not set")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)

	return db, nil
}
