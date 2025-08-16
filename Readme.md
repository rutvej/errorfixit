# AI-Powered Error Insight & Auto-Fix Dashboard

There is a small Go-based CLI bundled at `cli/errorfixit`. Build or run it with `go run`.

Commands:

- `push <api_url> <message> <stack>` — POST a log to the API
- `push-file <api_url> <file>` — read JSON from `<file>` and POST to `/log`
- `login <api_url> <username> <password>` — performs a login and prints a JWT token
- `delete <api_url> <id> <token>` — delete a log by ID using provided JWT token

Example usage:

```bash
# push a simple log
go run ./cli/errorfixit push http://localhost:8090 "panic: nil pointer" "main.go:23"

# login and save token (prints token)
go run ./cli/errorfixit login http://localhost:8090 demo password

# delete a log (replace <TOKEN> with the printed token)
go run ./cli/errorfixit delete http://localhost:8090 5 <TOKEN>
```
   - Background process (Go) that consumes tasks from the queue
   - Runs deeper LLM analysis
   - Optionally triggers auto-fix flow

3. **Frontend (React)**
   - Minimal dashboard: list logs, show analysis, buttons for fix flow
   - Connects to backend API
   - Can be served by backend or run separately

4. **Database**
   - PostgreSQL schema:
     - `errors` table (id, message, stacktrace, status, resolution)
     - `tasks` table (id, type, payload, status)

5. **LLM Integration**
   - Local: Ollama (e.g., llama3)
   - Remote: OpenAI API (optional)

---

## Setup

# AI-Powered Error Insight & Auto-Fix Dashboard

This repo is a runnable, local development example that shows how to collect error logs, run LLM-powered analysis, and display results in a small React dashboard. It is intentionally opinionated for local/dev use only.

## Quick checklist before publishing
- Ensure no secrets are committed (check `.env`, `*.pem`, `*.key`, or other credential files)
- Add any secrets to a secure secret manager (Vault, GitHub Secrets, or CI secrets) before pushing
- Keep `.env` in `.gitignore` (this repo already ignores `.env`)
- Rotate/set strong passwords and API keys for production (do not use defaults)

## Architecture (short)
- Backend: Go (Gin) — receives logs, enqueues jobs, can perform synchronous analysis
- Worker: Go — BRPOP worker that runs deeper analysis and writes resolution back to DB
- Frontend: React + Vite — dashboard to view logs and trigger fixes
- Queue / Storage: Redis (queue), PostgreSQL (persistence)
- LLM: Local Ollama (recommended for on-prem dev) with optional OpenAI fallback

## Local setup (fast)
1. Copy or create a `.env` locally (do not commit it). Example (`.env` is ignored by the repo):

```properties
# Database
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=errorfix

# Redis
REDIS_ADDR=redis:6379

# Backend
BACKEND_PORT=8090

# LLM (optional)
OPENAI_API_KEY=
OLLAMA_URL=http://ollama:11434
OLLAMA_MODEL=llama2
```

2. Start services with Docker Compose:

```bash
docker-compose up -d --build
```

3. Wait for services to be healthy. If using Ollama, pull the model inside the Ollama container:

```bash
docker-compose exec ollama ollama pull ${OLLAMA_MODEL:-llama2}
```

4. Run the smoke test (basic end-to-end):

```bash
./scripts/smoke.sh
```

## Simple curl examples

Create a log (POST /log):

```bash
curl -sS -X POST "http://localhost:8090/log" \
   -H "Content-Type: application/json" \
   -d '{"message":"Example error from curl","stacktrace":"main.go:123\nother.go:45"}'
```

List logs (GET /logs):

```bash
# NOTE: the dashboard endpoints are protected and require a valid JWT token
curl -sS -H "Authorization: Bearer <JWT_TOKEN>" "http://localhost:8090/logs"
```

Get a single log (example id 1):

```bash
curl -sS -H "Authorization: Bearer <JWT_TOKEN>" "http://localhost:8090/logs/1"
```

