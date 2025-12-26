package bootstrap

import (
	"fmt"
	"runtime"

	"github.com/sirupsen/logrus"
)

// LineHook is a logrus hook to find the location of the log
type LineHook struct{}

func (hook LineHook) Fire(entry *logrus.Entry) error {
	if _, file, line, ok := runtime.Caller(8); ok {
		entry.Data["ErrorLocation"] = fmt.Sprintf("%s:%d", file, line)
	}
	return nil
}

func (hook LineHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// SetupLogrus sets up basic logging
func SetupLogrus(level string) {
	// Add hook for file:line info
	logrus.AddHook(LineHook{})

	// Set formatter
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Set log level
	lv, err := logrus.ParseLevel(level)
	if err != nil {
		logrus.Warnf("invalid log level %s, defaulting to info", level)
		lv = logrus.InfoLevel
	}
	logrus.SetLevel(lv)

	logrus.SetReportCaller(true)
}
