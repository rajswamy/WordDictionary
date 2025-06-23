
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

type DictionaryEntry struct {
	Word      string    `json:"word"`
	Phonetic  string    `json:"phonetic"`
	Origin    string    `json:"origin"`
	Meanings  []Meaning `json:"meanings"`
}

type Meaning struct {
	PartOfSpeech string       `json:"partOfSpeech"`
	Definitions  []Definition `json:"definitions"`
	Synonyms     []string     `json:"synonyms"`
	Antonyms     []string     `json:"antonyms"`
}

type Definition struct {
	Definition string   `json:"definition"`
	Synonyms   []string `json:"synonyms"`
	Antonyms   []string `json:"antonyms"`
	Example    string   `json:"example"`
}

type PageData struct {
	Word      string
	WordData  []DictionaryEntry
	Synonyms  []string
	Antonyms  []string
	HasResult bool
	Error     string
}

type CacheEntry struct {
	Data      []DictionaryEntry
	Timestamp time.Time
}

var (
	// Pre-parsed template for better performance
	indexTemplate *template.Template
	
	// HTTP client with connection pooling
	httpClient = &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
		},
	}
	
	// Simple in-memory cache with mutex for thread safety
	cache      = make(map[string]CacheEntry)
	cacheMutex = sync.RWMutex{}
	
	// Cache duration
	cacheDuration = 1 * time.Hour
)

func init() {
	// Pre-parse template during initialization
	var err error
	indexTemplate, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatal("Failed to parse template:", err)
	}
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/search", searchHandler).Methods("POST")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         "0.0.0.0:" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Printf("WordWise server starting on port %s\n", port)
	log.Fatal(server.ListenAndServe())
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Set cache headers for static content
	w.Header().Set("Cache-Control", "public, max-age=3600")
	
	data := PageData{HasResult: false}
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
		log.Printf("Template execution error: %v", err)
	}
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimSpace(strings.ToLower(r.FormValue("word")))
	if word == "" {
		http.Error(w, "Word is required", http.StatusBadRequest)
		return
	}

	// Check cache first
	cacheMutex.RLock()
	if entry, exists := cache[word]; exists && time.Since(entry.Timestamp) < cacheDuration {
		cacheMutex.RUnlock()
		renderSuccess(w, word, entry.Data)
		return
	}
	cacheMutex.RUnlock()

	// Fetch from API
	entries, err := fetchWordData(word)
	if err != nil {
		renderError(w, word, err.Error())
		return
	}

	// Cache the successful result
	cacheMutex.Lock()
	cache[word] = CacheEntry{
		Data:      entries,
		Timestamp: time.Now(),
	}
	cacheMutex.Unlock()

	renderSuccess(w, word, entries)
}

func fetchWordData(word string) ([]DictionaryEntry, error) {
	url := fmt.Sprintf("https://api.dictionaryapi.dev/api/v2/entries/en/%s", word)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch word data")
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("word not found")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed")
	}

	var entries []DictionaryEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("failed to parse word data")
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("no definitions found")
	}

	return entries, nil
}

func renderSuccess(w http.ResponseWriter, word string, entries []DictionaryEntry) {
	// Pre-allocate slices with estimated capacity
	var allSynonyms, allAntonyms []string
	synonymsMap := make(map[string]bool, 50)
	antonymsMap := make(map[string]bool, 50)

	// Use maps to efficiently deduplicate
	for _, entry := range entries {
		for _, meaning := range entry.Meanings {
			for _, synonym := range meaning.Synonyms {
				if synonym != "" && !synonymsMap[synonym] {
					synonymsMap[synonym] = true
					allSynonyms = append(allSynonyms, synonym)
				}
			}
			for _, antonym := range meaning.Antonyms {
				if antonym != "" && !antonymsMap[antonym] {
					antonymsMap[antonym] = true
					allAntonyms = append(allAntonyms, antonym)
				}
			}
			for _, def := range meaning.Definitions {
				for _, synonym := range def.Synonyms {
					if synonym != "" && !synonymsMap[synonym] {
						synonymsMap[synonym] = true
						allSynonyms = append(allSynonyms, synonym)
					}
				}
				for _, antonym := range def.Antonyms {
					if antonym != "" && !antonymsMap[antonym] {
						antonymsMap[antonym] = true
						allAntonyms = append(allAntonyms, antonym)
					}
				}
			}
		}
	}

	data := PageData{
		Word:      word,
		WordData:  entries,
		Synonyms:  allSynonyms,
		Antonyms:  allAntonyms,
		HasResult: true,
	}

	// Set appropriate headers
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
		log.Printf("Template execution error: %v", err)
	}
}

func renderError(w http.ResponseWriter, word, errorMsg string) {
	data := PageData{
		Word:      word,
		Error:     errorMsg,
		HasResult: true,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
		log.Printf("Template execution error: %v", err)
	}
}
