package models

import (
	"gorm.io/gorm"
)

type Fly struct {
	gorm.Model

	Name        string `json:"name" gorm:"size:150;not null"`
	Description string `json:"description" gorm:"type:text"`

	Price string `json:"price" gorm:"not null"`

	ImageUrl string `json:"imageUrl" gorm:"not null"`

	CategoryID uint     `json:"categoryId" gorm:"not null"`
	Category   Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	HookSize string `json:"hookSize" gorm:"size:20;not null"`
	Color    string `json:"color" gorm:"size:50;not null"`
	HookType string `json:"hookType" gorm:"size:30;not null"`
}

type GetFliesResponse struct {
	ID       int    `json:"ID"`
	ImageUrl string `json:"imageUrl"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    string `json:"price"`
	HookSize string `json:"hookSize"`
}
