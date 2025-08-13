package routines

import (
	"log"
	"time"

	"github.com/victor-0x29a/school/database"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
	"github.com/victor-0x29a/school/services"
)

func CreateQuest(
	creationPayload *dtos.CreateTest,
) {
	db, _ := database.Connect()

	questService := services.QuestService{
		Repository: repositories.QuestRepository{
			Db: db,
		},
	}

	testRepository := repositories.TestRepository{
		Db: db,
	}
	for _, questId := range creationPayload.Quests {
		quest, err := questService.GetQuestById(questId)

		if err != nil {
			log.Printf("\nfailed to get quest with id %d", questId)
			return
		}

		if quest == nil {
			log.Printf("\nquest with id %d not found", questId)
			return
		}
	}

	creationPayload.CreatedAt = time.Now()

	_, err := testRepository.CreateTest(creationPayload)

	if err != nil {
		log.Printf("Failed to create a test: %v", err)
	}
}
