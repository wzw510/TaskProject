package main

import (
	"TaskProject/Task03/hookpro03"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/gorm_task?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	//theme01.Run(db)
	//theme02.Run(db)
	//sqlx01.Run(db)
	//sqlx02.Run(db)
	//hookpro01.Run(db)
	//hookpro02.Run(db)
	hookpro03.Run(db)
}
