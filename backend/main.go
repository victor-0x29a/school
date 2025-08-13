package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	ginratelimit "github.com/ljahier/gin-ratelimit"
	"github.com/victor-0x29a/school/config"
	"github.com/victor-0x29a/school/controllers"
	"github.com/victor-0x29a/school/database"
	"github.com/victor-0x29a/school/middlewares"
	"github.com/victor-0x29a/school/repositories"
	"github.com/victor-0x29a/school/services"
	"github.com/victor-0x29a/school/validators"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	return router
}

func main() {
	config.Init()
	validators.Init()
	conn, err := database.Connect()

	if err != nil {
		panic(err)
	}

	err = conn.Ping()

	if err != nil {
		panic(err)
	} else {
		fmt.Printf("\nConnection openned\n")
	}

	router := SetupRouter()

	{
		questController := controllers.QuestController{
			Service: services.QuestService{
				Repository: repositories.QuestRepository{
					Db: conn,
				},
			},
		}

		quests := router.Group("/quests")

		quests.POST("/create", middlewares.AuthByRole("admin"), questController.CreateQuest)

		quests.GET("/attachment", middlewares.AuthByRole("student"), questController.GetQuestFile)

		quests.GET("/show", middlewares.AuthByRole("student"), questController.ShowQuest)
	}

	{
		schoolSubjectController := controllers.SchoolSubjectController{
			Service: services.SchoolSubjectService{
				Repository: repositories.SchoolSubjectRepository{
					Db: conn,
				},
			},
		}

		schoolSubjects := router.Group("/school-subjects")

		schoolSubjects.POST("/create", middlewares.AuthByRole("admin"), schoolSubjectController.CreateSchoolSubject)
		schoolSubjects.GET("/list", schoolSubjectController.ListSchoolSubjects)
	}

	{
		testController := controllers.TestController{
			Service: services.TestService{
				Repository: repositories.TestRepository{
					Db: conn,
				},
				ServiceSchoolSubject: services.SchoolSubjectService{
					Repository: repositories.SchoolSubjectRepository{
						Db: conn,
					},
				},
			},
		}

		tests := router.Group("/tests")

		tests.POST("/create", middlewares.AuthByRole("admin"), testController.CreateTest)
	}

	{
		usersRepository := repositories.UserRepository{
			Db: conn,
		}
		usersService := services.UserService{
			Repository: usersRepository,
		}
		usersController := controllers.UserController{
			Service: usersService,
		}

		users := router.Group("/users")

		users.POST("/create", usersController.CreateUser)
		users.POST("/login", usersController.Login)
	}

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

		tbCommon := ginratelimit.NewTokenBucket(5, 15*time.Minute)

		common := router.Group("/common")
		common.Use(ginratelimit.RateLimitByIP(tbCommon))

		common.GET("/ping", middlewares.AuthByRole("admin"), commonController.Ping)
	}

	router.Run()
}
