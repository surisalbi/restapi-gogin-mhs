package models

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func SetupModels() *gorm.DB {
	dsn := "root:root@(localhost:8880)/db_mahasiswa?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		// MENGGUNAKAN SINGULAR TABLE
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		panic("Failed to connect database")
	}

	db.AutoMigrate(&Mahasiswa{})

	return db
}