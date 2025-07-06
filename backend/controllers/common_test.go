package controllers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victor-0x29a/school/controllers"
	"github.com/victor-0x29a/school/testutils"
)

func TestPingRoute(t *testing.T) {
	router := testutils.SetupRouterTest()

	w := httptest.NewRecorder()

	req, _ := http.NewRequest("GET", "/common/ping", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	resp := controllers.PingResponse{}

	err := json.Unmarshal(w.Body.Bytes(), &resp)

	if err != nil {
		panic(err)
	}

	assert.Equal(t, false, resp.HasError)
	assert.Positive(t, resp.TimeElapsed)
}
