package logging

import (
	"os"
	"strings"

	log "github.com/sirupsen/logrus"
)

// Init configures logrus formatter and level from environment variables.
func Init() {
	setLogFormat()
	setLogLevel()
}

func setLogFormat() {
	format := os.Getenv("LOG_FORMAT")
	if strings.EqualFold(format, "text") {
		log.SetFormatter(&log.TextFormatter{})
	} else {
		log.SetFormatter(&log.JSONFormatter{})
	}
}

func setLogLevel() {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		log.SetLevel(log.InfoLevel)
		return
	}

	parsed, err := log.ParseLevel(strings.ToLower(level))
	if err != nil {
		log.SetLevel(log.InfoLevel)
		log.WithField("level", level).Warn("invalid log level, defaulting to info")
		return
	}
	log.SetLevel(parsed)
}
