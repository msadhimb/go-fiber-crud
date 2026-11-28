package connection

import (
	"database/sql"
	"fmt"
	"golang-mark-ii-fiber/internal/config"
	"log"

	_ "github.com/lib/pq"
)

func GetDatabase(conf config.Database) *sql.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s", 
		conf.Host, 
		conf.Port, 
		conf.User, 
		conf.Password, 
		conf.Name, 
		conf.Tz,
	)

	db,err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to open connection", err.Error())
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping connection", err.Error())
	}

	return db
}
