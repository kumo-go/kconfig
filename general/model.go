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

package general

// RemoteDatabase describes a remote database connection.
type RemoteDatabase struct {
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     string `mapstructure:"port" yaml:"port" json:"port"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`
	Database string `mapstructure:"database" yaml:"database" json:"database"`
	Driver   string `mapstructure:"driver" yaml:"driver" json:"driver"`

	Parameters map[string]string `mapstructure:"parameters" yaml:"parameters" json:"parameters"`
	TLS        TLS               `mapstructure:"tls" yaml:"tls" json:"tls"`
	Pool       ConnectionPool    `mapstructure:"pool" yaml:"pool" json:"pool"`
}

// Redis describes a Redis connection.
type Redis struct {
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     string `mapstructure:"port" yaml:"port" json:"port"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`
	Database int    `mapstructure:"database" yaml:"database" json:"database"`

	TLS  TLS            `mapstructure:"tls" yaml:"tls" json:"tls"`
	Pool ConnectionPool `mapstructure:"pool" yaml:"pool" json:"pool"`
}

// HTTPClient describes an HTTP client.
type HTTPClient struct {
	BaseURL         string `mapstructure:"base_url" yaml:"base_url" json:"base_url"`
	Timeout         string `mapstructure:"timeout" yaml:"timeout" json:"timeout"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns" yaml:"max_idle_conns" json:"max_idle_conns"`
	MaxConnsPerHost int    `mapstructure:"max_conns_per_host" yaml:"max_conns_per_host" json:"max_conns_per_host"`
	IdleConnTimeout string `mapstructure:"idle_conn_timeout" yaml:"idle_conn_timeout" json:"idle_conn_timeout"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}

// HTTPServer describes an HTTP server.
type HTTPServer struct {
	Host              string `mapstructure:"host" yaml:"host" json:"host"`
	Port              string `mapstructure:"port" yaml:"port" json:"port"`
	ReadTimeout       string `mapstructure:"read_timeout" yaml:"read_timeout" json:"read_timeout"`
	ReadHeaderTimeout string `mapstructure:"read_header_timeout" yaml:"read_header_timeout" json:"read_header_timeout"`
	WriteTimeout      string `mapstructure:"write_timeout" yaml:"write_timeout" json:"write_timeout"`
	IdleTimeout       string `mapstructure:"idle_timeout" yaml:"idle_timeout" json:"idle_timeout"`
	MaxHeaderBytes    int    `mapstructure:"max_header_bytes" yaml:"max_header_bytes" json:"max_header_bytes"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}

// TCPServer describes a TCP server.
type TCPServer struct {
	Host string `mapstructure:"host" yaml:"host" json:"host"`
	Port string `mapstructure:"port" yaml:"port" json:"port"`
}

// TLS describes TLS configuration.
type TLS struct {
	Enabled    bool   `mapstructure:"enabled" yaml:"enabled" json:"enabled"`
	CertFile   string `mapstructure:"cert_file" yaml:"cert_file" json:"cert_file"`
	KeyFile    string `mapstructure:"key_file" yaml:"key_file" json:"key_file"`
	CAFile     string `mapstructure:"ca_file" yaml:"ca_file" json:"ca_file"`
	ServerName string `mapstructure:"server_name" yaml:"server_name" json:"server_name"`
	MinVersion string `mapstructure:"min_version" yaml:"min_version" json:"min_version"`
}

// Kafka describes a Kafka connection.
type Kafka struct {
	Brokers  []string `mapstructure:"brokers" yaml:"brokers" json:"brokers"`
	Username string   `mapstructure:"username" yaml:"username" json:"username"`
	Password string   `mapstructure:"password" yaml:"password" json:"password"`
	ClientID string   `mapstructure:"client_id" yaml:"client_id" json:"client_id"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}

// NATS describes a NATS connection.
type NATS struct {
	URLs     []string `mapstructure:"urls" yaml:"urls" json:"urls"`
	Username string   `mapstructure:"username" yaml:"username" json:"username"`
	Password string   `mapstructure:"password" yaml:"password" json:"password"`
	Token    string   `mapstructure:"token" yaml:"token" json:"token"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}

