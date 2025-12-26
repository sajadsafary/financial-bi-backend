package store

import (
	"os"
	"path/filepath"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/sirupsen/logrus"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

type LocalizerHandler struct {
	l   *i18n.Localizer
	lan language.Tag
}

func NewLocalizerHandler(dirPath string, language language.Tag) LocalizerHandler {
	return LocalizerHandler{
		l:   i18n.NewLocalizer(NewLocalizerBundle(dirPath), language.String()),
		lan: language,
	}
}

func NewLocalizerBundle(dirPath string) *i18n.Bundle {
	// bundle needs default language
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	// Load translation files
	dir, err := os.Open(dirPath)
	if err != nil {
		panic(err)
	}
	files, err := dir.Readdir(-1)
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		fPath := filepath.Join(dirPath, file.Name())
		_, err := bundle.LoadMessageFile(fPath)
		if err != nil {
			logrus.Error("Failed to load message file:", err.Error())
		}
	}
	return bundle
}
