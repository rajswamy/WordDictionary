# WordWise - Dictionary & Thesaurus Application (Go & Python)

WordWise is a fast dictionary and thesaurus experience built originally in Go and extended with a single-file Python service. Both variants fetch word definitions, synonyms, and antonyms from external APIs, add caching and concurrency for snappy lookups, and share the same HTMX-driven flow so users can search, click synonyms/antonyms, and walk backward or forward through their history.

## Go Backend (primary)
- **Stack**: Go 1.23, Gorilla Mux router, `html/template` views (`templates/index.html`).
- **Performance**: In-memory cache (2h TTL), pooled HTTP client, concurrent API fan-out, deduplicated synonym/antonym lists.
- **UI**: HTMX-enhanced page with tabs, pronunciation, origin, and session history controls.

## Python Single-File Service
- **Stack**: Flask, Requests with a pooled adapter, ThreadPoolExecutor, Jinja templates (`templates/index_python.html`).
- **Parity Features**: Same HTMX interactions, cached history/back/forward controls, deduplicated results, and shared API integrations.
- **Usage**: Useful when experimenting without the Go toolchain; mirrors the Go behavior while keeping deployment lightweight.

## API Integration
- **Free Dictionary API** `https://api.dictionaryapi.dev/api/v2/entries/en/{word}` for the canonical definitions, phonetics, and etymology.
- **Datamuse API** `https://api.datamuse.com/words?rel_syn={word}` / `rel_ant={word}` for richer synonym and antonym sets.
- Both services are called in parallel, merged, deduped, and cached for two hours to limit network chatter.

## Running Locally
### Go application (default port 8080)
```bash
# install modules (first run only)
go mod download

# run with the default template (templates/index.html)
go run main.go

# override the port if necessary
PORT=9090 go run main.go
```

### Python application (default port 8088)
```bash
# optional: create a virtual environment
python3 -m venv .venv
source .venv/bin/activate

# install dependencies
pip install flask requests urllib3

# run the mirrored HTMX experience (templates/index_python.html)
python app.py

# customize the exposed port
PORT=9091 python app.py
```

Both services listen on `0.0.0.0` so they are reachable from Replit, localhost, or containerized workflows. Point your browser to `http://localhost:<port>` and use the search box; synonym/antonym clicks issue HTMX requests that keep history in sync across the UI controls.

## Project Structure
```
├── main.go                # Go backend
├── app.py                 # Flask single-file backend
├── templates/
│   ├── index.html         # Go template
│   └── index_python.html  # Python template
├── go.mod / go.sum        # Go dependencies
├── README.md              # This document
└── replit.md              # Original Replit write-up (source for this README)
```

## Deployment Notes
- Build Go binary with `go build -o wordwise main.go` for production or Replit autoscale.
- The Python file can be served via any WSGI-friendly runtime (Gunicorn, Replit web server) with `PORT` configured.
- Caching and HTTP pooling reduce API pressure, but consider setting your own Datamuse/Free Dictionary mirrors for heavier workloads.
