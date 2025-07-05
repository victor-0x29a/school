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
	"github.com/victor-0x29a/school/serializers"
	"github.com/victor-0x29a/school/testutils"
)

func TestCreateUser(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "Victor Gomes",
		Email:     "cartoonbr494@gmail.com",
		Password:  "senha123",
		DateBirth: time.Now().UTC().AddDate(-18, 0, 0),
		Role:      "student",
	}
	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustRejectMaxNameLength(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "Victor Cesar Vargas Gomes Greater",
		Email:     "cartoonbr494@gmail.com",
		Password:  "senha123",
		DateBirth: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		Role:      "student",
	}
	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Contains(t, response.Errors[0], "'Name' failed on the 'maxlength' tag")
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestMustRejectMinNameLength(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "V2",
		Email:     "cartoonbr494@gmail.com",
		Password:  "senha123",
		DateBirth: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		Role:      "student",
	}
	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Contains(t, response.Errors[0], "'Name' failed on the 'minlength' tag")
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestMustRejectMinYear(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "Victor Cesar",
		Email:     "cartoonbr494@gmail.com",
		Password:  "senha123",
		DateBirth: time.Now().UTC().AddDate(-17, 0, 0),
		Role:      "student",
	}
	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	response := serializers.ValidationErrorResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.Contains(t, response.Errors[0], "'DateBirth' failed on the 'minyear' tag")
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}
