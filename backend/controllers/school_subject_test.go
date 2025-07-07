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

	subject := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese",
	}

	body, _ := json.Marshal(subject)
	req, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestMustRejectMinLengthName(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	subject := dtos.CreateSchoolSubjectRequest{
		Name: "Por",
	}

	body, _ := json.Marshal(subject)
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

	subject := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese Language and Literature for Advanced Studies in Linguistics and Philology Portuguese Language and Literature for Advanced Studies in Linguistics and Philology Portuguese Language and Literature for Advanced Studies in Linguistics and Philology",
	}

	body, _ := json.Marshal(subject)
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

func TestMustListSchoolSubjects(t *testing.T) {
	defer testutils.ClearDatabase()
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	req, _ := http.NewRequest("GET", "/school-subjects/list", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []dtos.SchoolSubject
	err := json.Unmarshal(w.Body.Bytes(), &response)

	if err != nil {
		panic(err)
	}

	assert.NotNil(t, response)
	assert.Empty(t, response)

	w2 := httptest.NewRecorder()

	subject := dtos.CreateSchoolSubjectRequest{
		Name: "Portuguese",
	}

	body, _ := json.Marshal(subject)
	req2, _ := http.NewRequest("POST", "/school-subjects/create", bytes.NewBuffer(body))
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
}
