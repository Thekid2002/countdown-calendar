package main

import (
	"embed"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

const eventFile = "events.json"

var events []Event
var eventsHighestIndex int

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://my-countdown-calendar:9173/")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func indexHtmlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	content, err := embeddedFiles.ReadFile("public/index.html")
	if err != nil {
		fmt.Println("Error reading file:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_, err = w.Write(content)
	if err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func indexCssHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	content, err := embeddedFiles.ReadFile("public/index.css")
	if err != nil {
		fmt.Println("Error reading file:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_, err = w.Write(content)
	if err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func indexJsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript")
	content, err := embeddedFiles.ReadFile("public/index.js")
	if err != nil {
		fmt.Println("Error reading file:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_, err = w.Write(content)
	if err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
	content, err := embeddedFiles.ReadFile("public/favicon.ico")
	if err != nil {
		fmt.Println("Error reading file:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_, err = w.Write(content)
	if err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func getEventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(events)
	if err != nil {
		log.Fatalf("Error encoding events: %v", err)
		return
	}
}

func addEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST", http.StatusMethodNotAllowed)
		return
	}
	var input struct {
		Name string `json:"name"`
		Time string `json:"time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Name == "" || input.Time == "" {
		http.Error(w, "Missing fields", http.StatusBadRequest)
		return
	}

	t, err := time.Parse(time.RFC3339, input.Time)
	if err != nil {
		http.Error(w, "Invalid time format", http.StatusBadRequest)
		return
	}

	newEvent := Event{
		ID:   eventsHighestIndex + 1,
		Name: input.Name,
		Time: t,
	}

	events = append(events, newEvent)
	saveEvents()

	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "OK")
}

func deleteEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Only DELETE", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing id", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id, must be an integer", http.StatusBadRequest)
		return
	}

	newList := make([]Event, 0, len(events))
	for _, e := range events {
		if e.ID != id {
			newList = append(newList, e)
		}
	}
	events = newList
	saveEvents()

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Deleted")
}

func editEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Only PUT", http.StatusMethodNotAllowed)
		return
	}

	var edited Event
	if err := json.NewDecoder(r.Body).Decode(&edited); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	for i, ev := range events {
		if ev.ID == edited.ID {
			events[i].Name = edited.Name
			events[i].Time = edited.Time
			saveEvents()
			break
		}
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Edited")
}

func favoriteEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Only PUT allowed", http.StatusMethodNotAllowed)
		return
	}
	var input struct {
		ID       int  `json:"id"`
		Favorite bool `json:"favorite"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	log.Printf("Favoriting event: ID: %d Favorite: %t", input.ID, input.Favorite)

	for i, ev := range events {
		if ev.ID == input.ID {
			events[i].Favorite = input.Favorite
		}
	}

	saveEvents()

	w.WriteHeader(http.StatusOK)
}

func loadEvents() {
	log.Printf("Loading events from: %s", eventFile)
	data, err := os.ReadFile(eventFile)
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("Event file not found")
			return
		}
		log.Fatalf("Failed to read events file: %v", err)
	}
	if err := json.Unmarshal(data, &events); err != nil {
		log.Printf("Failed to parse events.json: %v", err)
	}
	for _, e := range events {
		if e.ID > eventsHighestIndex {
			eventsHighestIndex = e.ID
		}
	}
}

func saveEvents() {
	data, _ := json.MarshalIndent(events, "", "  ")
	err := os.WriteFile(eventFile, data, 0644)
	if err != nil {
		log.Fatalf("Failed to save events: %v", err)
		return
	}
	loadEvents()
}

//go:embed public/index.html
//go:embed public/index.css
//go:embed public/index.js
//go:embed public/favicon.ico
var embeddedFiles embed.FS

func openBrowser(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	default: // linux, freebsd, etc.
		cmd = "xdg-open"
		args = []string{url}
	}

	if err := exec.Command(cmd, args...).Start(); err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

func main() {
	log.Printf("Hello!")

	loadEvents()

	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHtmlHandler)
	mux.HandleFunc("/index.css", indexCssHandler)
	mux.HandleFunc("/index.js", indexJsHandler)
	mux.HandleFunc("/favicon.ico", faviconHandler)
	mux.HandleFunc("/events", getEventsHandler)
	mux.HandleFunc("/addevent", addEventHandler)
	mux.HandleFunc("/deleteevent", deleteEventHandler)
	mux.HandleFunc("/editevent", editEventHandler)
	mux.HandleFunc("/favoriteevent", favoriteEventHandler)

	handler := withCORS(mux)
	server := &http.Server{
		Addr:           ":9173",
		Handler:        handler,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	url := "http://localhost" + server.Addr
	go func() {
		// Give the server a moment to start
		time.Sleep(500 * time.Millisecond)
		openBrowser(url)
	}()

	log.Printf("Listening on %s", url)
	log.Fatal(server.ListenAndServe())
}
