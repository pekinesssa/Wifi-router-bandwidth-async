package domain

import (
	"database/sql"
	"gorm.io/gorm"
)

type BandwidthEstimate struct {
	gorm.Model	`swaggerignore:"true"`
	Status string `gorm:"type:varchar(255);not null;default:'draft'"`
	CreatorID uint `gorm:"not null"`
	Address string `gorm:"type:varchar(255)"`
	TotalBandwidth float64 `gorm:"column:total_bandwidth"`
	ModeratorID sql.NullInt64	`swaggerignore:"true"`

	Moderator User `gorm:"foreignKey:ModeratorID" swaggerignore:"true"`
	Creator User `gorm:"foreignKey:CreatorID" swaggerignore:"true"`
	Bandwidthconnections []Bandwidthconnections `gorm:"foreignKey:BandwidthEstimateID" swaggerignore:"true"`
}