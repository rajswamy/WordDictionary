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
)

type WordDefinition struct {
	Word      string     `json:"word"`
	Phonetic  string     `json:"phonetic"`
	Phonetics []Phonetic `json:"phonetics"`
	Origin    string     `json:"origin"`
	Meanings  []Meaning  `json:"meanings"`
}

type Phonetic struct {
	Text  string `json:"text"`
	Audio string `json:"audio"`
}

type Meaning struct {
	PartOfSpeech string       `json:"partOfSpeech"`
	Definitions  []Definition `json:"definitions"`
	Synonyms     []string     `json:"synonyms"`
	Antonyms     []string     `json:"antonyms"`
}

type Definition struct {
	Definition string   `json:"definition"`
	Example    string   `json:"example"`
	Synonyms   []string `json:"synonyms"`
	Antonyms   []string `json:"antonyms"`
}

type SearchHistory struct {
	ID         int       `json:"id"`
	Word       string    `json:"word"`
	SearchedAt time.Time `json:"searched_at"`
}

type App struct {
	tmpl          *template.Template
	searchHistory []SearchHistory
}

func main() {
	app := &App{
		searchHistory: make([]SearchHistory, 0),
	}

	// Parse templates
	app.tmpl = template.Must(template.ParseGlob("templates/*.html"))

	// Routes
	http.HandleFunc("/", app.homeHandler)
	http.HandleFunc("/search", app.searchHandler)
	http.HandleFunc("/word/", app.wordResultsHandler)
	http.HandleFunc("/api/recent-searches", app.recentSearchesHandler)
	
	// Static files
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	fmt.Printf("WordWise server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func (app *App) homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	data := struct {
		Title string
	}{
		Title: "WordWise - Dictionary & Thesaurus",
	}
	
	app.tmpl.ExecuteTemplate(w, "index.html", data)
}

func (app *App) searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	word := strings.TrimSpace(r.FormValue("word"))
	if word == "" {
		http.Error(w, "Word is required", http.StatusBadRequest)
		return
	}

	// Save to search history
	app.saveSearchHistory(word)

	// Redirect to word results
	http.Redirect(w, r, "/word/"+word, http.StatusSeeOther)
}

func (app *App) wordResultsHandler(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimPrefix(r.URL.Path, "/word/")
	if word == "" {
		http.NotFound(w, r)
		return
	}

	// Fetch word definition from Free Dictionary API
	wordData, err := app.fetchWordDefinition(word)
	if err != nil {
		// Handle word not found
		data := struct {
			Word  string
			Error string
		}{
			Word:  word,
			Error: "Word not found. Please try another word.",
		}
		app.tmpl.ExecuteTemplate(w, "error.html", data)
		return
	}

	// Process synonyms and antonyms
	synonyms := app.extractSynonyms(wordData)
	antonyms := app.extractAntonyms(wordData)

	data := struct {
		Word      string
		WordData  []WordDefinition
		Synonyms  []string
		Antonyms  []string
		HasAudio  bool
		AudioURL  string
	}{
		Word:     word,
		WordData: wordData,
		Synonyms: synonyms,
		Antonyms: antonyms,
	}

	// Find first available audio URL
	for _, def := range wordData {
		for _, phonetic := range def.Phonetics {
			if phonetic.Audio != "" {
				data.HasAudio = true
				data.AudioURL = phonetic.Audio
				break
			}
		}
		if data.HasAudio {
			break
		}
	}

	app.tmpl.ExecuteTemplate(w, "word-results.html", data)
}

func (app *App) recentSearchesHandler(w http.ResponseWriter, r *http.Request) {
	searches, err := app.getRecentSearches(5)
	if err != nil {
		http.Error(w, "Failed to fetch recent searches", http.StatusInternalServerError)
		return
	}

	data := struct {
		Searches []SearchHistory
	}{
		Searches: searches,
	}

	app.tmpl.ExecuteTemplate(w, "recent-searches.html", data)
}

func (app *App) fetchWordDefinition(word string) ([]WordDefinition, error) {
	url := fmt.Sprintf("https://api.dictionaryapi.dev/api/v2/entries/en/%s", word)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("word not found")
	}

	var definitions []WordDefinition
	if err := json.NewDecoder(resp.Body).Decode(&definitions); err != nil {
		return nil, err
	}

	return definitions, nil
}

func (app *App) extractSynonyms(wordData []WordDefinition) []string {
	synonymSet := make(map[string]bool)
	
	for _, def := range wordData {
		for _, meaning := range def.Meanings {
			// Add synonyms from meaning level
			for _, synonym := range meaning.Synonyms {
				if synonym != "" {
					synonymSet[synonym] = true
				}
			}
			
			// Add synonyms from definition level
			for _, definition := range meaning.Definitions {
				for _, synonym := range definition.Synonyms {
					if synonym != "" {
						synonymSet[synonym] = true
					}
				}
			}
		}
	}
	
	var synonyms []string
	for synonym := range synonymSet {
		synonyms = append(synonyms, synonym)
	}
	
	return synonyms
}

func (app *App) extractAntonyms(wordData []WordDefinition) []string {
	antonymSet := make(map[string]bool)
	
	for _, def := range wordData {
		for _, meaning := range def.Meanings {
			// Add antonyms from meaning level
			for _, antonym := range meaning.Antonyms {
				if antonym != "" {
					antonymSet[antonym] = true
				}
			}
			
			// Add antonyms from definition level
			for _, definition := range meaning.Definitions {
				for _, antonym := range definition.Antonyms {
					if antonym != "" {
						antonymSet[antonym] = true
					}
				}
			}
		}
	}
	
	var antonyms []string
	for antonym := range antonymSet {
		antonyms = append(antonyms, antonym)
	}
	
	return antonyms
}

func (app *App) saveSearchHistory(word string) {
	// Add to in-memory search history
	search := SearchHistory{
		ID:         len(app.searchHistory) + 1,
		Word:       word,
		SearchedAt: time.Now(),
	}
	app.searchHistory = append(app.searchHistory, search)
	
	// Keep only last 10 searches
	if len(app.searchHistory) > 10 {
		app.searchHistory = app.searchHistory[len(app.searchHistory)-10:]
	}
}

func (app *App) getRecentSearches(limit int) ([]SearchHistory, error) {
	// Return recent searches from memory
	searches := make([]SearchHistory, 0)
	
	// Get last 'limit' searches in reverse order
	start := len(app.searchHistory) - limit
	if start < 0 {
		start = 0
	}
	
	for i := len(app.searchHistory) - 1; i >= start; i-- {
		searches = append(searches, app.searchHistory[i])
	}
	
	return searches, nil
}