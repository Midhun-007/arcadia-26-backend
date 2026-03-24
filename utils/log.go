package utils

import (
	"context"
	"io"
	"os"

	config "github.com/delta/arcadia-backend-v2/config"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Logger *logrus.Logger

type logFieldsKey struct{}

func ContextWithFields(ctx context.Context, fields map[string]interface{}) context.Context {
	existing, _ := ctx.Value(logFieldsKey{}).(map[string]interface{})
	if existing == nil {
		existing = make(map[string]interface{})
	}
	newFields := make(map[string]interface{})
	for k, v := range existing {
		newFields[k] = v
	}
	for k, v := range fields {
		newFields[k] = v
	}
	return context.WithValue(ctx, logFieldsKey{}, newFields)
}

type ContextHook struct{}

func (h *ContextHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *ContextHook) Fire(entry *logrus.Entry) error {
	if entry.Context == nil {
		return nil
	}
	fields, ok := entry.Context.Value(logFieldsKey{}).(map[string]interface{})
	if ok {
		for k, v := range fields {
			if _, exists := entry.Data[k]; !exists {
				entry.Data[k] = v
			}
		}
	}
	return nil
}

func InitLogger() {
	config := config.GetConfig()

	var (
		fileName = config.Log.FileName
		maxSize  = config.Log.MaxSize
		logLevel = config.Log.Level
	)

	if config.Log.FileName == "" {
		fileName = "./log.log"
	}

	if config.Log.MaxSize == 0 {
		maxSize = 50
	}

	if config.Log.Level == "" {
		logLevel = "info"
	}

	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		panic(err)
	}

	var Out io.Writer

	if config.AppEnv == "DEV" {
		Out = io.Writer(os.Stdout)
	} else {
		Out = &lumberjack.Logger{
			Filename:   fileName,
			MaxSize:    maxSize, // in megabytes
			MaxBackups: 3,
		}
	}

	var Formatter logrus.Formatter

	if config.AppEnv == "DEV" {
		Formatter = &logrus.TextFormatter{
			DisableTimestamp: true,
		}
	} else {
		Formatter = &logrus.JSONFormatter{
			// Time stamp in DD-MM-YYYY HH:MM:SS format
			TimestampFormat: "02-01-2006 15:04:05",
		}
	}

	Logger = &logrus.Logger{
		Out:       Out,
		Level:     level,
		Formatter: Formatter,
		Hooks:     make(logrus.LevelHooks),
	}

	// Initialize Discord Hook
	discordHook := NewDiscordHook(
		config.Discord.CriticalWebhookURL,
		config.Discord.ErrorWebhookURL,
		config.Discord.WarningWebhookURL,
		config.AppEnv,
	)
	// Register ContextHook FIRST so fields are added before DiscordHook runs
	Logger.AddHook(&ContextHook{})
	Logger.AddHook(discordHook)

	Logger.Info("Logger started")
}

func GetLogger() *logrus.Logger {
	return Logger
}

func NewLogger(fileName string) *logrus.Logger {
	config := config.GetConfig()
	l := &logrus.Logger{
		Out: &lumberjack.Logger{
			Filename:   fileName,
			MaxSize:    50, // in megabytes
			MaxBackups: 3,
		},
		Level: logrus.InfoLevel,
		Formatter: &logrus.JSONFormatter{
			// Time stamp in DD-MM-YYYY HH:MM:SS format
			TimestampFormat: "02-01-2006 15:04:05",
		},
		Hooks: make(logrus.LevelHooks),
	}

	discordHook := NewDiscordHook(
		config.Discord.CriticalWebhookURL,
		config.Discord.ErrorWebhookURL,
		config.Discord.WarningWebhookURL,
		config.AppEnv,
	)
	// Register ContextHook FIRST so fields are added before DiscordHook runs
	l.AddHook(&ContextHook{})
	l.AddHook(discordHook)

	return l
}

func GetControllerLogger(controller string) *logrus.Entry {
	return Logger.WithFields(logrus.Fields{
		"controller": controller,
	})
}

func GetControllerLoggerWithFields(controller string, fields map[string]interface{}) *logrus.Entry {
	return Logger.WithFields(logrus.Fields{
		"controller": controller,
		"param":      fields,
	})
}

func GetFunctionLogger(function string) *logrus.Entry {
	return Logger.WithFields(logrus.Fields{
		"function": function,
	})
}

func GetFunctionLoggerWithFields(function string, fields map[string]interface{}) *logrus.Entry {
	return Logger.WithFields(logrus.Fields{
		"function": function,
		"param":    fields,
	})
}
