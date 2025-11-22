package service

import (
	"math/rand"
	"strconv"
	"time"
)

type UtilService struct {
	r *rand.Rand
}

func NewUtilService() *UtilService {
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)
	return &UtilService{r: r}
}

func (s *UtilService) StringToInt(number []string) ([]int, error) {
	var intSlice []int
	for _, strVal := range number {
		intVal, err := strconv.Atoi(strVal)
		if err != nil {
			return nil, err
		}
		intSlice = append(intSlice, intVal)
	}
	return intSlice, nil
}

func (s *UtilService) GenerateRumdumNumber(number int) int {
	src := rand.NewSource(time.Now().UnixNano())

	r := rand.New(src)

	return r.Intn(number + 1)

}

func (s *UtilService) GenerateDefaultRoleGacha() ([]int, error) {

	pool := []int{1, 2, 2, 3, 3}

	s.r.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	return pool, nil
}