// RabbitMQ describes a RabbitMQ connection.
type RabbitMQ struct {
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     string `mapstructure:"port" yaml:"port" json:"port"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`
	VHost    string `mapstructure:"vhost" yaml:"vhost" json:"vhost"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}

// ObjectStorage describes an S3-compatible object storage.
type ObjectStorage struct {
	Endpoint        string `mapstructure:"endpoint" yaml:"endpoint" json:"endpoint"`
	Region          string `mapstructure:"region" yaml:"region" json:"region"`
	Bucket          string `mapstructure:"bucket" yaml:"bucket" json:"bucket"`
	AccessKeyID     string `mapstructure:"access_key_id" yaml:"access_key_id" json:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key" yaml:"secret_access_key" json:"secret_access_key"`
	SessionToken    string `mapstructure:"session_token" yaml:"session_token" json:"session_token"`
	UseSSL          bool   `mapstructure:"use_ssl" yaml:"use_ssl" json:"use_ssl"`
}

// FileStorage describes filesystem storage.
type FileStorage struct {
	Root        string `mapstructure:"root" yaml:"root" json:"root"`
	Temp        string `mapstructure:"temp" yaml:"temp" json:"temp"`
	Permissions string `mapstructure:"permissions" yaml:"permissions" json:"permissions"`
}

// Logger describes logging configuration.
type Logger struct {
	Level      string `mapstructure:"level" yaml:"level" json:"level"`
	Format     string `mapstructure:"format" yaml:"format" json:"format"`
	Output     string `mapstructure:"output" yaml:"output" json:"output"`
	TimeFormat string `mapstructure:"time_format" yaml:"time_format" json:"time_format"`
}

// Tracing describes distributed tracing configuration.
type Tracing struct {
	Enabled     bool    `mapstructure:"enabled" yaml:"enabled" json:"enabled"`
	Endpoint    string  `mapstructure:"endpoint" yaml:"endpoint" json:"endpoint"`
	ServiceName string  `mapstructure:"service_name" yaml:"service_name" json:"service_name"`
	Environment string  `mapstructure:"environment" yaml:"environment" json:"environment"`
	SampleRatio float64 `mapstructure:"sample_ratio" yaml:"sample_ratio" json:"sample_ratio"`
}

// Retry describes a retry policy.
type Retry struct {
	MaxAttempts  int     `mapstructure:"max_attempts" yaml:"max_attempts" json:"max_attempts"`
	InitialDelay string  `mapstructure:"initial_delay" yaml:"initial_delay" json:"initial_delay"`
	MaxDelay     string  `mapstructure:"max_delay" yaml:"max_delay" json:"max_delay"`
	Multiplier   float64 `mapstructure:"multiplier" yaml:"multiplier" json:"multiplier"`
}

// ConnectionPool describes a generic connection pool.
type ConnectionPool struct {
	MaxOpen     int    `mapstructure:"max_open" yaml:"max_open" json:"max_open"`
	MaxIdle     int    `mapstructure:"max_idle" yaml:"max_idle" json:"max_idle"`
	MaxLifetime string `mapstructure:"max_lifetime" yaml:"max_lifetime" json:"max_lifetime"`
	MaxIdleTime string `mapstructure:"max_idle_time" yaml:"max_idle_time" json:"max_idle_time"`
}

// Listener describes a network listener configuration.
type Listener struct {
	Network string `mapstructure:"network" yaml:"network" json:"network"`
	Address string `mapstructure:"address" yaml:"address" json:"address"`
	Host    string `mapstructure:"host" yaml:"host" json:"host"`
	Port    string `mapstructure:"port" yaml:"port" json:"port"`
	Path    string `mapstructure:"path" yaml:"path" json:"path"`

	TLS TLS `mapstructure:"tls" yaml:"tls" json:"tls"`
}
