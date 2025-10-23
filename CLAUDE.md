# Kong Ping-Pong Learning Project

## Overview

This project is a hands-on Kong API Gateway learning environment. It demonstrates key Kong concepts through a simple but complete microservices architecture where "ping" clients send requests through Kong to "pong" services, which then make HTTP callbacks back to the ping clients.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  Ping Network                                               │
│                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐            │
│  │ ping-1   │    │ ping-2   │    │ ping-3   │            │
│  │ :9000    │    │ :9001    │    │ :9002    │            │
│  └────┬─────┘    └────┬─────┘    └────┬─────┘            │
│       │               │               │                    │
│       └───────────────┼───────────────┘                    │
│                       │                                    │
└───────────────────────┼────────────────────────────────────┘
                        │
                        ▼
                  ┌──────────┐
                  │   Kong   │  (Bridges both networks)
                  │ :8000    │
                  │ :8001    │
                  └────┬─────┘
                        │
┌───────────────────────┼────────────────────────────────────┐
│  Backend Network      │                                    │
│                       │                                    │
│       ┌───────────────┴──────────────┐                    │
│       │              │               │                    │
│       ▼              ▼               ▼                    │
│  ┌──────────┐   ┌──────────┐   ┌──────────┐             │
│  │ pong-1   │   │ pong-2   │   │ pong-3   │             │
│  │ :8080    │   │ :8080    │   │ :8080    │             │
│  └──────────┘   └──────────┘   └──────────┘             │
│                                                           │
└───────────────────────────────────────────────────────────┘
```

## Key Learning Concepts

### 1. Network Segmentation
- **Backend Network**: Pong services and Kong
- **Ping Network**: Ping clients and Kong
- Kong bridges both networks, allowing controlled access between them

### 2. Kong Routing with Dynamic Paths
Kong routes requests with complex dynamic URL patterns:
- Base routes: `/pong1`, `/pong2`, `/pong3`
- Dynamic segments: `/<word>/<uuid1>/<uuid2>`
- Example full URL: `/pong1/player/d81e6b6c-8d93-4203-a1f0-e4b68c9e3dc8/a22b1b06-09b8-4d15-8ad9-964d183d4df8`

The word can be one of: `player`, `bet`, `start` (randomly chosen)

### 3. Path Stripping
Kong configuration uses `strip_path: true`:
- Request: `POST /pong1/player/uuid1/uuid2`
- Kong strips: `/pong1`
- Forwards to service: `/pong/player/uuid1/uuid2`
- Service URL: `http://pong-1:8080/pong`

### 4. Request Transformation with Lua
Kong uses the `pre-function` plugin to inject callback URLs based on client identity:

```lua
local callback_map = {
  ["ping-1"] = "http://ping-1:9000/callback",
  ["ping-2"] = "http://ping-2:9001/callback",
  ["ping-3"] = "http://ping-3:9002/callback"
}

local body = kong.request.get_body()
if body and body.client_id then
  local callback_url = callback_map[body.client_id]
  if callback_url then
    body.callback_url = callback_url
    kong.service.request.set_body(body)
  end
end
```

This simulates token-based authentication and callback URL resolution in production systems.

### 5. DB-less Mode
Kong runs in database-less mode with declarative configuration (`kong.yml`), making it:
- Easy to version control
- Fast to deploy
- Simple to replicate

### 6. Service Discovery
Services communicate using Docker container names as DNS:
- `http://kong:8000/pong1`
- `http://ping-1:9000/callback`
- `http://pong-1:8080/pong`

## Request Flow

1. **Ping Client** generates random word and UUIDs, sends request to Kong:
   ```
   POST http://kong:8000/pong1/bet/uuid1/uuid2
   Body: {"ping_uuid": "...", "message": "ping", "client_id": "ping-1"}
   ```

2. **Kong** processes the request:
   - Matches route `/pong1`
   - Runs Lua plugin to inject `callback_url` based on `client_id`
   - Strips `/pong1` from path
   - Forwards to service: `http://pong-1:8080/pong/bet/uuid1/uuid2`

3. **Pong Service** receives request:
   - Parses path to extract word and UUIDs
   - Responds immediately with `202 Accepted`
   - Makes async callback to the injected callback URL

4. **Callback to Ping Client**:
   ```
   POST http://ping-1:9000/callback
   Body: {
     "pong_uuid": "...",
     "received_ping": "...",
     "path_word": "bet",
     "path_uuid1": "...",
     "path_uuid2": "...",
     ...
   }
   ```

5. **Ping Client** validates callback:
   - Checks if ping UUID matches pending request
   - Validates word and UUIDs match what was sent
   - Logs success with timing information

## Project Structure

