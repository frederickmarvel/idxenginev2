package helpers

import (
	"fmt"
	dbg "runtime/debug"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/spf13/viper"
)

type SentryMessage struct {
	Level        sentry.Level
	User         *sentry.User
	Fingerprints []string
	Contexts     map[string]sentry.Context
	Tags         map[string]string
	Extras       map[string]interface{}
	Category     string
	Message      string
	Err          error
}

func SendSentry(message SentryMessage) error {
	if viper.GetBool("SENTRY_LOG_LOCAL") {
		fmt.Println(message.Message)
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered in sendSentry", r, string(dbg.Stack()))
		}
	}()

	sentryDSN := viper.GetString("SENTRY_DSN")
	if sentryDSN == "" {
		fmt.Println("SENTRY_DSN is empty")
		return fmt.Errorf("SENTRY_DSN is empty")
	}

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              sentryDSN,
		TracesSampleRate: 1.0,
		AttachStacktrace: true,
	})
	if err != nil {
		fmt.Printf("sentry.Init: %s\n", err)
		return fmt.Errorf("sentry.Init: %s", err)
	}
	defer sentry.Flush(2 * time.Second)
	sentry.WithScope(func(scope *sentry.Scope) {
		if message.Level == sentry.Level("") {
			message.Level = sentry.LevelInfo
		}

		if message.User != nil {
			scope.SetUser(*message.User)
		}

		if message.Fingerprints != nil {
			scope.SetFingerprint(message.Fingerprints)
		}

		if message.Contexts != nil {
			message.Contexts["build"] = sentry.Context{
				"version": viper.GetString("BUILD_VERSION"),
			}
		} else {
			message.Contexts = map[string]sentry.Context{
				"build": {
					"version": viper.GetString("BUILD_VERSION"),
				},
			}
		}
		scope.SetContexts(message.Contexts)

		if message.Tags != nil {
			scope.SetTags(message.Tags)
		}

		if message.Extras != nil {
			scope.SetExtras(message.Extras)
		}

		if message.Category != "" {
			scope.AddBreadcrumb(&sentry.Breadcrumb{
				Category: message.Category,
				Message:  message.Message,
				Level:    message.Level,
			}, 1)
		} else {
			scope.SetLevel(message.Level)
			if message.Message != "" {
				sentry.CaptureMessage(message.Message)
			}
			if message.Err != nil {
				sentry.CaptureException(message.Err)
			}
		}
	})

	return nil
}
