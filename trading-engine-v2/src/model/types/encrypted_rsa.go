package types

import (
	"database/sql/driver"
	"errors"
	"fmt"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/app"

	"git.verzth.work/go/crypt"
)

type EncryptedRSA string

func (t *EncryptedRSA) Scan(value any) error {
	if value != nil {
		//fmt.Println(app.GetRSAPrivateKey(), value)
		decrypted, err := crypt.DecryptRSAOAEP(app.GetRSAPrivateKey(), string(value.([]byte)))
		if err != nil {
			return nil
		}
		*t = EncryptedRSA(decrypted)
		return err
	} else {
		*t = EncryptedRSA("")
		return nil
	}
}

func (t EncryptedRSA) Value() (driver.Value, error) {
	if t == "" {
		return nil, nil
	}
	encrypted, err := crypt.EncryptRSAOAEP(app.GetRSAPublicKey(), string(t))
	if err != nil {
		return nil, errors.New(fmt.Sprintf("invalid stored key: %s\n%s\n", err, t))
	}
	return encrypted, nil
}

func (t *EncryptedRSA) String() string {
	if t != nil {
		return string(*t)
	} else {
		return ""
	}
}
