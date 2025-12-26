package model

import (
	"log"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"

	"github.com/spf13/viper"
)

// A TypeDatabaseConnector is an abstract value to define the type of database.
// Supported databases are "ConstDatabaseConnectorMysql" and "ConstDatabaseConnectorSqlite".
type TypeDatabaseConnector string

const (
	ConstDatabaseConnectorMysql    TypeDatabaseConnector = "mysql"
	ConstDatabaseConnectorPostgres TypeDatabaseConnector = "postgres"
	ConstDatabaseConnectorSqlite   TypeDatabaseConnector = "sqlite3"
)

// An Env is a struct to hold all the application configurations.
type Env struct {
	TZ string `mapstructure:"tz"`

	Swagger *Swagger `mapstructure:"swagger"`

	Database *Database `mapstructure:"database"`

	// Log specifies configuration for the logger.
	Log *Log `mapstructure:"log"`

	// Server specifies configuration for echo HTTP server.
	Server *Server `mapstructure:"server"`

	Locale *Locale `mapstructure:"locale"`

	// App specifies general configuration that are used across all modules or in main function.
	App *General `mapstructure:"app"`
}

// A Swagger is a struct to hold all the application configurations for setting up swagger documentation.
type Swagger struct {
	UserSwagger *SwaggerInfo `mapstructure:"user"`
}

type SwaggerInfo struct {
	Serve       bool   `mapstructure:"serve"`
	Title       string `mapstructure:"title"`
	Description string `mapstructure:"description"`
	Version     string `mapstructure:"version"`
}

// A Database is a struct to hold all the application configurations
// for setting up database connection with GORM.
type Database struct {
	// Username specifies target database connection username.
	Username string `mapstructure:"username"`

	// Password specifies target database connection password.
	Password string `mapstructure:"password"`

	// Port specifies target database connection port.
	Port string `mapstructure:"port"`

	// Host specifies target database connection host address.
	Host string `mapstructure:"host"`

	// Name specifies target database name.
	Name string `mapstructure:"name"`

	// Connector specifies target database type.
	// Supperted databases: "mysql" and "sqlite3".
	Connector TypeDatabaseConnector `mapstructure:"connector"`

	// for postgres
	SSLMode string `mapstructure:"sslmode"`
}

// A Log is a struct to hold all the application configurations for setting up logger.
type Log struct {
	Level string `mapstructure:"level"`
	Debug bool   `mapstructure:"debug"`
}

// A Server is a struct to hold all the application configurations for setting up echo server.
type Server struct {
	// Host specifies the listen host for the echo HTTP server.
	// Example: 127.0.0.1, 0.0.0.0, ::.
	Host string `mapstructure:"host"`

	// Post specifies the listen port for the echo HTTP server.
	// Example: 80, 443, 8080.
	Port string `mapstructure:"port"`

	// ReadTimeout specifies the maximum duration before timing out read of the API request.
	ReadTimeout time.Duration `mapstructure:"read-timeout"`

	// WriteTimeout specifies the maximum duration before timing out write of the API response.
	WriteTimeout time.Duration `mapstructure:"write-timeout"`

	// Recover specifies wheather to use echo's recover middleware or not.
	Recover bool `mapstructure:"recover"`
}

type Locale struct {
	ErrorDir string `mapstructure:"error-dir"`
}

// A General is a struct to hold all the application general configurations.
type General struct {
	FrontURL     string   `mapstructure:"front-url"`
	ErrorDetails bool     `mapstructure:"error-details"`
	User         *UserApp `mapstructure:"user"`
	//Admin        *AdminApp `mapstructure:"admin"`
}

type UserApp struct {
	Protocol string `mapstructure:"protocol"`
	Host     string `mapstructure:"host"`
	Path     string `mapstructure:"path"`
}

// NewEnv reads configuration using viper from yaml files from configs directory.
//
// If the default config file (config.yaml) doesn't exist it tries to create one
// by copying the sample file.
func NewEnv() *Env {
	defaultEnv := "configs/config.yaml"

	_, err := os.ReadFile(defaultEnv)
	if err != nil {
		defaultEnvTemplate, err := os.ReadFile(defaultEnv + ".sample")
		if err != nil {
			log.Fatal("Unable to find sample file for default configuration: ", err)
		}
		err = os.WriteFile(defaultEnv, defaultEnvTemplate, 0644)
		if err != nil {
			log.Fatal("Unable to write the default configuration file: ", err)
		}
	}

	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs")
	err = viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	viper.AutomaticEnv()
	// from .env file contaions _ and need replace
	for _, key := range viper.AllKeys() {
		envKey := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(key, ".", "_"), "-", "_"))
		err := viper.BindEnv(key, envKey)
		if err != nil {
			log.Fatal("Unable to bind env: ", err)
		}
	}
	err = godotenv.Load(".env")
	if err != nil {
		logrus.Warn(err)
	}

	hooks := mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
		decimalHookFunction,
		mapstructure.StringToTimeHookFunc("2006-01-02T15:04:05"),
	)

	env := Env{}
	err = viper.Unmarshal(&env, viper.DecodeHook(hooks))
	if err != nil {
		log.Fatal("Configs can't be loaded: ", err)
	}

	return &env
}

func decimalHookFunction(f reflect.Type, t reflect.Type, data any) (any, error) {
	if t != reflect.TypeOf(decimal.Decimal{}) {
		return data, nil
	}

	switch f.Kind() {
	case reflect.Int:
		return decimal.NewFromInt(int64(data.(int))), nil
	case reflect.Int64:
		return decimal.NewFromInt(data.(int64)), nil
	case reflect.Float64:
		return decimal.NewFromFloat(data.(float64)), nil
	case reflect.String:
		return decimal.NewFromString(data.(string))
	default:
		return data, nil
	}
}
