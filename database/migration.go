package database

import (
	"github.com/xing-zr/ginskiff/app/models"
	"github.com/xing-zr/ginskiff/internal/db"
	"log"
)

func Migration() {
	err := db.Migrate(db.DB, GetModels()...)
	if err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
}

// GetModels 返回对象map
func GetModels() []any {
	return []any{
		&models.Users{},
	}
}
