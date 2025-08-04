package types

import (
	"database/sql/driver"
	"errors"
	"fmt"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/constant"

	"git.verzth.work/go/crypt"
	"github.com/spf13/viper"
)

type EncryptedAES string

func (t *EncryptedAES) Scan(value any) error {
	if value != nil {
		decrypted, err := crypt.DecryptAES256CBC(viper.GetString(constant.AES_KEY), string(value.([]byte)))
		if err != nil {
			return errors.New(fmt.Sprint("invalid stored key: ", value))
		}
		*t = EncryptedAES(decrypted)
		return err
	} else {
		*t = EncryptedAES("")
		return nil
	}
}

func (t EncryptedAES) Value() (driver.Value, error) {
	encrypted, err := crypt.EncryptAES256CBC(viper.GetString(constant.AES_KEY), string(t))
	if err != nil {
		return nil, errors.New(fmt.Sprint("invalid stored key: ", t))
	}
	return encrypted, nil
}

func (t *EncryptedAES) String() string {
	if t != nil {
		return string(*t)
	} else {
		return ""
	}
}
