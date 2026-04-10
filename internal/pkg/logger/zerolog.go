package logger

import (
	"errors"
	"io"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Wrapper struct {
	logger zerolog.Logger
}

var globalLog *Wrapper

// InitGlobalLogger initializes our custom global wrapper.
func InitGlobalLogger(enableJSON bool) {
	var output io.Writer = os.Stdout

	// Set up beautiful console printing if JSON is disabled
	if !enableJSON {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: zerolog.TimeFormatUnix,
		}
	}

	zlog := zerolog.New(output).With().Timestamp().Logger()

	// Replace the internal zerolog log.Logger so other packages use our config
	log.Logger = zlog

	globalLog = &Wrapper{
		logger: zlog,
	}
}

// LogJSON handles specific needs for raw JSON payloads
func LogJSON(msg string, key string, payload []byte) {
	if globalLog != nil {
		globalLog.logger.Info().RawJSON(key, payload).Msg(msg)
	} else {
		log.Info().RawJSON(key, payload).Msg(msg)
	}
}

func Error(msg string) error {
	if globalLog != nil {
		globalLog.logger.Error().Msg(msg)
	} else {
		log.Error().Msg(msg)
	}
	return errors.New(msg)
}

func Info(msg string) {
	if globalLog != nil {
		globalLog.logger.Info().Msg(msg)
	} else {
		log.Info().Msg(msg)
	}
}

func Warn(msg string) {
	if globalLog != nil {
		globalLog.logger.Warn().Msg(msg)
	} else {
		log.Warn().Msg(msg)
	}
}

func Debug(msg string) {
	if globalLog != nil {
		globalLog.logger.Debug().Msg(msg)
	} else {
		log.Debug().Msg(msg)
	}
}

func Fatal(msg string) {
	if globalLog != nil {
		globalLog.logger.Fatal().Msg(msg)
	} else {
		log.Fatal().Msg(msg)
	}
}
