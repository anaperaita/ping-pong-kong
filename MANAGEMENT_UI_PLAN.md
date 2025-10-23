# Management UI Implementation Plan

## Overview
Create a web-based management UI to dynamically manage callback mappings for the Kong Ping-Pong system without managing containers. All services keep running; we only manage Kong configuration for callback routing.

## Goals
- Manage callback mappings (client_id → callback_url)
- View system status (pong services, ping clients)
- No container lifecycle management
- Simple MVP to start

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                                                         │
│  Management UI (React + TypeScript)                    │
│  - Callback Mappings CRUD Interface                    │
│  - System Status Dashboard                             │
│                                                         │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP (REST API)
                     │
┌────────────────────▼────────────────────────────────────┐
│                                                         │
│  Management Service (Go)                               │
│  - REST API (:3000)                                    │
│  - Kong Admin API Client                               │
│  - Serves React frontend                               │
│                                                         │
└────────────────────┬────────────────────────────────────┘
                     │ Kong Admin API (:8001)
                     │
┌────────────────────▼────────────────────────────────────┐
│                                                         │
│  Kong Gateway (DB Mode)                                │
│  - PostgreSQL backend                                  │
│  - Dynamic configuration updates                        │
│  - Pre-function plugin with callback mappings          │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

## Technology Stack

### Backend
- **Language**: Go
- **Framework**: Standard library (net/http)
- **Port**: 3000
- **Features**:
  - REST API
  - Kong Admin API client
  - Static file serving (React build)

### Frontend
- **Framework**: React 18
- **Language**: TypeScript
- **Build Tool**: Vite
- **Styling**: TBD (CSS/Tailwind - to be decided during UI design)
- **HTTP Client**: Fetch API

### Kong
- **Mode**: Database mode (PostgreSQL)
- **Database**: PostgreSQL 13+
- **Admin API**: Port 8001

## API Specification

### Endpoints

#### 1. Get All Callback Mappings
```
GET /api/callbacks
```

**Response**:
```json
{
  "callbacks": [
    {
      "client_id": "ping-1",
      "callback_url": "http://ping-1:9000/callback"
    },
    {
      "client_id": "ping-2",
      "callback_url": "http://ping-2:9001/callback"
    },
    {
      "client_id": "ping-3",
      "callback_url": "http://ping-3:9002/callback"
    }
  ]
}
```

#### 2. Add New Callback Mapping
```
POST /api/callbacks
Content-Type: application/json
```

**Request**:
```json
{
  "client_id": "ping-4",
  "callback_url": "http://ping-4:9003/callback"
}
```

**Response**:
```json
{
  "success": true,
  "callback": {
    "client_id": "ping-4",
    "callback_url": "http://ping-4:9003/callback"
  }
}
```

**Action**: Immediately updates Kong's pre-function plugin configuration via Admin API

#### 3. Update Callback Mapping
```
PUT /api/callbacks/:client_id
Content-Type: application/json
```

**Request**:
```json
{
  "callback_url": "http://new-ping-1:9000/callback"
}
```

**Response**:
```json
{
  "success": true,
  "callback": {
    "client_id": "ping-1",
    "callback_url": "http://new-ping-1:9000/callback"
  }
}
```

**Action**: Immediately updates Kong's pre-function plugin configuration via Admin API

#### 4. Delete Callback Mapping
```
DELETE /api/callbacks/:client_id
```

**Response**:
```json
{
  "success": true,
  "message": "Callback mapping deleted"
}
```

**Action**: Immediately removes mapping from Kong's pre-function plugin configuration via Admin API

#### 5. Get System Status
```
GET /api/status
```

