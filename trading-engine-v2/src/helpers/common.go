package helpers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	dbg "runtime/debug"
	"strings"
	"time"

	"git.verzth.work/go/jumper/v2"
	"github.com/getsentry/sentry-go"
	"github.com/mergermarket/go-pkcs7"
	"gitlab.com/dana-kripto-indonesia/go-sdk/utils"
	"gitlab.com/dana-kripto-indonesia/go-sdk/utils/exception"
	"gorm.io/gorm"
)

func PanicIfError(err error) {
	if err != nil {
		utils.HandleError(exception.InternalServerErrorException(err.Error(), "PanicIfError", "00"))
	}
}

func GetCaller() string {
	pc, filename, line, _ := runtime.Caller(1)
	//stk := dbg.Stack()
	//return fmt.Sprintf("%s (%d) - %s\n%s", filename, line, runtime.FuncForPC(pc).Name(), string(stk))
	return fmt.Sprintf("%s (%d) - %s", filename, line, runtime.FuncForPC(pc).Name())
}

func LogAndCatchPanic() {
	pc, filename, line, _ := runtime.Caller(1)
	fn := fmt.Sprintf("%s (%d) - %s", filename, line, runtime.FuncForPC(pc).Name())
	e := recover()
	if e != nil {
		_ = SendSentry(SentryMessage{
			Level: sentry.LevelFatal,
			Err:   e.(error),
		})
		fmt.Printf("Recovered in %s: %v\n%s\n", fn, e, string(dbg.Stack()))
		//clog.SendclogRPC(clog.ClogRPC{
		//	Event:   constant.ClogEventError,
		//	Level:   clog.ERROR,
		//	Title:   fn,
		//	Message: fmt.Sprint(e),
		//	Fields: []clog.ClogFieldRPC{
		//		{Key: "Stack", Value: string(dbg.Stack())},
		//	},
		//})
	}
}

func LogAndRethrowPanic() {
	pc, filename, line, _ := runtime.Caller(1)
	fn := fmt.Sprintf("%s (%d) - %s", filename, line, runtime.FuncForPC(pc).Name())
	e := recover()
	if e != nil {
		fmt.Printf("Recovered in %s: %v\n%s\n", fn, e, string(dbg.Stack()))
		//clog.SendclogRPC(clog.ClogRPC{
		//	Event:   constant.ClogEventError,
		//	Level:   clog.ERROR,
		//	Title:   fn,
		//	Message: fmt.Sprint(e),
		//	Fields: []clog.ClogFieldRPC{
		//		{Key: "Stack", Value: string(dbg.Stack())},
		//	},
		//})
		panic(e)
	}
}

func LogAndRecoverHttpPanic(w http.ResponseWriter) {
	_, filename, _, _ := runtime.Caller(1)
	err := recover()
	if err != nil {
		fmt.Printf("Recovered in %s: %v\n%s\n", filename, err, string(dbg.Stack()))
		//clog.SendclogRPC(clog.ClogRPC{
		//	Event:   constant.ClogEventError,
		//	Level:   clog.ERROR,
		//	Title:   fmt.Sprintf("%s (%d) - %s", filename, line, runtime.FuncForPC(pc).Name()),
		//	Message: fmt.Sprint(err),
		//	Fields: []clog.ClogFieldRPC{
		//		{Key: "Stack", Value: string(dbg.Stack())},
		//	},
		//})
		_ = jumper.PlugResponse(w).ReplyCustom(http.StatusOK, NewResponse(0, "SRVERR", "internal server error", err))
	}
}

func CommitOrRollback(db *gorm.DB) {
	errR := recover()
	if errR != nil {
		err := db.Rollback().Error
		PanicIfError(err)
		panic(errR)
	} else {
		err := db.Commit().Error
		PanicIfError(err)
	}
}

func DayGoToMysql(daygo int) int {
	daygo--
	if daygo == -1 {
		return 6
	} else {
		return daygo
	}
}

func DayMysqlToGo(daymysql int) int {
	daymysql++
	if daymysql == 7 {
		return 0
	} else {
		return daymysql
	}
}

func GetHost(r *http.Request) string {
	IPAddress := r.Header.Get("X-Real-Ip")
	if IPAddress == "" {
		IPAddress = r.Header.Get("X-Forwarded-For")
	}
	if IPAddress == "" {
		IPAddress = r.RemoteAddr
	}

	cs := strings.Split(IPAddress, ":")
	return cs[0]
}

func GetPort(r *http.Request) string {
	IPAddress := r.Header.Get("X-Real-Ip")
	if IPAddress == "" {
		IPAddress = r.Header.Get("X-Forwarded-For")
	}
	if IPAddress == "" {
		IPAddress = r.RemoteAddr
	}

	cs := strings.Split(r.RemoteAddr, ":")

	if len(cs) == 2 {
		return cs[1]
	} else {
		return ""
	}
}

