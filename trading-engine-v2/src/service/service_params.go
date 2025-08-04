package service

import (
	"encoding/json"

	"gitlab.com/dana-kripto-indonesia/go-sdk/utils"
)

const (
	Limit                   = 10
	MaxLimit                = 1000
	UnauthorizedApplication = "Unauthorized Application"
	MandatoryMessage        = "%s is mandatory"
)

type Params interface {
	IsMandatoryFilled() bool
	MandatorySchema() string
	MandatoryErrors() []ParamError
}

type Limited interface {
	GetLimit() int
	GetOffset() int
}

type Paginated interface {
	GetPage() int
	GetPerPage() int
}

type ParamError struct {
	Field   string `json:"field" transx:"field"`
	Message string `json:"message" transx:"message"`
}

type ActorCreated struct {
	CreatedBy   string `json:"created_by" validate:"required"`
	CreatedByID string `json:"created_by_id" validate:"required"`
}

type ActorUpdated struct {
	UpdatedBy   string `json:"updated_by" validate:"required"`
	UpdatedByID string `json:"updated_by_id" validate:"required"`
}

func validateMandatory(s any) []ParamError {
	v := utils.NewValidator()
	e := v.Validate.Struct(s)
	if e == nil {
		return nil
	}
	errF := v.GetErrMsgField(e)
	errs := make([]ParamError, 0)
	b, _ := json.Marshal(errF)
	_ = json.Unmarshal(b, &errs)

	return errs
}
