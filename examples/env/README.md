# Env Demo

```shell
APP_HTTP_PORT=9090 \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_PASSWORD=production-secret \
APP_REDIS_HOST=192.168.1.20 \
APP_REDIS_PORT=6380 \
go run ./examples/env
Application configuration (YAML + ENV)
----------------------------------------
HTTP Server: 0.0.0.0:9090
Database:    192.168.1.10:5432/app_db
DB Password: ******
Redis:       192.168.1.20:6380
Logger:      info (json)
```