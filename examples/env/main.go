package main

import (
	"fmt"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/kumo-go/kconfig"
	"github.com/kumo-go/kconfig/general"
	"github.com/kumo-go/kconfig/identity"
)

type ApplicationConfig struct {
	HTTPServer general.HTTPServer     `mapstructure:"http_server"`
	Database   general.RemoteDatabase `mapstructure:"database"`
	Redis      general.Redis          `mapstructure:"redis"`
	Logger     general.Logger         `mapstructure:"logger"`
}

func main() {
	configPath := "examples/env/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}

	conf := kconfig.NewEngineConfig("application")
	if st := conf.LoadString(string(content), identity.YamlType); !st.Ok() {
		panic(st)
	}

	bindEnv(conf, "app.http_server.port", "APP_HTTP_PORT")
	bindEnv(conf, "app.database.host", "APP_DATABASE_HOST")
	bindEnv(conf, "app.database.password", "APP_DATABASE_PASSWORD")
	bindEnv(conf, "app.redis.host", "APP_REDIS_HOST")
	bindEnv(conf, "app.redis.port", "APP_REDIS_PORT")

	helper := &kconfig.ConfigHelper{
		ConfigCore: conf,
	}

	resolved, st := helper.Resolve("app")
	if !st.Ok() {
		panic(st)
	}

	var app ApplicationConfig
	if err := mapstructure.Decode(resolved, &app); err != nil {
		panic(err)
	}

	printConfig(app)
}

func bindEnv(conf kconfig.ConfigCore, key, envName string) {
	if st := conf.BindEnv(key, envName); !st.Ok() {
		panic(st)
	}
}

func printConfig(app ApplicationConfig) {
	fmt.Println("Application configuration (YAML + ENV)")
	fmt.Println("----------------------------------------")
	fmt.Printf(
		"HTTP Server: %s:%s\n",
		app.HTTPServer.Host,
		app.HTTPServer.Port,
	)
	fmt.Printf(
		"Database:    %s:%s/%s\n",
		app.Database.Host,
		app.Database.Port,
		app.Database.Database,
	)
	fmt.Printf("DB Password: %s\n", masked(app.Database.Password))
	fmt.Printf("Redis:       %s:%s\n", app.Redis.Host, app.Redis.Port)
	fmt.Printf("Logger:      %s (%s)\n", app.Logger.Level, app.Logger.Format)
}

func masked(value string) string {
	if value == "" {
		return "<empty>"
	}
	return "******"
}
