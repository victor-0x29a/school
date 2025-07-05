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

func TestCreateUser(t *testing.T) {
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "Victor Gomes",
		Email:     "cartoonbr494@gmail.com",
		Password:  "senha123",
		DateBirth: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		Role:      "student",
	}
	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)
}

// func TestMustRejectMinMaxUsersData(t *testing.T) {
// 	router := testutils.SetupRouterTest()

// 	w := httptest.NewRecorder()

// 	user := dtos.User{
// 		Id:        "",
// 		Name:      "Victor Cesar Vargas Gomes",
// 		Email:     "cartoonbr494@gmail.com",
// 		Password:  "senha123",
// 		DateBirth: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 		Role:      "student",
// 	}
// 	body, _ := json.Marshal(user)
// 	req, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))
// 	req.Header.Set("Content-Type", "application/json")

// 	router.ServeHTTP(w, req)

// 	assert.Equal(t, 422, w.Code)
// }
