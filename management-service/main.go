package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type CallbackMapping struct {
	ClientID    string `json:"client_id"`
	CallbackURL string `json:"callback_url"`
}

type CallbacksResponse struct {
	Callbacks []CallbackMapping `json:"callbacks"`
}

type CallbackResponse struct {
	Success  bool            `json:"success"`
	Callback CallbackMapping `json:"callback,omitempty"`
	Message  string          `json:"message,omitempty"`
}

type PongService struct {
	Name  string `json:"name"`
	Route string `json:"route"`
	URL   string `json:"url"`
}

type StatusResponse struct {
	PongServices []PongService     `json:"pong_services"`
	PingClients  []CallbackMapping `json:"ping_clients"`
}

type KongService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type KongRoute struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Paths   []string `json:"paths"`
	Service struct {
		ID string `json:"id"`
	} `json:"service"`
}

type KongPlugin struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Config struct {
		Access []string `json:"access"`
	} `json:"config"`
}

var (
	kongAdminURL string
	globalPluginID string
)

func main() {
	// Get Kong Admin URL from environment or use default
	kongAdminURL = os.Getenv("KONG_ADMIN_URL")
	if kongAdminURL == "" {
		kongAdminURL = "http://kong:8001"
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Find the global pre-function plugin ID on startup
	if err := findGlobalPluginID(); err != nil {
		log.Fatalf("Failed to find global plugin: %v", err)
	}

	log.Printf("Management Service starting")
	log.Printf("Kong Admin URL: %s", kongAdminURL)
	log.Printf("Global Plugin ID: %s", globalPluginID)
	log.Printf("Listening on port: %s", port)

	// Setup API routes
	http.HandleFunc("/api/callbacks", corsMiddleware(callbacksHandler))
	http.HandleFunc("/api/callbacks/", corsMiddleware(callbackByIDHandler))
	http.HandleFunc("/api/status", corsMiddleware(statusHandler))
	http.HandleFunc("/health", healthHandler)

	// Serve static files from /dist directory
	fs := http.FileServer(http.Dir("/app/dist"))
	http.Handle("/", fs)

	// Start server
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

// CORS middleware
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// Find the global pre-function plugin ID
func findGlobalPluginID() error {
	resp, err := http.Get(kongAdminURL + "/plugins")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result struct {
		Data []KongPlugin `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	// Find the pre-function plugin
	for _, plugin := range result.Data {
		if plugin.Name == "pre-function" {
			globalPluginID = plugin.ID
			return nil
		}
	}

	return fmt.Errorf("pre-function plugin not found")
}

// Get callback mappings from Kong plugin config
func getCallbackMappings() ([]CallbackMapping, error) {
	resp, err := http.Get(kongAdminURL + "/plugins/" + globalPluginID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var plugin KongPlugin
	if err := json.Unmarshal(body, &plugin); err != nil {
		return nil, err
	}

	// Parse Lua code to extract callback mappings
	if len(plugin.Config.Access) == 0 {
		return []CallbackMapping{}, nil
	}

	return parseLuaCallbackMap(plugin.Config.Access[0]), nil
}

// Parse Lua code to extract callback map
func parseLuaCallbackMap(luaCode string) []CallbackMapping {
	var mappings []CallbackMapping

	// Simple parser for: ["ping-1"] = "http://ping-1:9000/callback",
	lines := strings.Split(luaCode, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "[\"") && strings.Contains(line, "\"] = \"") {
			// Extract client_id
			start := strings.Index(line, "[\"") + 2
			end := strings.Index(line, "\"]")
			if start < end && end != -1 {
				clientID := line[start:end]

				// Extract callback_url
				urlStart := strings.Index(line, "= \"") + 3
				urlEnd := strings.LastIndex(line, "\"")
				if urlStart < urlEnd && urlEnd != -1 {
					callbackURL := line[urlStart:urlEnd]
					mappings = append(mappings, CallbackMapping{
						ClientID:    clientID,
						CallbackURL: callbackURL,
					})
				}
			}
		}
	}

	return mappings
}

// Generate Lua code from callback mappings
func generateLuaCode(mappings []CallbackMapping) string {
	var luaCode strings.Builder

	luaCode.WriteString("local callback_map = {\n")
	for _, m := range mappings {
		luaCode.WriteString(fmt.Sprintf("  [\"%s\"] = \"%s\",\n", m.ClientID, m.CallbackURL))
	}
	luaCode.WriteString("}\n\n")
	luaCode.WriteString("local body = kong.request.get_body()\n\n")
	luaCode.WriteString("if body and body.client_id then\n")
	luaCode.WriteString("  local callback_url = callback_map[body.client_id]\n")
	luaCode.WriteString("  if callback_url then\n")
	luaCode.WriteString("    kong.log.info(\"Mapping client_id \", body.client_id, \" to callback \", callback_url)\n")
	luaCode.WriteString("    body.callback_url = callback_url\n")
	luaCode.WriteString("    kong.service.request.set_body(body)\n")
	luaCode.WriteString("  else\n")
	luaCode.WriteString("    kong.log.warn(\"Unknown client_id: \", body.client_id)\n")
	luaCode.WriteString("  end\n")
	luaCode.WriteString("else\n")
	luaCode.WriteString("  kong.log.warn(\"No client_id found in request body\")\n")
	luaCode.WriteString("end")

	return luaCode.String()
}

// Update Kong plugin with new callback mappings
func updateCallbackMappings(mappings []CallbackMapping) error {
	luaCode := generateLuaCode(mappings)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"access": []string{luaCode},
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PATCH", kongAdminURL+"/plugins/"+globalPluginID, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("kong API returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Handler for /api/callbacks
func callbacksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		handleGetCallbacks(w, r)
	case "POST":
		handleCreateCallback(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Handler for /api/callbacks/:client_id
func callbackByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract client_id from path
	path := strings.TrimPrefix(r.URL.Path, "/api/callbacks/")
	clientID := strings.Trim(path, "/")

	if clientID == "" {
		http.Error(w, "Client ID required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "PUT":
		handleUpdateCallback(w, r, clientID)
	case "DELETE":
		handleDeleteCallback(w, r, clientID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/callbacks
func handleGetCallbacks(w http.ResponseWriter, r *http.Request) {
	mappings, err := getCallbackMappings()
	if err != nil {
		log.Printf("Error getting callbacks: %v", err)
		http.Error(w, "Failed to get callbacks", http.StatusInternalServerError)
		return
	}

	response := CallbacksResponse{Callbacks: mappings}
	json.NewEncoder(w).Encode(response)
}

// POST /api/callbacks
func handleCreateCallback(w http.ResponseWriter, r *http.Request) {
	var newMapping CallbackMapping
	if err := json.NewDecoder(r.Body).Decode(&newMapping); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if newMapping.ClientID == "" || newMapping.CallbackURL == "" {
		http.Error(w, "client_id and callback_url are required", http.StatusBadRequest)
		return
	}

	// Get current mappings
	mappings, err := getCallbackMappings()
	if err != nil {
		log.Printf("Error getting callbacks: %v", err)
		http.Error(w, "Failed to get callbacks", http.StatusInternalServerError)
		return
	}

	// Check if client_id already exists
	for _, m := range mappings {
		if m.ClientID == newMapping.ClientID {
			http.Error(w, "Client ID already exists", http.StatusConflict)
			return
		}
	}

	// Add new mapping
	mappings = append(mappings, newMapping)

	// Update Kong
	if err := updateCallbackMappings(mappings); err != nil {
		log.Printf("Error updating Kong: %v", err)
		http.Error(w, "Failed to update Kong", http.StatusInternalServerError)
		return
	}

	response := CallbackResponse{
		Success:  true,
		Callback: newMapping,
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// PUT /api/callbacks/:client_id
func handleUpdateCallback(w http.ResponseWriter, r *http.Request, clientID string) {
	var updateData struct {
		CallbackURL string `json:"callback_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if updateData.CallbackURL == "" {
		http.Error(w, "callback_url is required", http.StatusBadRequest)
		return
	}

	// Get current mappings
	mappings, err := getCallbackMappings()
	if err != nil {
		log.Printf("Error getting callbacks: %v", err)
		http.Error(w, "Failed to get callbacks", http.StatusInternalServerError)
		return
	}

	// Find and update the mapping
	found := false
	for i, m := range mappings {
		if m.ClientID == clientID {
			mappings[i].CallbackURL = updateData.CallbackURL
			found = true
			break
		}
	}

	if !found {
		http.Error(w, "Client ID not found", http.StatusNotFound)
		return
	}

	// Update Kong
	if err := updateCallbackMappings(mappings); err != nil {
		log.Printf("Error updating Kong: %v", err)
		http.Error(w, "Failed to update Kong", http.StatusInternalServerError)
		return
	}

	response := CallbackResponse{
		Success: true,
		Callback: CallbackMapping{
			ClientID:    clientID,
			CallbackURL: updateData.CallbackURL,
		},
	}
	json.NewEncoder(w).Encode(response)
}

// DELETE /api/callbacks/:client_id
func handleDeleteCallback(w http.ResponseWriter, r *http.Request, clientID string) {
	// Get current mappings
	mappings, err := getCallbackMappings()
	if err != nil {
		log.Printf("Error getting callbacks: %v", err)
		http.Error(w, "Failed to get callbacks", http.StatusInternalServerError)
		return
	}

	// Find and remove the mapping
	found := false
	newMappings := []CallbackMapping{}
	for _, m := range mappings {
		if m.ClientID != clientID {
			newMappings = append(newMappings, m)
		} else {
			found = true
		}
	}

	if !found {
		http.Error(w, "Client ID not found", http.StatusNotFound)
		return
	}

	// Update Kong
	if err := updateCallbackMappings(newMappings); err != nil {
		log.Printf("Error updating Kong: %v", err)
		http.Error(w, "Failed to update Kong", http.StatusInternalServerError)
		return
	}

	response := CallbackResponse{
		Success: true,
		Message: "Callback mapping deleted",
	}
	json.NewEncoder(w).Encode(response)
}

// GET /api/status
func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get services from Kong
	servicesResp, err := http.Get(kongAdminURL + "/services")
	if err != nil {
		log.Printf("Error getting services: %v", err)
		http.Error(w, "Failed to get services", http.StatusInternalServerError)
		return
	}
	defer servicesResp.Body.Close()

	var servicesResult struct {
		Data []KongService `json:"data"`
	}
	if err := json.NewDecoder(servicesResp.Body).Decode(&servicesResult); err != nil {
		log.Printf("Error decoding services: %v", err)
		http.Error(w, "Failed to decode services", http.StatusInternalServerError)
		return
	}

	// Get routes from Kong
	routesResp, err := http.Get(kongAdminURL + "/routes")
	if err != nil {
		log.Printf("Error getting routes: %v", err)
		http.Error(w, "Failed to get routes", http.StatusInternalServerError)
		return
	}
	defer routesResp.Body.Close()

	var routesResult struct {
		Data []KongRoute `json:"data"`
	}
	if err := json.NewDecoder(routesResp.Body).Decode(&routesResult); err != nil {
		log.Printf("Error decoding routes: %v", err)
		http.Error(w, "Failed to decode routes", http.StatusInternalServerError)
		return
	}

	// Build pong services list with routes
	pongServices := []PongService{}
	for _, svc := range servicesResult.Data {
		// Find route for this service
		var routePath string
		for _, route := range routesResult.Data {
			if route.Service.ID == svc.ID && len(route.Paths) > 0 {
				routePath = route.Paths[0]
				break
			}
		}

		pongServices = append(pongServices, PongService{
			Name:  svc.Name,
			Route: routePath,
			URL:   svc.URL,
		})
	}

	// Get callback mappings (ping clients)
	mappings, err := getCallbackMappings()
	if err != nil {
		log.Printf("Error getting callbacks: %v", err)
		http.Error(w, "Failed to get callbacks", http.StatusInternalServerError)
		return
	}

	response := StatusResponse{
		PongServices: pongServices,
		PingClients:  mappings,
	}
	json.NewEncoder(w).Encode(response)
}

// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}
