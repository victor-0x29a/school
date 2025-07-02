package testutils

import (
	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/config"
	"github.com/victor-0x29a/school/controllers"
	"github.com/victor-0x29a/school/database"
	"github.com/victor-0x29a/school/repositories"
	"github.com/victor-0x29a/school/services"
)

func SetupRouterTest() *gin.Engine {
	config.Init()
	conn, err := database.Connect()

	if err != nil {
		panic(err)
	}

	router := gin.Default()

	{
		commonRepository := repositories.CommonRepository{
			Db: conn,
		}
		commonService := services.CommonService{
			Repository: commonRepository,
		}
		commonController := controllers.CommonController{
			Service: commonService,
		}

		common := router.Group("/common")
		common.GET("/ping", commonController.Ping)
	}

	return router
}
