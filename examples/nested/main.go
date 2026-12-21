// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/kumo-go/kconfig"
	"github.com/kumo-go/kconfig/identity"
)

type ApplicationConfig struct {
	Name       string           `mapstructure:"name"`
	HTTPServer HTTPServerConfig `mapstructure:"http_server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Logger     LoggerConfig     `mapstructure:"logger"`
}

type HTTPServerConfig struct {
	Host        string    `mapstructure:"host"`
	Port        int       `mapstructure:"port"`
	ReadTimeout string    `mapstructure:"read_timeout"`
	TLS         TLSConfig `mapstructure:"tls"`
}

type TLSConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
}

type DatabaseConfig struct {
	Driver      string              `mapstructure:"driver"`
	Host        string              `mapstructure:"host"`
	Port        int                 `mapstructure:"port"`
	Name        string              `mapstructure:"name"`
	Credentials DatabaseCredentials `mapstructure:"credentials"`
	Pool        DatabasePool        `mapstructure:"pool"`
}

type DatabaseCredentials struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type DatabasePool struct {
	MaxOpen int `mapstructure:"max_open"`
	MaxIdle int `mapstructure:"max_idle"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	Database int    `mapstructure:"database"`
}

type LoggerConfig struct {
	Level  string       `mapstructure:"level"`
	Format string       `mapstructure:"format"`
	Output LoggerOutput `mapstructure:"output"`
}

type LoggerOutput struct {
	Type string `mapstructure:"type"`
	Path string `mapstructure:"path"`
}

func main() {
	configPath := "examples/nested/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}

	// Create the configuration manager.
	conf := kconfig.NewConfig("background", "nested")

	// Preload environment variable bindings into Background.
	kconfig.BindEnvOrDie(conf, "app.name", "APP_NAME")

	kconfig.BindEnvOrDie(conf, "app.http_server.host", "APP_HTTP_HOST")
	kconfig.BindEnvOrDie(conf, "app.http_server.port", "APP_HTTP_PORT")
	kconfig.BindEnvOrDie(conf, "app.http_server.tls.enabled", "APP_HTTP_TLS_ENABLED")

	kconfig.BindEnvOrDie(conf, "app.database.host", "APP_DATABASE_HOST")
	kconfig.BindEnvOrDie(conf, "app.database.port", "APP_DATABASE_PORT")
	kconfig.BindEnvOrDie(conf, "app.database.credentials.username", "APP_DATABASE_USERNAME")
	kconfig.BindEnvOrDie(conf, "app.database.credentials.password", "APP_DATABASE_PASSWORD")
	kconfig.BindEnvOrDie(conf, "app.database.pool.max_open", "APP_DATABASE_POOL_MAX_OPEN")

	kconfig.BindEnvOrDie(conf, "app.redis.host", "APP_REDIS_HOST")
	kconfig.BindEnvOrDie(conf, "app.redis.port", "APP_REDIS_PORT")
	kconfig.BindEnvOrDie(conf, "app.redis.password", "APP_REDIS_PASSWORD")

	kconfig.BindEnvOrDie(conf, "app.logger.level", "APP_LOGGER_LEVEL")
	kconfig.BindEnvOrDie(conf, "app.logger.output.path", "APP_LOGGER_OUTPUT_PATH")

	// LoadString inherits the environment settings from Background.
	if st := conf.LoadString(string(content), identity.YamlType); !st.Ok() {
		panic(st)
	}

	// Read the resulting online configuration.
	online := conf.Online()
	if online == nil {
		panic("online configuration is not initialized")
	}

	// Resolve environment values while preserving configuration value types.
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
	fmt.Println("Nested configuration (YAML + ENV)")
	fmt.Println("----------------------------------")
	fmt.Printf("Application: %s\n", app.Name)

	fmt.Println("\nHTTP Server:")
	fmt.Printf("  Address:      %s:%d\n", app.HTTPServer.Host, app.HTTPServer.Port)
	fmt.Printf("  Read Timeout: %s\n", app.HTTPServer.ReadTimeout)
	fmt.Printf("  TLS Enabled:  %t\n", app.HTTPServer.TLS.Enabled)
	fmt.Printf("  TLS Cert:     %s\n", app.HTTPServer.TLS.CertFile)

	fmt.Println("\nDatabase:")
	fmt.Printf("  Driver:       %s\n", app.Database.Driver)
	fmt.Printf("  Address:      %s:%d/%s\n", app.Database.Host, app.Database.Port, app.Database.Name)
	fmt.Printf("  Username:     %s\n", app.Database.Credentials.Username)
	fmt.Printf("  Password:     %s\n", masked(app.Database.Credentials.Password))
	fmt.Printf("  Pool:         max_open=%d max_idle=%d\n", app.Database.Pool.MaxOpen, app.Database.Pool.MaxIdle)

	fmt.Println("\nRedis:")
	fmt.Printf("  Address:      %s:%d\n", app.Redis.Host, app.Redis.Port)
	fmt.Printf("  Database:     %d\n", app.Redis.Database)
	fmt.Printf("  Password:     %s\n", masked(app.Redis.Password))

	fmt.Println("\nLogger:")
	fmt.Printf("  Level:        %s\n", app.Logger.Level)
	fmt.Printf("  Format:       %s\n", app.Logger.Format)
	fmt.Printf("  Output:       %s (%s)\n", app.Logger.Output.Type, app.Logger.Output.Path)
}

func masked(value string) string {
	if value == "" {
		return "<empty>"
	}
	return "******"
}
