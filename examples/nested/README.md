nested
===========


```shell
APP_NAME=kumo-production \
APP_HTTP_PORT=9090 \
APP_HTTP_TLS_ENABLED=true \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_USERNAME=production \
APP_DATABASE_PASSWORD=production-secret \
APP_DATABASE_POOL_MAX_OPEN=100 \
APP_REDIS_HOST=192.168.1.20 \
APP_REDIS_PORT=6380 \
APP_LOGGER_LEVEL=debug \
APP_LOGGER_OUTPUT_PATH=/data/logs/app.log \
go run ./examples/nested
```

```text
Nested configuration (YAML + ENV)
----------------------------------
Application: kumo-production

HTTP Server:
  Address:      0.0.0.0:9090
  Read Timeout: 10s
  TLS Enabled:  true
  TLS Cert:     /etc/kumo/server.crt

Database:
  Driver:       postgres
  Address:      192.168.1.10:5432/kumo
  Username:     production
  Password:     ******
  Pool:         max_open=100 max_idle=10

Redis:
  Address:      192.168.1.20:6380
  Database:     0
  Password:     ******

Logger:
  Level:        debug
  Format:       json
  Output:       file (/data/logs/app.log)
```