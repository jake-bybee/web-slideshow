# Web slideshow

The frontend loads photo URLs from `GET /photos`, asks the Go server to refresh
with `GET /refresh`, and loads Immich-shaped asset metadata from
`GET /api/assets/{id}`. The photo-list response is a JSON array of URL strings.
All route paths and the Go server address are configurable in `.env`.

The Go server reads `GO_LISTEN_HOST`, `GO_LISTEN_PORT`, `IN_MEM_PIC_AMT`,
`IMMICH_URL`, `IMMICH_RO_API_KEY`, and optional `FRONTEND_DIR`. It serves the
built frontend from `app/dist`. Photo URLs are Immich preview thumbnails with
the API key in the `apiKey` query parameter so the browser can render them.
Do not put that key in a `VITE_` variable. `backend/openapi.yaml` is the HTTP contract.

Run `pnpm dev` to start the frontend, `pnpm build` to type-check and create a
production build, and `pnpm lint` to lint the source. From `backend`, run
`go run .` after the frontend build.
