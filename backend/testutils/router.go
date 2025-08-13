package testutils

import (
	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/config"
	"github.com/victor-0x29a/school/controllers"
	"github.com/victor-0x29a/school/database"
	"github.com/victor-0x29a/school/middlewares"
	"github.com/victor-0x29a/school/repositories"
	"github.com/victor-0x29a/school/services"
	"github.com/victor-0x29a/school/validators"
)

func SetupRouterTest() *gin.Engine {
	config.Init()
	validators.Init()

	conn, err := database.Connect()

	if err != nil {
		panic(err)
	}

	router := gin.Default()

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
		userRepository := repositories.UserRepository{
			Db: conn,
		}
		userService := services.UserService{
			Repository: userRepository,
		}
		userController := controllers.UserController{
			Service: userService,
		}

		users := router.Group("/users")
		users.POST("/create", userController.CreateUser)
		users.POST("/login", userController.Login)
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

		common := router.Group("/common")
		common.GET("/ping", commonController.Ping)
	}

	return router
}
