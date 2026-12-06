package global

import (
	"time"

	"gorm.io/gorm"
)

type KMA_MODEL struct {
	ID        uint           `gorm:"primarykey" json:"ID"` // Primary key ID
	CreatedAt time.Time      // Creation timestamp
	UpdatedAt time.Time      // Last update timestamp
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft deletion timestamp
}
