# Product-App

A Go product service with layered architecture, PostgreSQL storage and tests.

## About
A backend sample that separates controller, service and repository layers, with a configuration manager and unit tests that use a fake repository.

## What's inside
- Controller → service → repository layers (`product_controller.go`, `product_service.go`, `product_repository.go`)
- PostgreSQL connection (`common/postgressql`)
- Configuration manager (`configuration_manager.go`)
- Unit tests (`product_service_test.go`, `product_repository_test.go`) with `fake_product_repository.go`

## Tech
- Go
- PostgreSQL (pgx)

## Run it
```bash
go test ./...
go run .
```
A running PostgreSQL instance is needed for the real repository.

---
Part of my work as a Unity / game developer · [Portfolio](https://ozgurboruzanci.github.io) · [GitHub](https://github.com/OzgurBoruzanci) · [LinkedIn](https://www.linkedin.com/in/%C3%B6zg%C3%BCr-boruzanc%C4%B1-188005226/)
