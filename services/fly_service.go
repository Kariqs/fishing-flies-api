package services

import (
	"github.com/Kariqs/fishing-flies-api/models"
	"gorm.io/gorm"
)

type FlyService struct {
	DB *gorm.DB
}

func NewFlyService(db *gorm.DB) *FlyService {
	return &FlyService{DB: db}
}

func (s *FlyService) CreateFly(fly *models.Fly) error {
	return s.DB.Create(fly).Error
}

func (s *FlyService) GetFlies() ([]models.GetFliesResponse, error) {
	var flies []models.Fly

	if err := s.DB.Preload("Category").Find(&flies).Error; err != nil {
		return nil, err
	}

	res := make([]models.GetFliesResponse, len(flies))

	for i, f := range flies {
		res[i] = models.GetFliesResponse{
			ID:       int(f.ID),
			ImageUrl: f.ImageUrl,
			Name:     f.Name,
			Category: f.Category.Name,
			Price:    f.Price,
			HookSize: f.HookSize,
		}
	}

	return res, nil
}
