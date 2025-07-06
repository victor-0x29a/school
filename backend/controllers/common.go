package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/victor-0x29a/school/services"
)

type CommonController struct {
	Service services.CommonService
}

type PingResponse struct {
	TimeElapsed float64 `json:"time_elapsed"`
	HasError    bool    `json:"has_error"`
}

func (controller CommonController) Ping(c *gin.Context) {
	elapsed, err := controller.Service.Ping()

	hasError := false

	if err != nil {
		hasError = true
	}

	c.JSON(200, PingResponse{
		TimeElapsed: elapsed,
		HasError:    hasError,
	})
}
