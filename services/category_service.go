package services

import (
	"github.com/Kariqs/fishing-flies-api/models"
	"gorm.io/gorm"
)

type CategoryService struct {
	DB *gorm.DB
}

func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{DB: db}
}

func (s *CategoryService) Create(category *models.Category) error {
	return s.DB.Create(category).Error
}

func (s *CategoryService) GetCategories() ([]models.CategoryResponse, error) {
	var categories []models.Category

	if err := s.DB.Find(&categories).Error; err != nil {
		return nil, err
	}

	res := make([]models.CategoryResponse, len(categories))

	for i, c := range categories {
		res[i] = models.CategoryResponse{
			ID:          c.ID,
			Name:        c.Name,
			Description: c.Description,
		}
	}

	return res, nil
}
