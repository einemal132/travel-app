package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func main() {
	dbPath := "../travel.db"
	staticDir := "../"

	var err error
	db, err = sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	if err := initDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Check if migration needed
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM trips").Scan(&count)
	if err != nil {
		log.Fatal("Failed to query trips:", err)
	}
	if count == 0 {
		dataFile := filepath.Join(staticDir, "data.json")
		if _, err := os.Stat(dataFile); err == nil {
			log.Println("Importing data.json...")
			if err := importData(dataFile); err != nil {
				log.Fatal("Failed to import data:", err)
			}
			log.Println("Import complete.")
		}
	}

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/trips", handleTrips)
	mux.HandleFunc("/api/trips/", handleTripByID)
	mux.HandleFunc("/api/flights/", handleFlightByID)
	mux.HandleFunc("/api/lodgings/", handleLodgingByID)
	mux.HandleFunc("/api/events/", handleEventByID)
	mux.HandleFunc("/api/tours/", handleTourByID)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/parse-email", handleParseEmail)
	mux.HandleFunc("/api/check-duplicate", handleCheckDuplicate)
	mux.HandleFunc("/api/process-email", handleProcessEmail)

	// Static files - serve everything from staticDir
	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Don't serve the server directory or email-watcher directory
		if strings.HasPrefix(r.URL.Path, "/server/") || strings.HasPrefix(r.URL.Path, "/email-watcher/") {
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})

	addr := getListenAddress()
	log.Printf("Travel server listening on http://%s\n", addr)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to bind %s: %v", addr, err)
	}
	log.Fatal(http.Serve(listener, corsMiddleware(mux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getListenAddress() string {
	if port := os.Getenv("PORT"); port != "" {
		return "127.0.0.1:" + port
	}
	// Prefer port 8080 if available
	if listener, err := net.Listen("tcp", "127.0.0.1:8080"); err == nil {
		listener.Close()
		return "127.0.0.1:8080"
	}
	// Fallback to any available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "127.0.0.1:8080"
	}
	addr := listener.Addr().String()
	listener.Close()
	return addr
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseID(path, prefix string) (string, bool) {
	// Extract ID from path like /api/trips/123 or /api/trips/123/flights
	trimmed := strings.TrimPrefix(path, prefix)
	trimmed = strings.TrimPrefix(trimmed, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return "", false
	}
	return parts[0], true
}

func parseSuffix(path, prefix string) string {
	trimmed := strings.TrimPrefix(path, prefix)
	trimmed = strings.TrimPrefix(trimmed, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func jsonOrError(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("empty request body")
	}
	return json.NewDecoder(r.Body).Decode(v)
}