**Response**:
```json
{
  "pong_services": [
    {
      "name": "pong-service-1",
      "route": "/pong1",
      "url": "http://pong-1:8080/pong"
    },
    {
      "name": "pong-service-2",
      "route": "/pong2",
      "url": "http://pong-2:8080/pong"
    },
    {
      "name": "pong-service-3",
      "route": "/pong3",
      "url": "http://pong-3:8080/pong"
    }
  ],
  "ping_clients": [
    {
      "client_id": "ping-1",
      "callback_url": "http://ping-1:9000/callback"
    },
    {
      "client_id": "ping-2",
      "callback_url": "http://ping-2:9001/callback"
    },
    {
      "client_id": "ping-3",
      "callback_url": "http://ping-3:9002/callback"
    }
  ]
}
```

**Data Source**:
- `pong_services`: Retrieved from Kong Admin API (services + routes)
- `ping_clients`: Retrieved from Kong's pre-function plugin configuration

## Implementation Phases

### Phase 1: Kong Database Mode Migration
**Objective**: Switch Kong from DB-less to DB mode

**Tasks**:
1. Add PostgreSQL service to docker-compose.yml
2. Update Kong configuration for DB mode
3. Migrate existing kong.yml configuration to database
4. Test that existing system still works
5. Verify Kong Admin API is accessible

**Success Criteria**:
- Kong running with PostgreSQL backend
- All existing routes and services working
- Pre-function plugin still active with callback mappings
- Admin API responding at :8001

### Phase 2: Management Service Backend
**Objective**: Create Go service with REST API

**Tasks**:
1. Initialize Go module for management service
2. Implement HTTP server with routes
3. Create Kong Admin API client
4. Implement GET /api/callbacks (read from plugin config)
5. Implement POST /api/callbacks (update plugin config)
6. Implement PUT /api/callbacks/:client_id (update plugin config)
7. Implement DELETE /api/callbacks/:client_id (update plugin config)
8. Implement GET /api/status (read from Kong API)
9. Add CORS middleware for frontend development
10. Add error handling and validation
11. Create Dockerfile for management service
12. Add to docker-compose.yml

**Success Criteria**:
- All API endpoints responding correctly
- Can read current callback mappings from Kong
- Can update Kong plugin configuration via Admin API
- Changes immediately reflected in Kong
- Service running in Docker container

### Phase 3: Frontend Setup
**Objective**: Create React + TypeScript application

**Tasks**:
1. Initialize Vite project with React + TypeScript template
2. Set up project structure:
   ```
   management-ui/
   ├── frontend/
   │   ├── src/
   │   │   ├── components/
   │   │   ├── pages/
   │   │   ├── services/
   │   │   ├── types/
   │   │   ├── App.tsx
   │   │   └── main.tsx
   │   ├── public/
   │   ├── package.json
   │   └── tsconfig.json
   └── backend/
       └── (Go service)
   ```
3. Create TypeScript types for API responses
4. Create API service module (fetch wrapper)
5. Set up React Router for navigation
6. Create basic layout and navigation

**Success Criteria**:
- Vite dev server running
- TypeScript compilation working
- Can make API calls to backend
- Basic routing set up

### Phase 4: UI Design Review
**Objective**: Get approval on UI design before implementation

**Tasks**:
1. Create wireframes/mockups for:
   - Dashboard/Status page
   - Callback Mappings page (list + CRUD forms)
2. Present design options for review
3. Iterate based on feedback

**Success Criteria**:
- UI design approved
- Clear understanding of layout and interactions

### Phase 5: Frontend Implementation
**Objective**: Build React components and pages

**Tasks**:
1. Implement Dashboard/Status page
   - Display pong services table
   - Display ping clients table
2. Implement Callback Mappings page
   - List all callback mappings in table
   - Add new mapping form
   - Edit mapping form (inline or modal)
   - Delete mapping confirmation
3. Add loading states
4. Add error handling and user feedback
5. Add form validation
6. Build production bundle
7. Configure management service to serve static files

**Success Criteria**:
- All CRUD operations working from UI
- User-friendly interface
- Proper error messages
- Production build served by Go backend

### Phase 6: Integration & Testing
**Objective**: End-to-end testing and polish

**Tasks**:
1. Test full workflow:
   - Add new callback mapping
   - Verify it appears in Kong configuration
   - Test that ping/pong system uses new mapping
   - Edit mapping
   - Delete mapping
