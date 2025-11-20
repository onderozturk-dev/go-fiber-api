package database

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	db , err := gorm.Open(sqlite.Open("Database.db"))
	if err != nil {
		fmt.Println("DATABASE CONNECTİON ERROR")
	}
	DB = db
	fmt.Println("CONNECTED TO DATABASE") 
}