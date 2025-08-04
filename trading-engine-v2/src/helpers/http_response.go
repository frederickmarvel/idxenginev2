package helpers

import (
	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/constant"
)

type Response struct {
	Sid     string `json:"sid"`
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func NewResponse(status int, code string, message string, data ...any) *Response {
	r := &Response{
		Sid: func() string {
			if viper.GetString(constant.SID) == "" {
				return constant.SERVICE_ID
			}
			return viper.GetString(constant.SID)
		}(),
		Status:  status,
		Code:    code,
		Message: message,
	}
	if len(data) > 0 {
		r.Data = data[0]
	}
	return r
}
