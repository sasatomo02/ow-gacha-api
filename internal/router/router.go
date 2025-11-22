package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"ow-gacha-api/internal/api"
	// "ow-gacha-api/internal/service"
	// "ow-gacha-api/internal/router"
)

func InitRouter(r *gin.Engine, gachaHandler *api.GachaHandler) {

	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type"}

	r.Use(cors.New(config))

	r.GET("/ping", gachaHandler.Ping)

	GRapi := r.Group("/api")
	{
		GRapi.GET("/gacha", gachaHandler.PlayGacha)
		GRapi.GET("/gachaChara", gachaHandler.PlayGachaWithChara)
	}
}
