/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_REFRESH_THRESHOLD: string;
  readonly VITE_FETCH_THRESHOLD: string;
  readonly VITE_BEHIND_BUFFER: string;
  readonly VITE_RETRY_COUNT: string;
  readonly VITE_PRELOAD_AHEAD: string;
  readonly VITE_FADE_MS: string;
  readonly VITE_SLIDESHOW_INTERVAL_MS: string;
  readonly VITE_VIDEO_PRELOAD_TIMEOUT_MS: string;
  readonly VITE_GO_API_BASE_URL: string;
  readonly VITE_GO_PHOTO_LIST_PATH: string;
  readonly VITE_GO_REFRESH_PATH: string;
  readonly VITE_GO_METADATA_PATH: string;
  readonly VITE_INITIAL_PHOTO_RETRY_DELAY_MS: string;
}
