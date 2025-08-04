package controller

import (
	"net/http"

	"git.verzth.work/go/jumper/v2"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/constant"

	"gitlab.com/dana-kripto-indonesia/go-sdk/utils"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/helpers"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/middleware"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/service"
)

type TrendIndicatorControllerImpl struct {
	srv       service.TrendIndicatorService
	validator *utils.CustomValidator
}

func NewTrendIndicatorController(srv service.TrendIndicatorService, validator *utils.CustomValidator) TrendIndicatorController {
	return &TrendIndicatorControllerImpl{
		srv:       srv,
		validator: validator,
	}
}

func (c *TrendIndicatorControllerImpl) Update(w http.ResponseWriter, r *http.Request) {
	defer helpers.LogAndRecoverHttpPanic(w)

	// Verify authorization
	_, authorized := middleware.GetRestApp(r.Context())
	if !authorized {
		_ = jumper.PlugResponse(w).ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.FAILED, "unauthorized"))
		return
	}

	res := jumper.PlugResponse(w)

	trendIndicator, err, fErrs := c.srv.Update(r.Context())
	if err != nil {
		_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.SRVERR, err.Error(), fErrs))
		return
	}

	_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(1, constant.SUCCESS, "trend data updated successfully", trendIndicator))
}

// Check retrieves the latest trend indicators
func (c *TrendIndicatorControllerImpl) Check(w http.ResponseWriter, r *http.Request) {
	defer helpers.LogAndRecoverHttpPanic(w)

	// Verify authorization
	_, authorized := middleware.GetRestApp(r.Context())
	if !authorized {
		_ = jumper.PlugResponse(w).ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.FAILED, "unauthorized"))
		return
	}

	res := jumper.PlugResponse(w)

	// Call service to get latest trend indicator
	trendIndicator, err, fErrs := c.srv.GetLatest(r.Context())
	if err != nil {
		_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.SRVERR, err.Error(), fErrs))
		return
	}

	_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(1, constant.SUCCESS, "success get data", trendIndicator))
}