```
kong-test/
├── ping-service/
│   ├── main.go           # Ping client implementation
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── pong-service/
│   ├── main.go           # Pong service implementation
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── kong-config/
│   └── kong.yml          # Kong declarative configuration
├── docker-compose.yml    # Orchestration
├── Makefile             # Build and run commands
└── CLAUDE.md            # This file
```

## Running the Project

### Quick Start
```bash
make all              # Build images and start all services
make logs-ping        # Watch ping client logs
make logs-pong        # Watch pong service logs
make logs-kong        # Watch Kong logs
make down             # Stop everything
```

### Individual Commands
```bash
make build-images     # Build Docker images
make up               # Start services with docker compose
make stop-all         # Stop all services
make clean            # Remove images and containers
```

## Services Configuration

### Ping Clients
- **ping-1**: Port 9000, interval 5s
- **ping-2**: Port 9001, interval 6s
- **ping-3**: Port 9002, interval 7s

Each ping client:
- Round-robins through all three pong routes (`/pong1`, `/pong2`, `/pong3`)
- Randomly selects word: `player`, `bet`, or `start`
- Generates two UUIDs per request
- Validates all components in callback

### Pong Services
- **pong-1**: "PONG from Service 1!"
- **pong-2**: "PONG from Service 2!"
- **pong-3**: "PONG from Service 3!"

Each pong service:
- Parses path to extract word and UUIDs
- Makes async HTTP callback to ping client
- Returns all path components in callback body

### Kong Gateway
- **Proxy Port**: 8000
- **Admin Port**: 8001
- **Mode**: DB-less with declarative config
- **Plugins**: pre-function (Lua)

## Kong Configuration Details

Each pong service has its own Kong service and route:

```yaml
services:
  - name: pong-service-1
    url: http://pong-1:8080/pong
    routes:
      - name: pong-route-1
        paths:
          - /pong1
        methods:
          - POST
        strip_path: true
    plugins:
      - name: pre-function
        config:
          access:
            - |
              -- Lua code to inject callback_url
```

## What You'll Learn

### Kong Concepts
1. **Declarative Configuration**: DB-less mode with `kong.yml`
2. **Routing**: Path-based routing with dynamic segments
3. **Path Manipulation**: Using `strip_path` for URL transformation
4. **Plugins**: Using pre-function plugin for request transformation
5. **Service Discovery**: DNS-based service communication
6. **Load Balancing**: (implicit - each service has dedicated route)

### Microservices Patterns
1. **Async Request-Response**: Immediate response + async callback
2. **Client Identity**: Client ID mapping to callback URLs
3. **Network Segmentation**: Frontend/backend network isolation
4. **Service Mesh Concepts**: Gateway as entry point

### Go Implementation
1. **HTTP Clients & Servers**: Building REST APIs
2. **JSON Marshaling**: Request/response handling
3. **Goroutines**: Async processing
4. **Graceful Shutdown**: Signal handling

## Observability

Watch the logs to see the complete request flow:

```bash
# Terminal 1: Watch ping clients
make logs-ping

# Terminal 2: Watch pong services
make logs-pong

# Terminal 3: Watch Kong
make logs-kong
```

Example ping client log:
```
[ping-1] Sending ping [a4262175] to http://kong:8000/pong1/player/d81e6b6c.../a22b1b06... with word=player, UUIDs=[d81e6b6c, a22b1b06]
[ping-1] ✓ Received callback for ping [a4262175] -> pong [8581032e] from [bee52fa8] (128.84ms) - Message: 'PONG from Service 1!' | word=player, UUIDs=[d81e6b6c, a22b1b06] match=true
```

## Extending the Project

Ideas for further learning:
1. **Authentication**: Add Kong key-auth or JWT plugin
2. **Rate Limiting**: Add rate-limiting plugin
3. **Metrics**: Add Prometheus plugin
4. **Logging**: Configure custom access logs
5. **Request/Response Transformation**: Transform JSON payloads
6. **Load Balancing**: Use upstream targets instead of direct service URLs
7. **Circuit Breaking**: Add health checks and circuit breaker
8. **WebSockets**: Extend to support WebSocket connections

## Troubleshooting

### 404 Errors
- Check Kong routing configuration in `kong-config/kong.yml`
- Verify `strip_path` setting matches service URL structure
- Use `docker logs kong` to see Kong's routing decisions

### Callback Failures
- Check network connectivity between services
- Verify callback URLs in Kong's Lua plugin
- Ensure ping services are listening on correct ports

### Service Not Starting
- Check `docker compose logs <service-name>`
- Verify port conflicts: `docker ps`
- Rebuild images: `make build-images`

## Resources

- [Kong Documentation](https://docs.konghq.com/)
- [Kong DB-less Mode](https://docs.konghq.com/gateway/latest/production/deployment-topologies/db-less-and-declarative-config/)
- [Kong Plugins](https://docs.konghq.com/hub/)
- [Docker Compose Networking](https://docs.docker.com/compose/networking/)
