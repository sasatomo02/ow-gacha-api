package service

import (
	"math/rand"
	"ow-gacha-api/internal/domain"
	"ow-gacha-api/internal/repository"
)

type GachaService interface {
	GenerateTeam(name []string) ([]domain.GachaResult, error)
}

type gachaServiceImpl struct {
	utilService *UtilService
	heroRepo    *repository.HeroRepository
	r           *rand.Rand
	heroPool    map[string][]domain.Hero
}
