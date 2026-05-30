package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model          // ID, CreatedAt, UpdatedAt, DeletedAt
	Name        string  `json:"name" gorm:"type:varchar(255);not null"`
	Description string  `json:"description" gorm:"type:text"`
	Price       float64 `json:"price" gorm:"type:decimal(10,2);not null"`
	Stock       int     `json:"stock" gorm:"default:0"`
	Category    string  `json:"category" gorm:"type:varchar(100)"`
	IsActive    bool    `json:"is_active" gorm:"default:true"`
}
