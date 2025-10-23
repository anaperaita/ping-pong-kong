package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"math/rand"

	"github.com/google/uuid"
)

type PingRequest struct {
	PingUUID string `json:"ping_uuid"`
	Message  string `json:"message"`
	ClientID string `json:"client_id"`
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
	targets      string
	interval     time.Duration
	clientID     string
	listenPort   int
	count        int
	targetList   []string
	pendingPings sync.Map
)

func main() {
	flag.StringVar(&targets, "targets", "http://localhost:8000/pong1,http://localhost:8000/pong2,http://localhost:8000/pong3", "Comma-separated list of Kong URLs to target")
	flag.DurationVar(&interval, "interval", 3*time.Second, "Interval between pings")
	flag.StringVar(&clientID, "id", "", "Client ID (required)")
	flag.IntVar(&listenPort, "port", 9000, "Port to listen for callbacks")
	flag.IntVar(&count, "count", 0, "Number of pings to send (0 = infinite)")
	flag.Parse()

	if clientID == "" {
		log.Fatal("ERROR: Client ID is required (use --id flag)")
	}

	// Parse target list
	targetList = strings.Split(targets, ",")
	for i := range targetList {
		targetList[i] = strings.TrimSpace(targetList[i])
	}

	log.Printf("Ping client starting - ID: %s", clientID)
	log.Printf("Listening on port: %d", listenPort)
	log.Printf("Targets (base URLs): %v", targetList)
	log.Printf("Interval: %s", interval)
	log.Printf("Note: Will randomly use player/bet/start between path and UUIDs")

	// Start HTTP server for callbacks
	http.HandleFunc("/callback", callbackHandler)
	http.HandleFunc("/health", healthHandler)

	server := &http.Server{Addr: fmt.Sprintf(":%d", listenPort)}

	// Start server in goroutine
	go func() {
		log.Printf("HTTP server listening on :%d", listenPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sent := 0
	targetIndex := 0

	go func() {
		for {
			select {
			case <-ticker.C:
				// Round-robin through targets
				target := targetList[targetIndex%len(targetList)]
				sendPing(target)
				targetIndex++
				sent++
				if count > 0 && sent >= count {
					log.Printf("Sent %d pings, exiting", sent)
					server.Shutdown(context.Background())
					os.Exit(0)
				}
			}
		}
	}()

	// Send first ping immediately
	target := targetList[targetIndex%len(targetList)]
	sendPing(target)
	targetIndex++
	sent++
	if count > 0 && sent >= count {
		log.Printf("Sent %d pings, exiting", sent)
		server.Shutdown(context.Background())
		return
	}

	// Wait for shutdown signal
	<-sigChan
	log.Printf("Shutting down gracefully...")
	server.Shutdown(context.Background())
}

func sendPing(targetURL string) {
	pingUUID := uuid.New().String()

	// Randomly choose one of three words: player, bet, start
	words := []string{"player", "bet", "start"}
	pathWord := words[rand.Intn(3)]

	// Generate two UUIDs
	pathUUID1 := uuid.New().String()
	pathUUID2 := uuid.New().String()

	// Build URL: /pong1/player/uuid1/uuid2
	fullURL := fmt.Sprintf("%s/%s/%s/%s", targetURL, pathWord, pathUUID1, pathUUID2)

	pingReq := PingRequest{
		PingUUID: pingUUID,
		Message:  "ping",
		ClientID: clientID, // Kong will use this to lookup callback URL
	}

	// Store pending ping with word and UUIDs
	pendingPings.Store(pingUUID, map[string]interface{}{
		"time": time.Now(),
		"word": pathWord,
		"uuid1": pathUUID1,
		"uuid2": pathUUID2,
	})

	jsonData, err := json.Marshal(pingReq)
	if err != nil {
		log.Printf("ERROR: Failed to marshal JSON: %v", err)
		return
	}

	log.Printf("[%s] Sending ping [%s] to %s with word=%s, UUIDs=[%s, %s]",
		clientID, pingUUID[:8], fullURL, pathWord, pathUUID1[:8], pathUUID2[:8])

	resp, err := http.Post(fullURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("ERROR: Failed to send ping [%s]: %v", pingUUID[:8], err)
		pendingPings.Delete(pingUUID)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("ERROR: Received non-OK status: %d - %s", resp.StatusCode, string(body))
		pendingPings.Delete(pingUUID)
		return
	}

	log.Printf("[%s] Ping [%s] sent successfully, waiting for callback...", clientID, pingUUID[:8])
}

func callbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var callbackReq PongCallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&callbackReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Check if we have this pending ping
	if pendingData, ok := pendingPings.LoadAndDelete(callbackReq.ReceivedPing); ok {
		pending := pendingData.(map[string]interface{})
		startTime := pending["time"].(time.Time)
		sentWord := pending["word"].(string)
		sentUUID1 := pending["uuid1"].(string)
		sentUUID2 := pending["uuid2"].(string)

		elapsed := time.Since(startTime)

		// Verify the word and UUIDs match what we sent
		wordMatch := sentWord == callbackReq.PathWord
		uuidsMatch := sentUUID1 == callbackReq.PathUUID1 && sentUUID2 == callbackReq.PathUUID2
		allMatch := wordMatch && uuidsMatch
		matchSymbol := "✓"
		if !allMatch {
			matchSymbol = "✗"
		}

		log.Printf("[%s] %s Received callback for ping [%s] -> pong [%s] from [%s] (%.2fms) - Message: '%s' | word=%s, UUIDs=[%s, %s] match=%v",
			clientID,
			matchSymbol,
			callbackReq.ReceivedPing[:8],
			callbackReq.PongUUID[:8],
			callbackReq.InstanceID[:8],
			float64(elapsed.Microseconds())/1000.0,
			callbackReq.Message,
			callbackReq.PathWord,
			callbackReq.PathUUID1[:8],
			callbackReq.PathUUID2[:8],
			allMatch)
	} else {
		log.Printf("[%s] ⚠ Received unexpected callback for ping [%s]", clientID, callbackReq.ReceivedPing[:8])
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "received"})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"client_id": clientID,
	})
}
