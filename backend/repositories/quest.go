package repositories

import (
	"database/sql"

	"github.com/lib/pq"
	"github.com/victor-0x29a/school/dtos"
)

type QuestRepository struct {
	Db *sql.DB
}

func (repository QuestRepository) CreateQuest(questData *dtos.Quest) (int64, error) {
	query := `INSERT INTO quest (is_checkable, question, result, options, correct_options_index, files) VALUES ($1, $2, $3, $4, $5, $6)`

	op, err := repository.Db.Exec(
		query,
		questData.IsCheckable,
		questData.Question,
		questData.Result,
		pq.Array(questData.Options),
		pq.Array(questData.CorrectOptionsIndex),
		questData.Files)

	if err != nil {
		return 0, err
	}

	id, err := op.LastInsertId()

	if err != nil {
		return 0, err
	}
	return id, nil
}

func (repository QuestRepository) GetQuestById(id int64) (*dtos.Quest, error) {
	query := `SELECT id, is_checkable, question, result, options, correct_options_index, files FROM quest WHERE id = $1`
	row := repository.Db.QueryRow(query, id)

	quest := &dtos.Quest{}
	err := row.Scan(&quest.Id, &quest.IsCheckable, &quest.Question, &quest.Result, pq.Array(&quest.Options), pq.Array(&quest.CorrectOptionsIndex), &quest.Files)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return quest, nil
}
