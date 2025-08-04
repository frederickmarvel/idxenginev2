package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func init() {
	if !strings.HasSuffix(os.Args[0], ".test") {
		viper.SetConfigFile(".env")
		viper.SetConfigType("dotenv")
		viper.AddConfigPath(".")
		err := viper.ReadInConfig()
		if err != nil {
			fmt.Println("Error reading .env file:", err)
		} else {
			fmt.Println("Loaded .env file:", viper.ConfigFileUsed())
		}

		viper.SetConfigName("config")
		viper.SetConfigType("json")
		viper.AddConfigPath("/config/")
		viper.AddConfigPath(".")
		err = viper.MergeInConfig()
		if err != nil {
			fmt.Println("Error reading config.json file:", err)
		}
	} else {
		viper.SetConfigFile("../.test.env")
		viper.AddConfigPath(".")
		_ = viper.ReadInConfig()
	}

	loadOS()
	readRuntimeEnv()
}

func loadOS() {
	for _, s := range os.Environ() {
		a := strings.Split(s, "=")
		viper.Set(a[0], a[1])
	}
}

func readRuntimeEnv() {
	viper.SetDefault("STATUS_SERVICE", 92)
}
