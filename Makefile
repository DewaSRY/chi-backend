
## `dev-backend` run the server
dev-backend:
	cd backend && go run ./cmd/main.go

## `compose-up`  run the needed service
compose-up:
	docker compose -f ./infra/DockerCompose/docker-compose-dev.yaml up -d

help:
	@grep -E '^##' $(MAKEFILE_LIST) | sed -e 's/## //'

