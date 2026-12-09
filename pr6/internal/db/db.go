package db

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/69x420/mirea-magister-sem1-tip/pr6/internal/models"
)

const DefaultDSN = "file:pz6_gorm.db?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=1"

var pathRe = regexp.MustCompile(`[^\s"']*/([^/\s"']+\.go:\d+)`)

// stripPathWriter убирает абсолютный путь к исходнику из сообщений GORM,
// оставляя только имя файла и строку (handlers.go:38).
type stripPathWriter struct {
	*log.Logger
}

func (w stripPathWriter) Printf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	w.Logger.Print(pathRe.ReplaceAllString(msg, "$1"))
}

func Connect() *gorm.DB {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = DefaultDSN
	}

	d, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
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
	if err != nil {
		log.Fatal("connect db: ", err)
	}

	sqlDB, err := d.DB()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Connected to SQLite via GORM")
	return d
}

func Migrate(d *gorm.DB) error {
	if err := d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); err != nil {
		return err
	}
	log.Println("AutoMigrate is done")
	return nil
}
