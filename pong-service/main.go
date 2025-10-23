package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PingRequest struct {
	PingUUID    string `json:"ping_uuid"`
	Message     string `json:"message"`
	ClientID    string `json:"client_id"`
	CallbackURL string `json:"callback_url"` // Injected by Kong
}

type PongCallbackRequest struct {
	PongUUID     string    `json:"pong_uuid"`
	Message      string    `json:"message"`
	ReceivedPing string    `json:"received_ping"`
	InstanceID   string    `json:"instance_id"`
	Timestamp    time.Time `json:"timestamp"`
	PathWord     string    `json:"path_word"`
	PathUUID1    string    `json:"path_uuid1"`
	PathUUID2    string    `json:"path_uuid2"`
}

var (
	instanceID   string
	responseMsg  string
	instanceName string
)

func main() {
	// Generate instance ID on startup
	instanceID = uuid.New().String()

	// Get port from env or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Get custom response message from env
	responseMsg = os.Getenv("PONG_MESSAGE")
	if responseMsg == "" {
		responseMsg = "pong"
	}

	// Get instance name from env
	instanceName = os.Getenv("INSTANCE_NAME")
	if instanceName == "" {
		instanceName = "pong-service"
	}

	http.HandleFunc("/pong/", pongHandler)
	http.HandleFunc("/health", healthHandler)

	log.Printf("Pong service starting - Name: %s, Instance ID: %s", instanceName, instanceID)
	log.Printf("Response message: %s", responseMsg)
	log.Printf("Listening on port %s", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func pongHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse path: /pong/player/uuid1/uuid2 or /pong/bet/uuid1/uuid2 or /pong/start/uuid1/uuid2
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	var pathWord, uuid1, uuid2 string
	if len(pathParts) == 4 {
		// /pong/word/uuid1/uuid2
		pathWord = pathParts[1]
		uuid1 = pathParts[2]
		uuid2 = pathParts[3]
	} else {
		http.Error(w, "Invalid path format, expected /pong/<word>/<uuid1>/<uuid2>", http.StatusBadRequest)
		return
	}

	var pingReq PingRequest
	if err := json.NewDecoder(r.Body).Decode(&pingReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("[%s] Received ping [%s] from client [%s] with word=%s, UUIDs=[%s, %s]",
		instanceName, pingReq.PingUUID[:8], pingReq.ClientID, pathWord, uuid1[:8], uuid2[:8])

	// Check if callback URL is present
	if pingReq.CallbackURL == "" {
		log.Printf("[%s] ERROR: No callback URL provided", instanceName)
		http.Error(w, "Missing callback_url", http.StatusBadRequest)
		return
	}

	// Respond immediately with acceptance
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"status": "accepted"}`))

	// Make callback asynchronously with word and UUIDs
	go makeCallback(pingReq, pathWord, uuid1, uuid2)
}

func makeCallback(pingReq PingRequest, pathWord, uuid1, uuid2 string) {
	pongUUID := uuid.New().String()

	callbackReq := PongCallbackRequest{
		PongUUID:     pongUUID,
		Message:      responseMsg,
		ReceivedPing: pingReq.PingUUID,
		InstanceID:   instanceID,
		Timestamp:    time.Now(),
		PathWord:     pathWord,
		PathUUID1:    uuid1,
		PathUUID2:    uuid2,
	}

	jsonData, err := json.Marshal(callbackReq)
	if err != nil {
		log.Printf("[%s] ERROR: Failed to marshal callback JSON: %v", instanceName, err)
		return
	}

	log.Printf("[%s] Making callback to %s for ping [%s]",
		instanceName, pingReq.CallbackURL, pingReq.PingUUID[:8])

	resp, err := http.Post(pingReq.CallbackURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[%s] ERROR: Failed to callback [%s]: %v",
			instanceName, pingReq.PingUUID[:8], err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("[%s] ✓ Callback successful for ping [%s] from [%s] -> pong [%s]",
			instanceName, pingReq.PingUUID[:8], pingReq.ClientID, pongUUID[:8])
	} else {
		log.Printf("[%s] ⚠ Callback returned status %d for ping [%s] from [%s]",
			instanceName, resp.StatusCode, pingReq.PingUUID[:8], pingReq.ClientID)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":        "healthy",
		"instance_id":   instanceID,
		"instance_name": instanceName,
		"message":       responseMsg,
	})
}
