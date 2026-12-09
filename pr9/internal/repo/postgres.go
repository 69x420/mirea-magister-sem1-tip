package repo

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var pathRe = regexp.MustCompile(`[^\s"']*/([^/\s"']+\.go:\d+)`)

// stripPathWriter убирает абсолютный путь к исходнику из сообщений GORM,
// оставляя только имя файла и строку (postgres.go:24).
type stripPathWriter struct {
	*log.Logger
}

func (w stripPathWriter) Printf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	w.Logger.Print(pathRe.ReplaceAllString(msg, "$1"))
}

// Open открывает соединение с PostgreSQL. TranslateError включён, чтобы ошибки
// уникальности драйвера (SQLSTATE 23505) переводились в gorm.ErrDuplicatedKey.
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger: logger.New(
			stripPathWriter{log.New(os.Stdout, "\r\n", log.LstdFlags)},
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.Warn,
				IgnoreRecordNotFoundError: true,
				Colorful:                  false,
			},
		),
	})
}
