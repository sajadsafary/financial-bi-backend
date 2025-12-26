package bootstrap

import (
	"financial-bi/internal/query"
	"financial-bi/pkg/model"
	"time"

	mysql_config "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	postgres "go.elastic.co/apm/module/apmgormv2/v2/driver/postgres"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(e *model.Env) *gorm.DB {
	var dialector gorm.Dialector

	d := e.Database
	switch d.Connector {
	case model.ConstDatabaseConnectorSqlite:
		dialector = sqlite.Open(d.Name + ".sqlite")
	case model.ConstDatabaseConnectorMysql:
		loc, err := time.LoadLocation(e.TZ)
		if err != nil {
			logrus.Errorf("invalid timezone: %s. using UTC instead: %s", e.TZ, err)
			if loc == nil {
				loc = time.UTC
			}
		}
		dialector = mysql.New(mysql.Config{
			DSNConfig: &mysql_config.Config{
				User:                 d.Username,
				Passwd:               d.Password,
				Net:                  "tcp",
				Addr:                 d.Host + ":" + d.Port,
				DBName:               d.Name,
				Params:               map[string]string{"charset": "utf8"},
				Loc:                  loc,
				AllowNativePasswords: true,
				AllowOldPasswords:    true,
				ParseTime:            true,
			},
			DefaultStringSize:         256,
			DisableDatetimePrecision:  true,
			DontSupportRenameIndex:    true,
			DontSupportRenameColumn:   true,
			SkipInitializeWithVersion: false,
		})
	case model.ConstDatabaseConnectorPostgres:
		dsn := "host=" + d.Host + " user=" + d.Username + " password=" + d.Password + " dbname=" + d.Name + " port=" + d.Port + " sslmode=" + d.SSLMode + " TimeZone=" + e.TZ
		dialector = postgres.Open(dsn)
	default:
		logrus.Fatal("invalid database connector type: ", d.Connector)
	}
	newLogger := logger.New(
		logrus.StandardLogger(),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  toGormLevel(logrus.StandardLogger().GetLevel()),
			IgnoreRecordNotFoundError: !e.Log.Debug,
			ParameterizedQueries:      !e.Log.Debug,
			Colorful:                  e.Log.Debug,
		},
	)
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		logrus.Fatal("database connection failed: ", err)
	}
	query.SetDefault(db)

	return db
}

// To gorm level
func toGormLevel(level logrus.Level) logger.LogLevel {
	switch level {
	case logrus.DebugLevel:
		return logger.Info
	case logrus.InfoLevel:
		return logger.Warn
	case logrus.WarnLevel:
		return logger.Warn
	case logrus.ErrorLevel:
		return logger.Error
	}

	return logger.Silent
}
