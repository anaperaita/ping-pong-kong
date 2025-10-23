# Kong Ping-Pong Learning Project

A hands-on project to learn Kong API Gateway fundamentals through a bidirectional ping-pong service architecture.

## Architecture

```
┌─────────┐      ┌──────┐      ┌─────────┐
│ Ping-1  ├─────►│      ├─────►│ Pong-1  │
│ :9000   │      │      │      │ :8080   │
└────▲────┘      │      │      └────┬────┘
     │           │ Kong │           │
┌────┴────┐      │ :8000│      ┌────▼────┐
│ Ping-2  ├─────►│      ├─────►│ Pong-2  │
│ :9001   │      │      │      │ :8080   │
└────▲────┘      │      │      └────┬────┘
     │           │      │           │
┌────┴────┐      │      │      ┌────▼────┐
│ Ping-3  ├─────►│      ├─────►│ Pong-3  │
│ :9002   │      └──────┘      │ :8080   │
└─────────┘                    └─────────┘
     ▲                              │
     └──────────callback────────────┘
```

## How It Works

1. **Ping clients** send requests with their `client_id` to Kong
2. **Kong** uses a Lua plugin to map `client_id` → `callback_url`
3. **Kong** injects the `callback_url` into the request body
4. **Kong** routes the request to a Pong service
5. **Pong service** receives the request and makes an HTTP callback to the Ping client
6. **Ping client** receives the callback and logs the round-trip

## What You'll Learn

- ✅ Kong routing and service configuration
- ✅ Kong plugins (pre-function with Lua)
- ✅ Token-like identification patterns (client_id mapping)
- ✅ Webhook/callback patterns
- ✅ Async request-response architecture
- ✅ Podman Kube (Kubernetes YAML)
- ✅ Multi-service container orchestration

## Prerequisites

- Podman installed
- Go 1.21+ (for local development)
- Make

## Quick Start

```bash
# Start everything (like docker-compose up)
make all

# Watch the ping-pong action
make logs-ping

# See pong service logs
make logs-pong

# See Kong logs
make logs-kong

# Stop everything
make down
```

## Manual Steps

```bash
# 1. Build images
make build-images

# 2. Start Kong
make run-kong

# 3. Start pong services
make run-pong

# 4. Start ping clients
make run-ping

# 5. Stop everything
make down
```

## Project Structure

```
kong-test/
├── Makefile                    # Build and run commands
├── README.md                   # This file
├── ping-service/
│   ├── main.go                 # Ping client (HTTP server + client)
│   ├── go.mod
│   └── Dockerfile
├── pong-service/
│   ├── main.go                 # Pong service (HTTP server + callback)
│   ├── go.mod
│   └── Dockerfile
├── kong-config/
│   └── kong.yml                # Kong declarative config with Lua plugin
└── kube/
    ├── kong.yaml               # Kong pod definition
    ├── pong-services.yaml      # 3 pong service containers
    └── ping-clients.yaml       # 3 ping client containers
```

## Kong Configuration Highlights

### Client ID → Callback URL Mapping

Kong uses a Lua pre-function plugin to map client IDs to callback URLs:

```lua
local callback_map = {
  ["ping-1"] = "http://ping-1:9000/callback",
  ["ping-2"] = "http://ping-2:9001/callback",
  ["ping-3"] = "http://ping-3:9002/callback"
}
```

This simulates production patterns like:
- JWT token claims
- API key metadata
- OAuth client registration

### Routes

- `/pong1` → pong-service-1 (Message: "PONG from Service 1!")
- `/pong2` → pong-service-2 (Message: "PONG from Service 2!")
- `/pong3` → pong-service-3 (Message: "PONG from Service 3!")

## Customization

### Change ping intervals

Edit `kube/ping-clients.yaml`:
```yaml
args:
- "--interval=10s"  # Change from default
```

### Change pong messages

Edit `kube/pong-services.yaml`:
```yaml
env:
- name: PONG_MESSAGE
  value: "Your custom message!"
```

### Add more clients

1. Add new client mapping in `kong-config/kong.yml`:
```lua
["ping-4"] = "http://ping-4:9003/callback"
```

2. Add new container in `kube/ping-clients.yaml`:
```yaml
- name: ping-4
  image: localhost/ping-service:latest
  args:
  - "--id=ping-4"
  - "--port=9003"
```

## Troubleshooting

### Check if pods are running
```bash
podman pod ps
podman ps -a
```

### Check Kong configuration
```bash
curl http://localhost:8001/services
curl http://localhost:8001/routes
```

### Test Kong directly
```bash
curl -X POST http://localhost:8000/pong1 \
  -H "Content-Type: application/json" \
  -d '{"ping_uuid":"test-123","message":"ping","client_id":"ping-1"}'
```

### View logs
```bash
# Individual container logs
podman logs kong-kong
podman logs pong-services-pong-1
podman logs ping-clients-ping-1

# Follow logs
podman logs -f ping-clients-ping-1
```

## Clean Up

```bash
# Stop all services
make down

# Remove images and clean up
make clean
```

## Next Steps

Once you're comfortable with this setup, try:

1. **Add authentication**: Implement Kong's key-auth or JWT plugin
2. **Add rate limiting**: Protect pong services from overload
3. **Add logging**: Use Kong's file-log or http-log plugin
4. **Add circuit breaking**: Use Kong's circuit breaker plugin
5. **Add load balancing**: Create upstreams with multiple pong instances
6. **Add monitoring**: Integrate Prometheus metrics
7. **Test failure scenarios**: Kill pong services and watch Kong retry logic

## Learning Resources

- [Kong Documentation](https://docs.konghq.com/)
- [Kong DB-less Mode](https://docs.konghq.com/gateway/latest/production/deployment-topologies/db-less-and-declarative-config/)
- [Kong Plugins](https://docs.konghq.com/hub/)
- [Podman Kube Play](https://docs.podman.io/en/latest/markdown/podman-kube-play.1.html)
