# WordWise - Dictionary & Thesaurus Application (Go)

## Overview

WordWise is a simple dictionary and thesaurus web application built with Go. The application allows users to search for word definitions, synonyms, and antonyms using the Free Dictionary API. It features a clean, responsive design with search history tracking.

## System Architecture

### Backend Architecture
- **Language**: Go 1.21
- **HTTP Server**: Go's built-in `net/http` with Gorilla Mux for routing
- **Session Management**: Gorilla Sessions with cookie store
- **Template Engine**: Go's `html/template`
- **API Integration**: Free Dictionary API
- **Storage**: In-memory search history (per session)

### Dependencies
- `github.com/gorilla/mux` - HTTP router
- `github.com/gorilla/sessions` - Session management

## Key Features

### Core Functionality
- Word definition lookup via Free Dictionary API
- Synonyms and antonyms display
- Search history tracking (in-memory, per session)
- Pronunciation guides with audio support
- Etymology and word origins
- Multiple definitions and parts of speech

### User Interface
- Clean, responsive HTML interface
- HTMX for dynamic content loading
- Tailwind CSS for styling
- Tab-based navigation for organized content display
- Error handling for word not found scenarios

## Deployment

### Development
- **Command**: `go run main.go`
- **Port**: 8080 (configurable via PORT environment variable)
- **Hot Reloading**: Manual restart required

### Production
- **Build**: `go build -o wordwise main.go`
- **Run**: `./wordwise`
- **Target**: Replit autoscale deployment

## File Structure

```
├── main.go              # Main Go application
├── templates/           # HTML templates
│   ├── index.html      # Home page
│   ├── word-results.html # Word definition results
│   ├── recent-searches.html # Search history
│   └── error.html      # Error page
├── go.mod              # Go module file
├── go.sum              # Go dependencies
└── .replit             # Replit configuration
```

## API Integration

The application integrates with the Free Dictionary API:
- **Endpoint**: `https://api.dictionaryapi.dev/api/v2/entries/en/{word}`
- **Response**: JSON array of dictionary entries
- **Features**: Definitions, phonetics, synonyms, antonyms, etymology

## Session Management

- Cookie-based sessions using Gorilla Sessions
- In-memory search history storage
- Automatic session ID generation
- Recent searches limited to 10 per session

## Development Notes

- The application uses Go's built-in template engine for server-side rendering
- HTMX is used for dynamic content updates without full page reloads
- Tailwind CSS provides responsive styling
- Error handling includes graceful fallbacks for API failures