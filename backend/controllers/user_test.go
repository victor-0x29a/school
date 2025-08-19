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
		DateBirth: time.Now().UTC().AddDate(-11, 0, 0),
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

func TestMustRejectDuplicatedEmail(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()
	w2 := httptest.NewRecorder()

	user := dtos.User{
		Id:        "",
		Name:      "Victor Cesar",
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

	req2, _ := http.NewRequest("POST", "/users/create", bytes.NewBuffer(body))

	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w2, req2)

	response := serializers.ValidationErrorResponse{}
	_ = json.Unmarshal(w2.Body.Bytes(), &response)

	assert.Equal(t, response.Errors[0], "Failed to create")
	assert.Equal(t, http.StatusUnprocessableEntity, w2.Code)
}

func TestLogin(t *testing.T) {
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

	w2 := httptest.NewRecorder()

	loginData := dtos.LoginRequest{
		Email:    user.Email,
		Password: user.Password,
	}

	body2, _ := json.Marshal(loginData)
	req2, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusNoContent, w2.Code)
	assert.NotEmpty(t, w2.Header().Get("Authorization"))
}

func TestLoginWithWrongPassword(t *testing.T) {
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

	w2 := httptest.NewRecorder()

	loginData := dtos.LoginRequest{
		Email:    user.Email,
		Password: user.Password + "wrong",
	}

	body2, _ := json.Marshal(loginData)
	req2, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusUnprocessableEntity, w2.Code)
}

func TestLoginWithUnexistsUser(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w2 := httptest.NewRecorder()

	loginData := dtos.LoginRequest{
		Email:    "invalid@email.com",
		Password: "wrong124124124124",
	}

	body2, _ := json.Marshal(loginData)
	req2, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusUnprocessableEntity, w2.Code)
}
