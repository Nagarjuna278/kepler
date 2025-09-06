package main

import (
	"github.com/Nagarjuna278/kepler/api"
	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("test_kepler.db"), &gorm.Config{})
	if err != nil {
		panic("Error connecting to database")
	}
	database.CreateSchema(db)

	e := echo.New()

	handler := &database.Handler{DB: db}

	api.SetupAPIroutes(e, handler)

	e.Logger.Fatal(e.Start(":1234"))
}
