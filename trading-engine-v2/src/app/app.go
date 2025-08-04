package app

import (
	_ "gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/config"

	"crypto/rsa"
	"os"
	"reflect"

	"github.com/bwmarrin/snowflake"
	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger
var LoggerEntry *logrus.Entry

var rsaPrivKey *rsa.PrivateKey
var rsaPubKey *rsa.PublicKey

func init() {
	Logger = logrus.New()
	Logger.SetFormatter(&logrus.JSONFormatter{})
	Logger.SetOutput(os.Stdout)
	LoggerEntry = logrus.NewEntry(Logger)

	// encPk := viper.GetString("RSA_PRIVATE_KEY")
	// pk, e := crypt.DecryptAES256CBC(viper.GetString("AES_KEY"), encPk)
	// if e != nil {
	// 	fmt.Printf("Failed to decrypt RSA private key: %v\n", e)
	// }
	// encPub := viper.GetString("RSA_PUBLIC_KEY")
	// pub, e := crypt.DecryptAES256CBC(viper.GetString("AES_KEY"), encPub)
	// if e != nil {
	// 	fmt.Printf("Failed to decrypt RSA public key: %v\n", e)
	// }

	// rsaPrivKey, e = crypt.ParseHexPrivateKeyRSA(pk)
	// if e != nil {
	// 	fmt.Printf("Failed to parse RSA private key: %v\n", e)
	// }
	// rsaPubKey, e = crypt.ParseHexPublicKeyRSA(pub)
	// if e != nil {
	// 	fmt.Printf("Failed to parse RSA public key: %v\n", e)
	// }
}

func GetRSAPrivateKey() *rsa.PrivateKey {
	return rsaPrivKey
}

func GetRSAPublicKey() *rsa.PublicKey {
	return rsaPubKey
}

var snowflakeNodeMap = make(map[reflect.Type]*snowflake.Node)

func RegisterSnowflakeNode(entity any) error {
	m := reflect.TypeOf(entity)
	if _, ok := snowflakeNodeMap[m]; !ok {
		snowflakeNodeMap[m], _ = snowflake.NewNode(1)
	}
	return nil
}

func GetSnowflakeNode(entity any) *snowflake.Node {
	m := reflect.TypeOf(entity)
	if _, ok := snowflakeNodeMap[m]; !ok {
		snowflakeNodeMap[m], _ = snowflake.NewNode(1)
	}
	return snowflakeNodeMap[m]
}
