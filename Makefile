dev-backend:
	cd backend && go run ./cmd/main.go

compose-up:
	docker compose -f ./infra/DockerCompose/docker-compose-dev.yaml up -d

help:
	@echo "Available commands:"
	@echo "  dev-backend    - run the go backend"
	@echo "  compose-up     - run the compose"
# 	@echo "  run            - Run the application"
# 	@echo "  dev            - Run with hot reload"
# 	@echo "  test           - Run tests"
# 	@echo "  test-coverage  - Run tests with coverage"
# 	@echo "  fmt            - Format code"
# 	@echo "  lint           - Lint code"
# 	@echo "  tidy           - Tidy dependencies"
# 	@echo "  clean          - Clean build files"
# 	@echo "  migrate-up     - Run database migrations up"
# 	@echo "  migrate-down   - Run database migrations down"
# 	@echo "  migrate-create - Create new migration (use: make migrate-create name=migration_name)"
# 	@echo "  docker-build   - Build Docker image"
# 	@echo "  docker-run     - Run with Docker Compose"
# 	@echo "  docker-down    - Stop Docker containers"
# 	@echo "  install-tools  - Install development tools"
# 	@echo "  help           - Show this help"
