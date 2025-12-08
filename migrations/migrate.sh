#!/bin/bash

export DATABASE_URL="postgres://postgres:postgres@localhost:5432/josua?sslmode=disable"
migrate -path ./migrations -database "$DATABASE_URL" "$@"