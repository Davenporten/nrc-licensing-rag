# NRC Licensing RAG

A production-grade AI system for analyzing Nuclear Regulatory Commission (NRC) Combined License (COL) applications. Built to identify regulatory gaps, assess FSAR section strength, and predict Requests for Additional Information (RAIs) before NRC review.

## What It Does

Nuclear power plant operators must submit a Combined License Application (COLA) — a massive document demonstrating compliance with thousands of NRC requirements across the Standard Review Plan (SRP), 10 CFR regulations, and Regulatory Guides. This system automates the most time-consuming parts of that process:

- **Gap Analysis** — Compares FSAR sections against NRC SRP acceptance criteria to identify missing or insufficient content
- **Strength Assessment** — Scores FSAR sections on regulatory completeness, technical depth, and precedent alignment
- **RAI Prediction** — Retrieves historically similar RAIs from precedent data to predict what NRC reviewers will ask
- **Regulation Retrieval** — Vector search across 3,200+ ingested NRC documents (NUREG-0800, 10 CFR Parts 20/50/51/52/72/73/100, Regulatory Guides)

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   React / TS    │────▶│    Go REST API   │────▶│    ChromaDB     │
│   (Vite + TQ)   │     │   (chi router)   │     │  Vector Store   │
└─────────────────┘     └────────┬────────┘     └─────────────────┘
                                  │
                    ┌─────────────┼─────────────┐
                    ▼             ▼             ▼
               Claude API    OpenAI API    PostgreSQL
               (analysis)   (embeddings)   (orgs/jobs)
```

**Backend:** Go, chi router, async job pattern (POST → 202 + job_id, poll for result)

**Frontend:** React, TypeScript, Vite, Tailwind CSS, shadcn/ui, TanStack Query, React Router

**Vector Store:** ChromaDB with OpenAI `text-embedding-3-small` embeddings

**LLM:** Anthropic Claude (configurable; Ollama supported for local use)

**Auth:** Auth0 (PKCE flow), JWT middleware with dev bypass mode

**Infra:** Docker Compose for local dev; production-ready for ECS + RDS + CloudFront

## Regulatory Corpus

~3,200 NRC documents ingested into ChromaDB:

| Source | Count |
|--------|-------|
| NUREG-0800 (SRP) chapters 1–19 | 2,436 sections |
| 10 CFR Parts 20, 50, 51, 52, 72, 73, 100 | ~504 sections |
| Regulatory Guide Division 1 (1.1–1.262) | 242 guides |
| Regulatory Guide Division 4 (4.1–4.28) | 27 guides |
| **Total** | **~3,209 documents** |

A pre-built dataset of all 37,734 embedded chunks is available on Hugging Face: [davenporten/nrc-regulatory-embeddings](https://huggingface.co/datasets/davenporten/nrc-regulatory-embeddings)

## Project Structure

```
├── backend/
│   ├── cmd/server/          # Entry point, wiring
│   ├── internal/
│   │   ├── adapter/         # LLM, embedding, vectorstore, storage implementations
│   │   ├── api/             # HTTP handlers, routes, DTOs, middleware
│   │   ├── auth/            # JWT middleware, Auth0 integration
│   │   ├── domain/          # Core models and domain errors
│   │   └── service/         # Business logic (analysis, strength, ingestion, jobs)
│   └── pkg/
│       ├── chunking/        # Document chunking strategies
│       └── pdfextract/      # PDF text extraction
├── frontend/
│   └── src/
│       ├── components/      # AuthProvider, FileUpload, JobPoller, results UI
│       ├── hooks/           # useAuth, useJob, useAnalysis, useAssessment
│       ├── lib/             # Typed API client, types, utils
│       └── pages/           # Login, Dashboard, Analyze, Assess, Team
├── regulations/
│   ├── cfr/                 # 10 CFR sections as structured JSON
│   ├── srp/                 # NUREG-0800 SRP sections
│   ├── reg_guides/          # NRC Regulatory Guide text
│   └── scripts/             # Python ingestion scripts for ChromaDB
└── scripts/                 # Shell scripts for ingestion workflows
```

## Running Locally

### Prerequisites

- Docker and Docker Compose
- Anthropic API key
- OpenAI API key (for embeddings)

### Setup

```bash
# Clone and configure
git clone https://github.com/yourusername/nrc-licensing-rag
cd nrc-licensing-rag

cp backend/.env.example backend/.env
# Edit backend/.env — add ANTHROPIC_API_KEY and OPENAI_API_KEY

cp frontend/.env.example frontend/.env
# Edit frontend/.env — add Auth0 config or leave defaults for dev mode

# Start everything
docker-compose up
```

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- ChromaDB: http://localhost:8000

### Dev Mode (no auth required)

Set in `backend/.env`:
```
AUTH_ENABLED=false
AUTH_DEV_MODE=true
```

The backend injects mock claims so all endpoints work without a JWT.

### Ingest Regulations

With ChromaDB running:

```bash
cd regulations/scripts
pip install -r requirements.txt

python ingest_10cfr.py        # 10 CFR parts
python ingest_reg_guides.py   # Regulatory Guides
```

Or restore from the pre-built snapshot (see Hugging Face link above).

## API Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/analyze` | Submit FSAR section for gap analysis → returns `job_id` |
| GET | `/api/v1/jobs/:id` | Poll job status and result |
| POST | `/api/v1/assess` | Submit FSAR section for strength assessment → returns `job_id` |
| POST | `/api/v1/ingest` | Ingest a document into the vector store |
| GET | `/api/v1/retrieve` | Vector search across ingested regulations |
| GET | `/api/v1/org` | Get current user's organization |
| POST | `/api/v1/org` | Create organization |
| POST | `/api/v1/org/invite` | Invite team member |

All analysis endpoints are async: POST returns `202 Accepted` with a `job_id`, poll `/api/v1/jobs/:id` until `status: "completed"`.

## Key Design Decisions

**Async job pattern** — LLM calls can take 10–30 seconds. Every analysis endpoint returns immediately with a job ID; a worker pool processes jobs in the background. Frontend polls at 2s intervals via `useJob` hook.

**Repository interfaces** — All storage, LLM, embedding, and vector store adapters implement interfaces. Swap ChromaDB for Pinecone, Claude for Ollama, or file storage for Postgres without touching business logic.

**Dev mode auth bypass** — `AUTH_DEV_MODE=true` injects mock JWT claims so the full API is usable without Auth0, making local development and testing straightforward.

**Chunking strategy interface** — Document chunking is pluggable: `FixedWindow` (default), `SectionAware`, and `Adaptive` strategies are defined; swap via config.

## License

MIT
