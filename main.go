package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
)

type DictionaryEntry struct {
	Word         string         `json:"word"`
	Phonetic     string         `json:"phonetic"`
	Phonetics    []Phonetic     `json:"phonetics"`
	Origin       string         `json:"origin"`
	Meanings     []Meaning      `json:"meanings"`
	License      License        `json:"license"`
	SourceURLs   []string       `json:"sourceUrls"`
}

type Phonetic struct {
	Text      string `json:"text"`
	Audio     string `json:"audio"`
	SourceURL string `json:"sourceUrl"`
	License   License `json:"license"`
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

type License struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type SearchHistory struct {
	Word      string    `json:"word"`
	Timestamp time.Time `json:"timestamp"`
}

var (
	store         = sessions.NewCookieStore([]byte("wordwise-secret-key"))
	searchHistory = make(map[string][]SearchHistory)
)

func main() {
	r := mux.NewRouter()

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./templates/"))))

	// Routes
	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/search", searchHandler).Methods("POST")
	r.HandleFunc("/recent-searches", recentSearchesHandler).Methods("GET")
	r.HandleFunc("/api/recent-searches", apiRecentSearchesHandler).Methods("GET")

	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("WordWise server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, r))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimSpace(r.FormValue("word"))
	if word == "" {
		http.Error(w, "Word is required", http.StatusBadRequest)
		return
	}

	// Get session
	session, _ := store.Get(r, "wordwise-session")
	sessionID := getSessionID(session)

	// Add to search history
	addToSearchHistory(sessionID, word)

	// Fetch word data from dictionary API
	resp, err := http.Get(fmt.Sprintf("https://api.dictionaryapi.dev/api/v2/entries/en/%s", word))
	if err != nil {
		http.Error(w, "Failed to fetch word data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		tmpl, err := template.ParseFiles("templates/error.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := map[string]string{"Word": word, "Error": "Word not found"}
		tmpl.Execute(w, data)
		return
	}

	var entries []DictionaryEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		http.Error(w, "Failed to parse word data", http.StatusInternalServerError)
		return
	}

	if len(entries) == 0 {
		tmpl, err := template.ParseFiles("templates/error.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := map[string]string{"Word": word, "Error": "No definitions found"}
		tmpl.Execute(w, data)
		return
	}

	tmpl, err := template.ParseFiles("templates/word-results.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Extract all synonyms and antonyms
	var allSynonyms, allAntonyms []string
	for _, entry := range entries {
		for _, meaning := range entry.Meanings {
			allSynonyms = append(allSynonyms, meaning.Synonyms...)
			for _, def := range meaning.Definitions {
				allSynonyms = append(allSynonyms, def.Synonyms...)
				allAntonyms = append(allAntonyms, def.Antonyms...)
			}
			allAntonyms = append(allAntonyms, meaning.Antonyms...)
		}
	}

	// Remove duplicates
	allSynonyms = removeDuplicates(allSynonyms)
	allAntonyms = removeDuplicates(allAntonyms)

	// Find audio URL
	var audioURL string
	var hasAudio bool
	for _, entry := range entries {
		for _, phonetic := range entry.Phonetics {
			if phonetic.Audio != "" {
				audioURL = phonetic.Audio
				hasAudio = true
				break
			}
		}
		if hasAudio {
			break
		}
	}

	data := map[string]interface{}{
		"Word":     word,
		"WordData": entries,
		"Synonyms": allSynonyms,
		"Antonyms": allAntonyms,
		"AudioURL": audioURL,
		"HasAudio": hasAudio,
	}
	tmpl.Execute(w, data)
}

func recentSearchesHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "wordwise-session")
	sessionID := getSessionID(session)

	history := getSearchHistory(sessionID)

	tmpl, err := template.ParseFiles("templates/recent-searches.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"History": history,
	}
	tmpl.Execute(w, data)
}

func getSessionID(session *sessions.Session) string {
	if session.Values["id"] == nil {
		session.Values["id"] = fmt.Sprintf("session_%d", time.Now().UnixNano())
	}
	return session.Values["id"].(string)
}

func addToSearchHistory(sessionID, word string) {
	if searchHistory[sessionID] == nil {
		searchHistory[sessionID] = make([]SearchHistory, 0)
	}

	// Check if word already exists in history
	for i, item := range searchHistory[sessionID] {
		if item.Word == word {
			// Remove existing entry
			searchHistory[sessionID] = append(searchHistory[sessionID][:i], searchHistory[sessionID][i+1:]...)
			break
		}
	}

	// Add to beginning of history
	searchHistory[sessionID] = append([]SearchHistory{{
		Word:      word,
		Timestamp: time.Now(),
	}}, searchHistory[sessionID]...)

	// Keep only last 10 searches
	if len(searchHistory[sessionID]) > 10 {
		searchHistory[sessionID] = searchHistory[sessionID][:10]
	}
}

func getSearchHistory(sessionID string) []SearchHistory {
	if searchHistory[sessionID] == nil {
		return []SearchHistory{}
	}
	return searchHistory[sessionID]
}

func removeDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	var result []string
	for _, item := range slice {
		if !keys[item] && item != "" {
			keys[item] = true
			result = append(result, item)
		}
	}
	return result
}

func apiRecentSearchesHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "wordwise-session")
	sessionID := getSessionID(session)

	history := getSearchHistory(sessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}