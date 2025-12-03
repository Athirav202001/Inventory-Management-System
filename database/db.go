package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB() (*gorm.DB, error) {
	conneString := "host=localhost user=postgres password=PSK~nd14 dbname=inventory port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(conneString), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	db.AutoMigrate(
		&User{},
		&Product{},
		&Variant{},
		&VariantOption{},
		&SubVariant{},
		&StockTransaction{},
	)

	return db, nil
}
