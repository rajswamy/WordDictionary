
# WordWise - Dictionary & Thesaurus Application (Go)

## Overview

WordWise is a fast dictionary and thesaurus web application built with Go. The application fetches word definitions, synonyms, and antonyms from multiple external APIs for comprehensive word data.

## System Architecture

### Backend Architecture
- **Language**: Go 1.23
- **HTTP Server**: Go's built-in `net/http` with Gorilla Mux for routing
- **Template Engine**: Go's `html/template`
- **API Integration**: 
  - Free Dictionary API (definitions, phonetics, etymology)
  - Datamuse API (enhanced synonyms and antonyms)
- **Caching**: In-memory cache with 2-hour TTL
- **Concurrency**: Parallel API calls for improved performance

### Dependencies
- `github.com/gorilla/mux` - HTTP router

## Key Features

### Core Functionality
- Word definition lookup via Free Dictionary API
- Enhanced synonyms and antonyms via Datamuse API
- Concurrent API calls for faster response times
- In-memory caching with automatic expiration
- Pronunciation guides and etymology
- Multiple definitions and parts of speech

### Performance Optimizations
- HTTP connection pooling
- Concurrent API requests
- In-memory caching (2-hour TTL)
- Pre-parsed HTML templates
- Efficient duplicate removal with maps

### User Interface
- Clean, responsive HTML interface
- HTMX for dynamic content loading
- Tailwind CSS for styling
- Tab-based navigation
- Error handling for word not found scenarios

## Deployment

### Development
- **Command**: `go run main.go`
- **Port**: 8080 (configurable via PORT environment variable)

### Production
- **Build**: `go build -o wordwise main.go`
- **Run**: `./wordwise`
- **Target**: Replit autoscale deployment

## File Structure

```
├── main.go              # Main Go application
├── templates/           # HTML templates
│   └── index.html      # Single page application
├── go.mod              # Go module file
├── go.sum              # Go dependencies
└── .replit             # Replit configuration
```

## API Integration

The application integrates with multiple APIs:

### Free Dictionary API
- **Endpoint**: `https://api.dictionaryapi.dev/api/v2/entries/en/{word}`
- **Purpose**: Definitions, phonetics, etymology, basic synonyms/antonyms

### Datamuse API
- **Endpoints**: 
  - `https://api.datamuse.com/words?rel_syn={word}` (synonyms)
  - `https://api.datamuse.com/words?rel_ant={word}` (antonyms)
- **Purpose**: Enhanced synonym and antonym discovery

## Performance Features

- **Concurrent Processing**: API calls are made in parallel using goroutines
- **Connection Pooling**: HTTP client optimized for multiple requests
- **Caching**: Results cached for 2 hours to reduce API calls
- **Memory Efficiency**: Maps used for deduplication and fast lookups