2. Test error scenarios
3. Update documentation (CLAUDE.md)
4. Add UI usage instructions to README

**Success Criteria**:
- All features working end-to-end
- System stable with UI running
- Documentation updated

## Technical Details

### Kong Admin API Integration

The management service will interact with Kong's Admin API to:

1. **Read Plugin Configuration**:
   ```
   GET http://kong:8001/services/{service}/plugins/{plugin_id}
   ```

2. **Update Plugin Configuration**:
   ```
   PATCH http://kong:8001/services/{service}/plugins/{plugin_id}
   Content-Type: application/json

   {
     "config": {
       "access": ["-- Updated Lua code with new callback_map"]
     }
   }
   ```

3. **List Services and Routes**:
   ```
   GET http://kong:8001/services
   GET http://kong:8001/routes
   ```

### Callback Mapping Storage

Since we need to update the same Lua code across all three pong services, we have two options:

**Option A: Shared Plugin (Recommended)**
- Create a global plugin (not service-specific)
- All services share the same callback map
- Single update point

**Option B: Update Each Service's Plugin**
- Update pre-function plugin for each pong-service-1, pong-service-2, pong-service-3
- Need to keep all three in sync

We'll use **Option A** for simplicity.

### Kong DB Mode Configuration

Current (DB-less):
```yaml
KONG_DATABASE: "off"
KONG_DECLARATIVE_CONFIG: "/etc/kong/kong.yml"
```

New (DB mode):
```yaml
KONG_DATABASE: "postgres"
KONG_PG_HOST: "postgres"
KONG_PG_DATABASE: "kong"
KONG_PG_USER: "kong"
KONG_PG_PASSWORD: "kong"
```

### Docker Compose Changes

Add PostgreSQL:
```yaml
postgres:
  image: postgres:13
  environment:
    POSTGRES_DB: kong
    POSTGRES_USER: kong
    POSTGRES_PASSWORD: kong
  networks:
    - backend-network
```

Add Management Service:
```yaml
management-ui:
  image: localhost/management-ui:latest
  ports:
    - "3000:3000"
  environment:
    KONG_ADMIN_URL: "http://kong:8001"
  networks:
    - backend-network
  depends_on:
    - kong
```

## Open Questions

1. **UI Framework/Styling**: Plain CSS, Tailwind, Material-UI, or other?
   - Decision: TBD during Phase 4 (UI Design Review)

2. **Form Validation**: Client-side only or also server-side?
   - Recommendation: Both for robustness

3. **Real-time Updates**: Should UI poll for changes or manual refresh?
   - Recommendation: Manual refresh for MVP, polling in future enhancement

4. **Authentication**: None for MVP?
   - Recommendation: Skip for learning project, can add later

## Future Enhancements (Out of Scope for MVP)

- Authentication and authorization
- Real-time updates (WebSocket or polling)
- Kong plugin configuration beyond callback mappings
- Request/response metrics and visualization
- Log viewer integration
- Health checks and monitoring
- Route management (add/remove pong routes)
- Backup/restore configuration
- Audit log of changes

## Success Metrics

MVP is complete when:
1. ✅ Kong running in DB mode with PostgreSQL
2. ✅ Management service REST API fully functional
3. ✅ React UI can perform all CRUD operations on callback mappings
4. ✅ Changes immediately reflected in Kong configuration
5. ✅ System status page displays current state
6. ✅ Existing ping-pong system continues to work
7. ✅ Documentation updated

## Timeline Estimate

- Phase 1 (Kong DB Migration): 1-2 hours
- Phase 2 (Backend API): 2-3 hours
- Phase 3 (Frontend Setup): 1 hour
- Phase 4 (UI Design Review): 30 minutes - 1 hour
- Phase 5 (Frontend Implementation): 3-4 hours
- Phase 6 (Integration & Testing): 1-2 hours

**Total Estimate**: 8-13 hours of development time
