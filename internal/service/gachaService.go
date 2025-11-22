package service

import (
	"errors"
	"log"
	"math/rand"
	"ow-gacha-api/internal/domain"
	"ow-gacha-api/internal/repository"
	"time"
)

var roleIntToName = map[int]string{
	1: "tank",
	2: "dps",
	3: "support",
}

func NewGachaService(util *UtilService, repo *repository.HeroRepository) GachaService {

	//乱数の初期設定
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src) // ★ 'r' を初期化

	log.Println("Loading hero cache from DB...")
	heroPool := make(map[string][]domain.Hero) // ★ 'heroPool' を初期化

	// (GORM (FindAllByRole) を使ってDBからロード)
	tanks, err := repo.FindAll("tank")
	if err == nil {
		heroPool["tank"] = tanks
	}

	dps, err := repo.FindAll("dps")
	if err == nil {
		heroPool["dps"] = dps
	}

	supports, err := repo.FindAll("support")
	if err == nil {
		heroPool["support"] = supports
	}

	log.Printf("Hero cache loaded: %d Tanks, %d DPS, %d Supports\n", len(tanks), len(dps), len(supports))

	return &gachaServiceImpl{
		utilService: util,
		heroRepo:    repo,
		r:           r,
		heroPool:    heroPool,
	}
}

func (s *gachaServiceImpl) GenerateTeam(userName []string) ([]domain.GachaResult, error) {

	var results []domain.GachaResult

	assignedHeroes := make(map[string]struct{})

	role, err := s.utilService.GenerateDefaultRoleGacha()

	if err != nil {
		return nil, err
	}

	for i := 0; i < len(userName); i++ {
		playerName := userName[i]
		playerRole := roleIntToName[role[i]]

		heroList, ok := s.heroPool[playerRole]
		if !ok || len(heroList) == 0 {
			return nil, errors.New("Hero cache is empty for role: " + playerRole)
		}

		var availableHeroes []domain.Hero
		for _, hero := range heroList {
			if _, isAssigned := assignedHeroes[hero.HeroName]; !isAssigned {
				availableHeroes = append(availableHeroes, hero)
			}
		}

		if len(availableHeroes) == 0 {
			return nil, errors.New("Not enough unassigned heroes for role: " + playerRole)
		}

		randomIndex := s.r.Intn(len(availableHeroes))
		randomHero := availableHeroes[randomIndex]

		result := domain.GachaResult{
			PlayerName: playerName,
			Role:       playerRole,
			HeroName:   randomHero.HeroName,
		}
		results = append(results, result)
		assignedHeroes[randomHero.HeroName] = struct{}{}
	}

	return results, nil
}
