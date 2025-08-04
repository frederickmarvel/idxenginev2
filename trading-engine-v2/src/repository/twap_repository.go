package repository

import "gitlab.com/dana-kripto-indonesia/trading-engine-v2/model"

type TWAPRepository interface {
	SaveRequest(request *model.TWAPRequest) error
	GetRequestByID(requestID string) (*model.TWAPRequest, error)
	UpdateRequestStatus(requestID string, status string) error
}
