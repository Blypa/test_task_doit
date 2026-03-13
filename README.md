# Travel Advisor

An AI-powered travel recommendation chatbot. Users describe their ideal holiday in plain text and receive tailored destination recommendations backed by real place data.

**Stack:** Go (Gin) · SvelteKit · OpenAI Responses API · OpenTripMap API

---

## How it works

1. The user submits a free-text preference (e.g. *"warm beach holiday in Europe, September, under €2000, with kids"*)
2. The backend calls **OpenAI** to extract structured parameters (destinations, travel month, budget, etc.)
3. For each candidate destination the backend queries **OpenTripMap** to retrieve real nearby attractions
4. A second **OpenAI** call generates grounded recommendations — only using places that actually appear in the retrieved data
5. Each request is stored in-memory as a **Session** (user input · OTM calls · tokens · response time)

---

## Project structure

```
.
├── backend/                   # Go API server
│   ├── cmd/server/main.go     # Entry point
│   ├── config/                # Env-based configuration
│   └── internal/
│       ├── handlers/          # HTTP handlers (chat, sessions)
│       ├── middleware/         # CORS
│       ├── models/            # Shared types (Session, Stats, …)
│       ├── services/          # OpenAI, OpenTripMap, travel orchestration
│       └── storage/           # In-memory session store
│
├── frontend/                  # SvelteKit chat UI
│   └── src/routes/+page.svelte
│
├── eval/                      # Offline evaluation tooling
│   ├── dataset.json           # 10 test travel queries
│   └── run_eval.go            # Evaluation script
│
├── .env.example               # Required environment variables
└── EVALUATION.md              # Evaluation notes
```

---

## Setup

### Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/)

### Environment variables

Copy `.env.example` to `.env` and fill in your keys:

```bash
cp .env.example .env
```

```env
OPENAI_API_KEY=sk-proj-...
OPENTRIPMAP_API_KEY=...

PLANNING_MODEL=gpt-4o-mini     # Model used to extract params and generate recommendations
LLM_JUDGE_MODEL=gpt-4o-mini   # Model used for LLM-as-a-judge evaluation
```

---

## Running the app

### Backend

```bash
cd backend
go mod tidy
go run ./cmd/server
# Listening on :8080
```

### Frontend

```bash
cd frontend
npm install
npm run dev
# Available at http://localhost:5173
```

The frontend proxies `/api/*` requests to the backend, so both must be running.

---

## API endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/health` | Health check |
| `POST` | `/api/v1/chat` | Submit a travel preference, get recommendations |
| `GET` | `/api/v1/sessions` | List all stored sessions |
| `GET` | `/api/v1/sessions/:id` | Get a single session by ID |

### `POST /api/v1/chat`

```json
// Request
{ "message": "warm beach holiday in Europe, September, under €2000, with kids" }

// Response
{ "reply": "## Barcelona, Spain\n..." }
```

Each session stores: user input, extracted travel parameters, all OpenTripMap API calls and responses, LLM token usage, OpenTripMap request count, and total response time.

---

## Evaluation

The `eval/` directory contains an offline evaluation script that:

1. Sends all requests from `dataset.json` to the backend
2. Retrieves all stored sessions
3. Optionally runs **LLM-as-a-judge** scoring on each session (4 binary metrics)
4. Writes a Markdown report with per-session details and aggregate statistics

### Running the eval

```bash
# Start the backend first, then:
cd eval
go run run_eval.go
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-backend` | `http://localhost:8080` | Backend base URL |
| `-run-tests` | `true` | Send dataset requests before retrieving sessions |
| `-judge` | `true` | Run LLM-as-a-judge on each session |
| `-env` | `../.env` | Path to `.env` file (for judge API key and model) |

```bash
# Retrieve and judge existing sessions only (no new requests)
go run run_eval.go -run-tests=false

# Skip judge evaluation
go run run_eval.go -judge=false

# Custom backend
go run run_eval.go -backend=http://example.com:8080
```

### Judge metrics

Each response is scored on four binary (0/1) criteria:

| Metric | Description |
|--------|-------------|
| `fits_user_request` | Response respects all user constraints (budget, vibe, group) |
| `is_grounded` | Every named place exists in the OpenTripMap data — no hallucinations |
| `completed_research` | Data was retrieved for multiple destinations and comparison is acknowledged |
| `valid_reasoning_and_format` | Response is clearly formatted with explicit reasoning |

The report summary shows aggregate scores (e.g. `is_grounded — 8/10`) alongside p50/p90/p99 response times, total and average token usage, and average OpenTripMap requests per session.

> **Note:** Sessions are stored in-memory. Restarting the backend clears all sessions. Always restart the backend before running a fresh evaluation to ensure stats are recorded correctly.
