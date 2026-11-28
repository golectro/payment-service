package migrations

import (
	"github.com/golectro/payment-service/internal/entity"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(entity.Invoice{})
}
