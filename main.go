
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

// Datamuse API response for synonyms/antonyms
type DatamuseWord struct {
	Word  string   `json:"word"`
	Score int      `json:"score"`
	Tags  []string `json:"tags"`
}

var (
	indexTemplate *template.Template
	
	httpClient = &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        50,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     30 * time.Second,
		},
	}
	
	cache      = make(map[string]CacheEntry)
	cacheMutex = sync.RWMutex{}
	
	cacheDuration = 2 * time.Hour
)

func init() {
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
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	fmt.Printf("WordWise server starting on port %s\n", port)
	log.Fatal(server.ListenAndServe())
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	data := PageData{HasResult: false}
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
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

	// Fetch from multiple APIs concurrently
	entries, err := fetchWordDataConcurrent(word)
	if err != nil {
		renderError(w, word, err.Error())
		return
	}

	// Cache the result
	cacheMutex.Lock()
	cache[word] = CacheEntry{
		Data:      entries,
		Timestamp: time.Now(),
	}
	cacheMutex.Unlock()

	renderSuccess(w, word, entries)
}

func fetchWordDataConcurrent(word string) ([]DictionaryEntry, error) {
	type result struct {
		entries []DictionaryEntry
		synonyms []string
		antonyms []string
		err error
	}

	// Create channels for concurrent API calls
	dictChan := make(chan result, 1)
	synChan := make(chan []string, 1)
	antChan := make(chan []string, 1)

	// Fetch definitions from Free Dictionary API
	go func() {
		entries, err := fetchFromFreeDictionary(word)
		dictChan <- result{entries: entries, err: err}
	}()

	// Fetch synonyms from Datamuse API
	go func() {
		synonyms := fetchFromDatamuse(word, "syn")
		synChan <- synonyms
	}()

	// Fetch antonyms from Datamuse API
	go func() {
		antonyms := fetchFromDatamuse(word, "ant")
		antChan <- antonyms
	}()

	// Wait for results
	dictResult := <-dictChan
	synonyms := <-synChan
	antonyms := <-antChan

	if dictResult.err != nil {
		return nil, dictResult.err
	}

	// Enhance entries with additional synonyms/antonyms
	for i := range dictResult.entries {
		for j := range dictResult.entries[i].Meanings {
			// Merge with existing synonyms/antonyms
			dictResult.entries[i].Meanings[j].Synonyms = mergeLists(dictResult.entries[i].Meanings[j].Synonyms, synonyms)
			dictResult.entries[i].Meanings[j].Antonyms = mergeLists(dictResult.entries[i].Meanings[j].Antonyms, antonyms)
		}
	}

	return dictResult.entries, nil
}

func fetchFromFreeDictionary(word string) ([]DictionaryEntry, error) {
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
		return nil, fmt.Errorf("dictionary API request failed")
	}

	var entries []DictionaryEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("failed to parse dictionary data")
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("no definitions found")
	}

	return entries, nil
}

func fetchFromDatamuse(word, relType string) []string {
	url := fmt.Sprintf("https://api.datamuse.com/words?rel_%s=%s&max=20", relType, word)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil
	}

	var words []DatamuseWord
	if err := json.NewDecoder(resp.Body).Decode(&words); err != nil {
		return nil
	}

	result := make([]string, 0, len(words))
	for _, w := range words {
		if w.Word != word && len(w.Word) > 1 {
			result = append(result, w.Word)
		}
	}

	return result
}

func mergeLists(list1, list2 []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(list1)+len(list2))

	// Add from first list
	for _, item := range list1 {
		if item != "" && !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	// Add from second list
	for _, item := range list2 {
		if item != "" && !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}

func renderSuccess(w http.ResponseWriter, word string, entries []DictionaryEntry) {
	var allSynonyms, allAntonyms []string
	synonymsMap := make(map[string]bool, 100)
	antonymsMap := make(map[string]bool, 100)

	// Collect all synonyms and antonyms
	for _, entry := range entries {
		for _, meaning := range entry.Meanings {
			for _, synonym := range meaning.Synonyms {
				if synonym != "" && synonym != word && !synonymsMap[synonym] {
					synonymsMap[synonym] = true
					allSynonyms = append(allSynonyms, synonym)
				}
			}
			for _, antonym := range meaning.Antonyms {
				if antonym != "" && antonym != word && !antonymsMap[antonym] {
					antonymsMap[antonym] = true
					allAntonyms = append(allAntonyms, antonym)
				}
			}
			for _, def := range meaning.Definitions {
				for _, synonym := range def.Synonyms {
					if synonym != "" && synonym != word && !synonymsMap[synonym] {
						synonymsMap[synonym] = true
						allSynonyms = append(allSynonyms, synonym)
					}
				}
				for _, antonym := range def.Antonyms {
					if antonym != "" && antonym != word && !antonymsMap[antonym] {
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

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, "Template execution error", http.StatusInternalServerError)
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
	}
}
