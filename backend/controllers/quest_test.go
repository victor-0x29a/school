package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/serializers"
	"github.com/victor-0x29a/school/testutils"
)

func TestMustCreatePlainQuest(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         false,
		Question:            "Oq um pato fala?",
		Result:              "qua",
		Options:             make([]string, 0),
		CorrectOptionsIndex: make([]int, 0),
		Files:               make([]string, 0),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustCreateOptionQuest(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable: true,
		Question:    "Oq um pato fala?",
		Result:      "",
		Options: []string{
			"qua",
			"piu",
		},
		CorrectOptionsIndex: []int{
			0,
		},
		Files: make([]string, 0),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustRejectWhenHaventOptions(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         true,
		Question:            "Oq um pato fala?",
		Result:              "",
		Options:             make([]string, 0),
		CorrectOptionsIndex: make([]int, 0),
		Files:               make([]string, 0),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Equal(t, response.Errors[0], "options cannot be empty for checkable quests")
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestMustRejectWhenHaventResultOptions(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         true,
		Question:            "Oq um pato fala?",
		Result:              "",
		Options:             append(make([]string, 0), "piu"),
		CorrectOptionsIndex: make([]int, 0),
		Files:               make([]string, 0),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Equal(t, response.Errors[0], "correct options index cannot be empty for checkable quests")
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestMustAcceptImagesIntoFiles(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         false,
		Question:            "Oq um pato fala?",
		Result:              "Qua",
		Options:             make([]string, 0),
		CorrectOptionsIndex: make([]int, 0),
		Files:               append(make([]string, 0), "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"),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustRejectCommonFile(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         false,
		Question:            "Oq um pato fala?",
		Result:              "Qua",
		Options:             make([]string, 0),
		CorrectOptionsIndex: make([]int, 0),
		Files:               append(make([]string, 0), "cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk"),
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Equal(t, response.Errors[0], "failed to decode image: 0")

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestMustRejectManyFiles(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	creationData := dtos.CreateQuestRequest{
		IsCheckable:         false,
		Question:            "Oq um pato fala?",
		Result:              "Qua",
		Options:             make([]string, 0),
		CorrectOptionsIndex: make([]int, 0),
		Files: []string{
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
			"cwphc2Rhc2Rhc2RhcyBhc2Rhc2QgYXNkYXNkYXNkc2FkYXMKYXNkYXNkYXNkYXNhc2QKYXNk",
		},
	}

	body, _ := json.Marshal(creationData)
	req, _ := http.NewRequest("POST", "/quests/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Equal(t, response.Errors[0], "Key: 'CreateQuestRequest.Files' Error:Field validation for 'Files' failed on the 'maxsize' tag")

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}
