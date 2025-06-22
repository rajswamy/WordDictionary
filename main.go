package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
)

type DictionaryEntry struct {
	Word      string    `json:"word"`
	Phonetic  string    `json:"phonetic"`
	Phonetics []Phonetic `json:"phonetics"`
	Origin    string    `json:"origin"`
	Meanings  []Meaning `json:"meanings"`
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
	Synonyms   []string `json:"synonyms"`
	Antonyms   []string `json:"antonyms"`
	Example    string   `json:"example"`
}

type PageData struct {
	Word      string
	WordData  []DictionaryEntry
	Synonyms  []string
	Antonyms  []string
	AudioURL  string
	HasAudio  bool
	HasResult bool
	Error     string
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/search", searchHandler).Methods("POST")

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

	data := PageData{HasResult: false}
	tmpl.Execute(w, data)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimSpace(r.FormValue("word"))
	if word == "" {
		http.Error(w, "Word is required", http.StatusBadRequest)
		return
	}

	resp, err := http.Get(fmt.Sprintf("https://api.dictionaryapi.dev/api/v2/entries/en/%s", word))
	if err != nil {
		renderError(w, word, "Failed to fetch word data")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		renderError(w, word, "Word not found")
		return
	}

	var entries []DictionaryEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		renderError(w, word, "Failed to parse word data")
		return
	}

	if len(entries) == 0 {
		renderError(w, word, "No definitions found")
		return
	}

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

	allSynonyms = removeDuplicates(allSynonyms)
	allAntonyms = removeDuplicates(allAntonyms)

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

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Word:      word,
		WordData:  entries,
		Synonyms:  allSynonyms,
		Antonyms:  allAntonyms,
		AudioURL:  audioURL,
		HasAudio:  hasAudio,
		HasResult: true,
	}
	tmpl.Execute(w, data)
}

func renderError(w http.ResponseWriter, word, errorMsg string) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Word:      word,
		Error:     errorMsg,
		HasResult: true,
	}
	tmpl.Execute(w, data)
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