package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"

	"ow-gacha-api/internal/api"
	"ow-gacha-api/internal/repository"
	"ow-gacha-api/internal/router"
	"ow-gacha-api/internal/service"
)

func main() {

	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB接続失敗:", err)
	}
	heroRepo := repository.NewHeroRepository(db)
	utilService := service.NewUtilService()
	gachaService := service.NewGachaService(utilService, heroRepo)
	gachaHandler := api.NewGachaHandler(gachaService, utilService)
	r := gin.Default()
	router.InitRouter(r, gachaHandler)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
