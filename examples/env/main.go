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

	// Create the configuration manager.
	conf := kconfig.NewConfig("background", "application")

	// Preload environment variable bindings into Background.
	kconfig.BindEnvOrDie(conf, "app.http_server.port", "APP_HTTP_PORT")
	kconfig.BindEnvOrDie(conf, "app.database.host", "APP_DATABASE_HOST")
	kconfig.BindEnvOrDie(conf, "app.database.password", "APP_DATABASE_PASSWORD")
	kconfig.BindEnvOrDie(conf, "app.redis.host", "APP_REDIS_HOST")
	kconfig.BindEnvOrDie(conf, "app.redis.port", "APP_REDIS_PORT")

	// LoadString inherits the environment settings from Background.
	if st := conf.LoadString(string(content), identity.YamlType); !st.Ok() {
		panic(st)
	}

	// Read the resulting online configuration.
	online := conf.Online()
	if online == nil {
		panic("online configuration is not initialized")
	}

	// ConfigHelper resolves environment values and preserves their
	// original configuration value types.
	onlineConfig := online.Clone()
	if onlineConfig == nil {
		panic("failed to clone online configuration")
	}

	helper := &kconfig.ConfigHelper{
		ConfigCore: onlineConfig,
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
