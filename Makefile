.PHONY: dev prod build clean logs

# Development with hot reload
dev:
	docker-compose -f docker-compose.dev.yaml up --build

# Production build
prod:
	docker-compose up --build

# Build only (no run)
build:
	docker-compose build

# Build dev only
build-dev:
	docker-compose -f docker-compose.dev.yaml build

# Clean up containers and images
clean:
	docker-compose down
	docker-compose -f docker-compose.dev.yaml down
	docker system prune -f

# View logs
logs:
	docker-compose logs -f

# View dev logs
logs-dev:
	docker-compose -f docker-compose.dev.yaml logs -f

# Stop all services
stop:
	docker-compose down
	docker-compose -f docker-compose.dev.yaml down

# Run locally without Docker
run-local:
	go run cmd/account-service/main.go

# Install air locally for development
install-air:
	go install github.com/cosmtrek/air@latest