// EncryptAES256CBC Encrypt encrypts plain text string into cipher text string
func EncryptAES256CBC(aesKey, unencrypted string) (string, error) {
	key := []byte(aesKey)
	plainText := []byte(unencrypted)
	plainText, err := pkcs7.Pad(plainText, aes.BlockSize)
	if err != nil {
		return "", fmt.Errorf(`plainText: "%s" has error`, plainText)
	}
	if len(plainText)%aes.BlockSize != 0 {
		err := fmt.Errorf(`plainText: "%s" has the wrong block size`, plainText)
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	cipherText := make([]byte, aes.BlockSize+len(plainText))
	iv := cipherText[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(cipherText[aes.BlockSize:], plainText)

	return fmt.Sprintf("%x", cipherText), nil
}

// DecryptAES256CBC Decrypt decrypts cipher text string into plain text string
func DecryptAES256CBC(aesKey string, encrypted string) (string, error) {
	key := []byte(aesKey)
	cipherText, _ := hex.DecodeString(encrypted)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	if len(cipherText) < aes.BlockSize {
		err = errors.New("cipherText too short")
		return "", err
	}
	iv := cipherText[:aes.BlockSize]
	cipherText = cipherText[aes.BlockSize:]
	if len(cipherText)%aes.BlockSize != 0 {
		err = errors.New("cipherText is not a multiple of the block size")
		return "", err
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherText, cipherText)

	cipherText, _ = pkcs7.Unpad(cipherText, aes.BlockSize)
	return fmt.Sprintf("%s", cipherText), nil
}

func ToJumperJSON(data interface{}) jumper.JSON {
	js, _ := json.Marshal(data)
	j := jumper.JSON{}
	_ = j.Scan(js)
	return j
}

func SplitText(text string, chunkSize int) []string {
	var chunks []string

	for len(text) > chunkSize {
		chunks = append(chunks, text[:chunkSize])
		text = text[chunkSize:]
	}

	chunks = append(chunks, text)

	return chunks
}

func RFC1123Z(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC1123Z)
}

func RFC3339(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

func ParseStringToRFC3339(t string) (*time.Time, error) {
	if t == "" {
		return nil, errors.New("no time specified")
	}
	tm, err := time.Parse(time.RFC3339, t)
	if err != nil {
		tm, err = time.Parse("2006-01-02T15:04:05.000Z07:00", t) // RFC3339Mili
		if err != nil {
			tm, err = time.Parse(time.RFC3339Nano, t)
			if err != nil {
				return nil, errors.New("use RFC3339 format string for datetime")
			}
		}
	}
	return &tm, nil
}

func MustParseStringToRFC3339(t string) *time.Time {
	tm, _ := ParseStringToRFC3339(t)
	return tm
}

func SliceUintTo64(xs []uint) []uint64 {
	ys := make([]uint64, len(xs))
	for i, x := range xs {
		ys[i] = uint64(x)
	}
	return ys
}

func Slice64ToUint(xs []uint64) []uint {
	ys := make([]uint, len(xs))
	for i, x := range xs {
		ys[i] = uint(x)
	}
	return ys
}

func MarshalToString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ellipsisFunc is a function type for Centering, Starting and Ending
type ellipsisFunc func(string, int) string

// EllipsisCenter ellipsis a long string s -> "front...end"
func EllipsisCenter(s string, n int) string {
	if n <= 3 {
		return "..."
	}

	if len(s) <= n {
		return s
	}

	n -= 3
	h := n / 2

	var sb strings.Builder
	sb.WriteString(cutString(s, h, cutLeftToRight))
	sb.WriteString("...")
	sb.WriteString(cutString(s, h, cutRightToLeft))

	return sb.String()
}

const utf8CharMaxSize = 4

type cutDirection bool

const (
	cutLeftToRight cutDirection = true
	cutRightToLeft cutDirection = false
)

// cutString cuts a string s into a string of n utf-8 runes.
func cutString(s string, n int, leftToRight cutDirection) string {
	if n <= 0 {
		return ""
	}

	if n >= len(s) {
		return s
	}

	maxLen := n * utf8CharMaxSize
	if maxLen >= len(s) {
		maxLen = len(s)
	}

	var runes []rune
	if leftToRight {
		runes = []rune(s[:maxLen])
		if len(runes) > n {
			runes = runes[:n]
		}
	} else {
		runes = []rune(s[len(s)-maxLen:])
		if len(runes) > n {
			runes = runes[len(runes)-n:]
		}
	}

	return string(runes)
}

// EllipsisStarting ellipsis a long string s -> "...end"
func EllipsisStarting(s string, n int) string {
	if n <= 3 {
		return "..."
	}

	if len(s) <= n {
		return s
	}

	n -= 3

	var sb strings.Builder
	sb.WriteString("...")
	sb.WriteString(cutString(s, n, cutRightToLeft))

	return sb.String()
}

// EllipsisEnding ellipsis a long string s -> "front..."
func EllipsisEnding(s string, n int) string {
	if n <= 3 {
		return "..."
	}

	if len(s) <= n {
		return s
	}

	n -= 3

	var sb strings.Builder
	sb.WriteString(cutString(s, n, cutLeftToRight))
	sb.WriteString("...")

	return sb.String()
}

// noEllipsis returns the string s, without ellipsis.
// It is used for benchmarking.
func noEllipsis(s string, n int) string {
	return s
}
