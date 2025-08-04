//go:build wireinject
// +build wireinject

package inject

import (
	"github.com/google/wire"
	"github.com/spf13/viper"
	"gitlab.com/dana-kripto-indonesia/go-sdk/utils"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/engine/rest/controller"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/database"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/dependencies/indodax"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/repository"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/service"
)

func InitializeTrendIndicatorController() (controller.TrendIndicatorController, error) {
	wire.Build(
		controller.NewTrendIndicatorController,
		service.NewTrendIndicatorService,
		repository.NewTrendIndicatorRepository,
		database.GetDB,
		GetValidator,
	)
	return nil, nil
}

func InitializeIndodaxController() (controller.IndodaxController, error) {
	wire.Build(
		controller.NewIndodaxController,
		service.NewIndodaxService,
		GetIndodaxClient,
		GetValidator,
	)
	return nil, nil
}

func GetValidator() *utils.CustomValidator {
	return utils.NewValidator()
}

func GetIndodaxClient() indodax.IndodaxClient {
	apiKey := viper.GetString("INDODAX_API_KEY")
	secretKey := viper.GetString("INDODAX_SECRET_KEY")
	return indodax.NewClient(apiKey, secretKey)
}
