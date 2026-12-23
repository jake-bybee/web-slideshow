# Web slideshow

The frontend loads photo URLs from `GET /photos`, asks the Go server to refresh
with `GET /refresh`, and loads Immich-shaped asset metadata from
`GET /api/assets/{id}`. The photo-list response is a JSON array of URL strings.
All route paths and the Go server address are configurable in `.env`.

The Go server also reads `GO_LISTEN_HOST`, `GO_LISTEN_PORT`, `IN_MEM_PIC_AMT`,
`IMMICH_URL`, and `IMMICH_RO_API_KEY` from its environment. Keep the Immich API
key server-side; do not expose it through a `VITE_` variable.

Run `pnpm dev` to start the frontend, `pnpm build` to type-check and create a
production build, and `pnpm lint` to lint the source.
