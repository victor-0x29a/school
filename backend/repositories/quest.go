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
	var id int64
	query := `INSERT INTO quest (is_checkable, question, result, options, correct_options_index, files) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	err := repository.Db.QueryRow(
		query,
		questData.IsCheckable,
		questData.Question,
		questData.Result,
		pq.Array(questData.Options),
		pq.Array(questData.CorrectOptionsIndex),
		pq.Array(questData.Files)).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (repository QuestRepository) GetQuestById(id int64) (*dtos.ShowQuest, error) {
	query := `SELECT id, is_checkable, question, result, options, correct_options_index, COALESCE(cardinality(files), 0) AS files_count  FROM quest WHERE id = $1`
	row := repository.Db.QueryRow(query, id)

	quest := &dtos.ShowQuest{}
	err := row.Scan(&quest.Id, &quest.IsCheckable, &quest.Question, &quest.Result, pq.Array(&quest.Options), pq.Array(&quest.CorrectOptionsIndex), &quest.Files)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return quest, nil
}

func (repository QuestRepository) GetFilesByQuestId(id int64) ([][]byte, error) {
	row := repository.Db.QueryRow("SELECT files FROM quest WHERE id = $1", id)

	var files pq.ByteaArray
	err := row.Scan(&files)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return [][]byte(files), nil
}