## Security & secrets guidance (before you push to public git)
- Do not commit `.env` or real credentials. This repo defaults to weak local credentials (postgres/postgres) for convenience — rotate before production.
- If you already committed secrets, rotate them immediately and remove them from git history (use `git filter-repo` or GitHub's secret scanning tools). See next steps below.
- Use CI/CD secrets (GitHub Actions secrets, GitLab variables) or an external secret manager for production credentials and API keys.

## Git integration (recommended steps)
1. Initialize a repo and add a remote (if not already):

```bash
git init
git add .
git commit -m "initial commit"
git remote add origin git@github.com:<your-org>/<your-repo>.git
git push -u origin main
```

2. Protect secrets: ensure `.env` is in `.gitignore` (already present). If you have an accidental secret commit, do not push; instead remove it from history and rotate keys.

3. Add CI to run tests/lint on push (GitHub Actions example): create a workflow that builds your backend and worker and runs basic smoke tests.

## Jira integration (next steps / ideas)
- Use the worker to create a Jira ticket when a log is marked `analyzed` (proposal):
   - Add a small Jira client in the worker that uses Jira REST API and creates an issue with summary, stacktrace, and suggested resolution.
   - Store the Jira API token in environment/secret manager, not in repo.
   - Optionally add a config file to map projects/issue types for your org.

Minimal approach (concept): in `worker/processJob` after analysis succeed, call a function like `createJiraIssue(cfg, log)` that POSTs to `https://your-domain.atlassian.net/rest/api/3/issue` with basic fields.

## What I checked for secrets
- `.env` present but contains only local defaults; `OPENAI_API_KEY` is empty.
- `.gitignore` includes `.env` (good).
- No `*.pem`, `*.key`, `id_rsa`, or obvious long API tokens were found in source files.

If you want, I can run a stricter secret scan (regex + entropy checks) before you push.

## Next recommended tasks
1. Add a small readiness gate for Ollama before enqueuing jobs (worker/backends retry exist but gating is deterministic).
2. Add CI workflow that builds images and runs `./scripts/smoke.sh` and fails on regressions.
3. Add a Jira plugin (worker side) or webhook to create issues for analyzed errors.
4. Add logging and monitoring: expose /metrics and use Prometheus + Grafana for observability.
5. Create a `CONTRIBUTING.md` and `SECURITY.md` with publishing instructions and responsible disclosure process.

## Remaining work from requested feature set
The project has been extended; below is a concise status mapping to your original feature list and clear next steps to finish and validate remaining work.

Status checklist (Done / Partial / Pending)
- GitHub PR integration — Partial
   - Done: worker helpers exist to locate files and call the GitHub REST API to create refs/files/PRs (`worker/integrations.go`).
   - Pending: per-user opt-in (dry-run vs create), live end-to-end validation. Requires `GITHUB_TOKEN` and `GITHUB_REPO` to test.

- Jira & Slack integration — Partial
   - Done: helper functions implemented to create Jira issues and post Slack webhooks; backend/worker include calls and tests mock these endpoints.
   - Pending: provide real `JIRA_HOST`, `JIRA_EMAIL`, `JIRA_TOKEN`, and `SLACK_WEBHOOK_URL` in CI or env to validate behavior.

- CLI tool (`cli/errorfixit`) — Partial
   - Done: skeleton CLI exists with commands for push/delete and token-based auth support.
   - Pending: add auth and integration tests, finalize UX and error handling.

- Dashboard & Settings UI — Partial
   - Done: login and register pages, settings panel, and prompt customization are implemented in the frontend (`frontend/src/*`).
   - Pending: responsive polishing, error frequency visualization (charts), accessibility review, and minor wiring for some settings fields.

- User authentication (JWT, multi-user) — Done
   - Backend endpoints `/auth/register` and `/auth/login` use bcrypt + JWT. Protected routes use `AuthMiddleware()`.

- Tests & CI — Partial
   - Done: initial unit/integration tests added for backend and frontend; CI workflow updated to run separate backend/frontend jobs (`.github/workflows/ci.yml`).
   - Pending: expand tests to cover worker PR flow, CLI flows, and reach 80%+ coverage. Some integration tests are behind the `integration` build tag.

Notes about LLM/Ollama
- Per your instruction, LLM/Ollama code is left intact. The worker and backend perform server-side assembly of streamed LLM chunks so the UI does not receive raw NDJSON chunks.

Environment variables (keys used by the project)
- Database / Redis
   - POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, DATABASE_URL
   - REDIS_ADDR
- Backend / app
   - PORT (backend port), JWT_SECRET
- LLM (optional)
   - OLLAMA_URL, OLLAMA_MODEL, OPENAI_API_KEY
- Integrations (provide these to CI or local env for live testing)
   - GITHUB_TOKEN, GITHUB_REPO (owner/repo)
   - JIRA_HOST, JIRA_EMAIL, JIRA_TOKEN, JIRA_PROJECT
   - SLACK_WEBHOOK_URL

How to run tests and validate locally
- Run backend unit tests (fast):
   cd backend
   go test ./...

- Run backend integration tests (requires sqlite driver and network access) — these are tagged `integration`:
   cd backend
   go test -tags=integration ./...

   Note: if your host Go toolchain has issues, run tests inside the official Go container to avoid environment problems:
   docker run --rm -v "$PWD":/src -w /src golang:1.20 bash -lc 'go test ./...'

- Run frontend tests/build:
   cd frontend
   npm ci
   npm test        # runs vitest
   npm run build   # production build (Vite)

- Run the full stack locally using Docker Compose (recommended):
   docker-compose up -d --build
   # optional: pull Ollama model inside container
   docker-compose exec ollama ollama pull ${OLLAMA_MODEL:-llama2}

CI / validation
- Add the integration secrets to your repository CI settings (GitHub Actions secrets):
   GITHUB_TOKEN, GITHUB_REPO, JIRA_TOKEN, JIRA_EMAIL, JIRA_HOST, SLACK_WEBHOOK_URL
- Push to the repository and open a PR — the CI workflow will run frontend and backend jobs and report results.

Next safe items I can implement (pick one)
1) Worker PR dry-run toggle + mocked tests: add a per-user settings toggle (enable_pr) and make worker produce a preview when disabled; add tests that mock GitHub so CI can validate without creating real PRs. (Recommended)
2) Protect dashboard data and require auth for GET /logs: change backend to require `AuthMiddleware()` for sensitive endpoints and update frontend to handle 401 flows.
3) Expand tests to cover CLI and worker (mock HTTP for GitHub/Jira/Slack) and aim for 80% coverage.

