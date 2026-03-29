package routes

import (
	"go-org-api/src/controllers"
	"go-org-api/src/repositories"
	"go-org-api/src/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Menghubungkan semua layer (Dependency Injection sederhana)
	repo := &repositories.MemberRepository{DB: db}
	service := &services.MemberService{Repo: repo}
	controller := &controllers.MemberController{Service: service}

	// Membuat grup URL untuk API
	api := router.Group("/api")
	{
		// Endpoint POST untuk pendaftaran [cite: 7, 8]
		api.POST("/members", controller.Register)
	}
}