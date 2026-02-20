package config

import (
	"log"
	"test11/internal/product/model"
)

func Migrations() {
	if DB == nil {
		log.Fatal("database connect failed.")
	}

	err := DB.AutoMigrate(
		&model.Product{},
	)
	if err != nil {
		log.Fatalf("พัง: %v", err)
	}

	log.Println("migrate success")
}
