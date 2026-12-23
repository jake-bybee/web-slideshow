FROM node:22-bookworm AS frontend
WORKDIR /src/app
RUN corepack enable && corepack prepare pnpm@10.15.0 --activate
COPY app/package.json app/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY app/ ./
ARG VITE_GO_API_BASE_URL=http://127.0.0.1:8080
ENV VITE_GO_API_BASE_URL=$VITE_GO_API_BASE_URL \
    VITE_GO_PHOTO_LIST_PATH=/photos \
    VITE_GO_REFRESH_PATH=/refresh \
    VITE_GO_METADATA_PATH=/api/assets \
    VITE_GO_UPCOMING_PATH=/doorbell/upcoming \
    VITE_REFRESH_THRESHOLD=5 \
    VITE_FETCH_THRESHOLD=8 \
    VITE_BEHIND_BUFFER=2 \
    VITE_RETRY_COUNT=3 \
    VITE_PRELOAD_AHEAD=2 \
    VITE_FADE_MS=400 \
    VITE_SLIDESHOW_INTERVAL_MS=8000 \
    VITE_VIDEO_PRELOAD_TIMEOUT_MS=8000 \
    VITE_INITIAL_PHOTO_RETRY_DELAY_MS=500
RUN pnpm build

FROM golang:1.27.5-bookworm AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /slideshow .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /slideshow /slideshow
COPY --from=frontend /src/app/dist /app/dist
ENV FRONTEND_DIR=/app/dist \
    GO_LISTEN_HOST=0.0.0.0 \
    GO_LISTEN_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/slideshow"]
