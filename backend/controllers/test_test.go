package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/testutils"
)

func TestMustCreateTest(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w2 := httptest.NewRecorder()

	subject := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese",
	}

	body2, _ := json.Marshal(subject)
	req2, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusCreated, w2.Code)

	w3 := httptest.NewRecorder()

	req3, _ := http.NewRequest("GET", "/school-subjects/list", nil)

	router.ServeHTTP(w3, req3)

	assert.Equal(t, http.StatusOK, w3.Code)

	var response3 []dtos.SchoolSubject
	err3 := json.Unmarshal(w3.Body.Bytes(), &response3)

	if err3 != nil {
		panic(err3)
	}

	assert.Equal(t, 1, len(response3))
	assert.Equal(t, "Portuguese", response3[0].Name)

	w := httptest.NewRecorder()

	creationData := dtos.CreateTest{
		Title:         "100 comentarios",
		Quests:        []int64{1},
		SchoolSubject: response3[0].Id,
		SchoolYear:    "7 Ano",
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/tests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusProcessing, w.Code)
}

func TestMustRejectWhenUnexistsSchoolSubject(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateTest{
		Title:         "100 comentarios",
		Quests:        []int64{1},
		SchoolSubject: int(time.Now().Unix()),
		SchoolYear:    "7 Ano",
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/tests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	type Response struct {
		Errors []string `json:"errors"`
	}

	var response Response

	unmarshalErr := json.Unmarshal(w.Body.Bytes(), &response)

	if unmarshalErr != nil {
		panic(unmarshalErr)
	}

	assert.Equal(t, response.Errors[0], "school subject not found")
}
