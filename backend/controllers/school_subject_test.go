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

func TestCreateSchoolSubject(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese",
	}

	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustRejectMinLengthName(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.CreateSchoolSubjectRequest{
		Name: "Por",
	}

	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body))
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

func TestMustRejectMaxLengthName(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	user := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese Language and Literature for Advanced Studies in Linguistics and Philology Portuguese Language and Literature for Advanced Studies in Linguistics and Philology Portuguese Language and Literature for Advanced Studies in Linguistics and Philology",
	}

	body, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body))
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
