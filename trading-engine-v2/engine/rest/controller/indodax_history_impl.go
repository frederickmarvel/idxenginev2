package controller

import (
	"net/http"

	"git.verzth.work/go/jumper/v2"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/constant"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/params"

	"gitlab.com/dana-kripto-indonesia/go-sdk/utils"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/helpers"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/middleware"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/service"
)

type IndodaxControllerImpl struct {
	srv       service.IndodaxService
	validator *utils.CustomValidator
}

func NewIndodaxController(srv service.IndodaxService, validator *utils.CustomValidator) IndodaxController {
	return &IndodaxControllerImpl{
		srv:       srv,
		validator: validator,
	}
}

func (c *IndodaxControllerImpl) combinedHistory(w http.ResponseWriter, r *http.Request) {
	defer helpers.LogAndRecoverHttpPanic(w)

	// Verify authorization
	_, authorized := middleware.GetRestApp(r.Context())
	if !authorized {
		_ = jumper.PlugResponse(w).ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.FAILED, "unauthorized"))
		return
	}

	res := jumper.PlugResponse(w)

	// Extract query parameters
	params := params.CombinedHistoryParams{
		Pair: r.URL.Query().Get("pair"),
	}
	if params.Pair == "" {
		_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.FAILED, "pair parameter is required"))
		return
	}

	if start := r.URL.Query().Get("startDate"); start != "" {
		params.StartDate = &start
	}
	if end := r.URL.Query().Get("endDate"); end != "" {
		params.EndDate = &end
	}

	// Call service to get combined history
	history, err, fErrs := c.srv.CombinedHistory(r.Context(), params)
	if err != nil {
		_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(0, constant.SRVERR, err.Error(), fErrs))
		return
	}

	_ = res.ReplyCustom(http.StatusOK, helpers.NewResponse(1, constant.SUCCESS, "combined history retrieved successfully", history))
}
