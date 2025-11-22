package api

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"ow-gacha-api/internal/service"
)

type GachaHandler struct {
	gachaService service.GachaService
	utilService  *service.UtilService
}

func NewGachaHandler(gs service.GachaService, us *service.UtilService) *GachaHandler {
	return &GachaHandler{
		gachaService: gs,
		utilService:  us,
	}
}

func (h *GachaHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong!",
	})
}

// ロールのみ
func (h *GachaHandler) PlayGacha(c *gin.Context) {
	name := c.QueryArray("name")

	results, err := h.gachaService.GenerateTeam(name)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	c.JSON(http.StatusOK, results)
}

// キャラも
func (h *GachaHandler) PlayGachaWithChara(c *gin.Context) {
	name := c.QueryArray("name")

	results, err := h.gachaService.GenerateTeam(name)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	c.JSON(http.StatusOK, results)
}