If you want me to proceed before your session ends, say which of the three items above to implement next (I recommend #1). I will implement it and add mocked tests so CI can validate without external credentials.

## How to finish and validate
1. Add required secrets to CI (GitHub Actions secrets): `GITHUB_TOKEN`, `GITHUB_REPO`, `JIRA_TOKEN`, `JIRA_EMAIL`, `JIRA_HOST`, `SLACK_WEBHOOK_URL`.
2. Enable the `integration` tests when desired: run `go test -tags=integration ./...` in `backend` (requires sqlite driver present).
3. Optionally run the worker dry-run flow locally by setting `GITHUB_REPO` and `GITHUB_TOKEN` to a test repository and enabling PR creation in settings once implemented.

If you want, I can implement the dry-run opt-in toggle for PR creation next, and add mocked worker tests for the PR flow so CI can validate without creating real PRs.

## How I verified safety
- Confirmed `.env` is ignored and contains no live API keys in the repository.
- Searched common token names (`API_KEY`, `PASSWORD`, `PRIVATE KEY`, etc.) and found only local defaults.

## Files changed
- `Readme.md` — improved docs, curl examples, security guidance, and next steps.

---

If you want, I can also:
- Add a pre-push git hook that prevents committing `.env` or large files.
- Add a GitHub Actions workflow for builds + smoke tests.
- Implement the Jira create-issue example in the worker (needs Jira API token provided via secrets).

Tell me which of the suggested items you want me to implement next and I will apply the changes.

## Optional: enable local git hooks
This repo includes a simple pre-push hook at `.githooks/pre-push` that blocks pushing a tracked `.env` file and large files (>5MB).
To enable the hook locally:

```bash
# from repo root
git config core.hooksPath .githooks
```

Once enabled, the hook runs on local pushes.

