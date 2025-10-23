.PHONY: help build-images all up run-kong run-pong run-ping stop-all down clean logs

help:
	@echo "Kong Ping-Pong Project"
	@echo "======================"
	@echo ""
	@echo "Available targets:"
	@echo "  all           - Build images and start all services (like docker-compose up)"
	@echo "  up            - Alias for 'all'"
	@echo "  build-images  - Build Docker images for ping and pong services"
	@echo "  run-kong      - Start Kong gateway"
	@echo "  run-pong      - Start all pong services"
	@echo "  run-ping      - Start all ping clients"
	@echo "  stop-all      - Stop all pods"
	@echo "  down          - Alias for 'stop-all'"
	@echo "  clean         - Remove all pods and images"
	@echo "  logs-kong     - Show Kong logs"
	@echo "  logs-pong     - Show pong services logs"
	@echo "  logs-ping     - Show ping clients logs"
	@echo ""
	@echo "Quick start:"
	@echo "  make all      # Builds and starts everything"
	@echo "  make logs-ping # Watch the action!"
	@echo "  make down     # Stop everything"

all: build-images up
	@echo ""
	@echo "=========================================="
	@echo "All services are running!"
	@echo "=========================================="
	@echo ""
	@echo "Kong Proxy:  http://localhost:8000"
	@echo "Kong Admin:  http://localhost:8001"
	@echo ""
	@echo "Watch the logs with:"
	@echo "  make logs-ping"
	@echo "  make logs-pong"
	@echo "  make logs-kong"
	@echo ""
	@echo "Stop everything with:"
	@echo "  make down"
	@echo ""

up:
	@echo "Starting all services with docker compose..."
	docker compose up -d
	@echo ""

build-images:
	@echo "Building pong service image..."
	cd pong-service && docker build -t localhost/pong-service:latest .
	@echo ""
	@echo "Building ping service image..."
	cd ping-service && docker build -t localhost/ping-service:latest .
	@echo ""
	@echo "✓ Images built successfully!"
	@echo ""

run-kong:
	@echo "Starting Kong gateway..."
	podman kube play kube/kong.yaml
	@echo "✓ Kong started!"
	@sleep 2
	@echo ""

run-pong:
	@echo "Starting pong services..."
	podman kube play kube/pong-services.yaml
	@echo "✓ Pong services started!"
	@sleep 2
	@echo ""

run-ping:
	@echo "Starting ping clients..."
	podman kube play kube/ping-clients.yaml
	@echo "✓ Ping clients started!"
	@echo ""

stop-all:
	@echo "Stopping all services..."
	docker compose down
	@echo "✓ All services stopped!"

down: stop-all

clean: stop-all
	@echo "Removing images..."
	-docker rmi localhost/ping-service:latest 2>/dev/null
	-docker rmi localhost/pong-service:latest 2>/dev/null
	@echo "✓ Cleanup complete!"

logs-kong:
	docker logs -f kong

logs-pong:
	@echo "Pong-1 logs:"
	@echo "============"
	docker logs pong-1 --tail=20
	@echo ""
	@echo "Pong-2 logs:"
	@echo "============"
	docker logs pong-2 --tail=20
	@echo ""
	@echo "Pong-3 logs:"
	@echo "============"
	docker logs pong-3 --tail=20

logs-ping:
	@echo "Ping-1 logs:"
	@echo "============"
	docker logs ping-1 --tail=20
	@echo ""
	@echo "Ping-2 logs:"
	@echo "============"
	docker logs ping-2 --tail=20
	@echo ""
	@echo "Ping-3 logs:"
	@echo "============"
	docker logs ping-3 --tail=20

logs: logs-ping
