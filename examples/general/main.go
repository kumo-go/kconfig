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
	"github.com/kumo-go/kconfig/general"
	"github.com/kumo-go/kconfig/identity"
)

type ApplicationConfig struct {
	Listener      general.Listener       `mapstructure:"listener"`
	HTTPServer    general.HTTPServer     `mapstructure:"http_server"`
	HTTPClient    general.HTTPClient     `mapstructure:"http_client"`
	TCPServer     general.TCPServer      `mapstructure:"tcp_server"`
	Database      general.RemoteDatabase `mapstructure:"database"`
	Redis         general.Redis          `mapstructure:"redis"`
	Kafka         general.Kafka          `mapstructure:"kafka"`
	NATS          general.NATS           `mapstructure:"nats"`
	RabbitMQ      general.RabbitMQ       `mapstructure:"rabbitmq"`
	ObjectStorage general.ObjectStorage  `mapstructure:"object_storage"`
	FileStorage   general.FileStorage    `mapstructure:"file_storage"`
	Logger        general.Logger         `mapstructure:"logger"`
	Tracing       general.Tracing        `mapstructure:"tracing"`
	Retry         general.Retry          `mapstructure:"retry"`
}

func main() {
	configPath := "examples/general/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}

	// Create the configuration manager.
	conf := kconfig.NewManager("background", "application")

	// Load YAML through kconfig.
	if st := conf.LoadString(string(content), identity.YamlType); !st.Ok() {
		panic(st)
	}

	// Read the resulting online configuration.
	online := conf.Online()
	if online == nil {
		panic("online configuration is not initialized")
	}

	// Read the application configuration section.
	raw, st := online.GetRaw("app")
	if !st.Ok() {
		panic(st)
	}

	// Decode into general configuration structures.
	var app ApplicationConfig
	if err := mapstructure.Decode(raw, &app); err != nil {
		panic(err)
	}

	printConfig(app)
}

func printConfig(app ApplicationConfig) {
	fmt.Println("Application configuration")
	fmt.Println("-------------------------")

	fmt.Printf("Listener:      %s %s\n",
		app.Listener.Network,
		app.Listener.Address,
	)

	fmt.Printf("HTTP Server:   %s:%s\n",
		app.HTTPServer.Host,
		app.HTTPServer.Port,
	)

	fmt.Printf("HTTP Client:   %s\n",
		app.HTTPClient.BaseURL,
	)

	fmt.Printf("TCP Server:    %s:%s\n",
		app.TCPServer.Host,
		app.TCPServer.Port,
	)

	fmt.Printf("Database:      %s@%s:%s/%s\n",
		app.Database.Username,
		app.Database.Host,
		app.Database.Port,
		app.Database.Database,
	)

	fmt.Printf("Database Pool: open=%d idle=%d\n",
		app.Database.Pool.MaxOpen,
		app.Database.Pool.MaxIdle,
	)

	fmt.Printf("Redis:         %s:%s db=%d\n",
		app.Redis.Host,
		app.Redis.Port,
		app.Redis.Database,
	)

	fmt.Printf("Kafka:         %v\n", app.Kafka.Brokers)
	fmt.Printf("NATS:          %v\n", app.NATS.URLs)

	fmt.Printf("RabbitMQ:      %s:%s vhost=%s\n",
		app.RabbitMQ.Host,
		app.RabbitMQ.Port,
		app.RabbitMQ.VHost,
	)

	fmt.Printf("ObjectStorage: %s/%s\n",
		app.ObjectStorage.Endpoint,
		app.ObjectStorage.Bucket,
	)

	fmt.Printf("FileStorage:   %s\n", app.FileStorage.Root)

	fmt.Printf("Logger:        %s (%s)\n",
		app.Logger.Level,
		app.Logger.Format,
	)

	fmt.Printf("Tracing:       enabled=%t endpoint=%s\n",
		app.Tracing.Enabled,
		app.Tracing.Endpoint,
	)

	fmt.Printf("Retry:         attempts=%d multiplier=%.1f\n",
		app.Retry.MaxAttempts,
		app.Retry.Multiplier,
	)
}
