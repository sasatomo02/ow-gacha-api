package repository

import (
	"gorm.io/gorm"
	"ow-gacha-api/internal/domain"
)

type HeroRepository struct {
	db *gorm.DB
}

func NewHeroRepository(db *gorm.DB) *HeroRepository {
	return &HeroRepository{db: db}
}

func (r *HeroRepository) FindByID(id int, role string) (*domain.Hero, error) {
	var hero domain.Hero

	result := r.db.Table(role).First(&hero, id)

	// エラーチェック
	if result.Error != nil {
		return nil, result.Error
	}

	return &hero, nil
}

func (r *HeroRepository) FindAll(role string) ([]domain.Hero, error) {
	var heros []domain.Hero

	result := r.db.Table(role).Find(&heros)

	// エラーチェック
	if result.Error != nil {
		return nil, result.Error
	}

	return heros, nil
}
