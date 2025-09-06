package database

import "gorm.io/gorm"

func CreateSchema(db *gorm.DB) {
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Chunk{})
	db.AutoMigrate(&Doc{})
	db.AutoMigrate(&DocAccess{})
}
