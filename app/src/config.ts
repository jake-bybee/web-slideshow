function requiredEnv(name: string, value: string | undefined): string {
  if (!value?.trim()) {
    throw new Error(`Missing required environment variable: ${name}`);
  }
  return value.trim();
}

function integerEnv(
  name: string,
  value: string | undefined,
  minimum = 0,
): number {
  const parsed = Number(value);
  if (
    value === undefined ||
    value.trim() === "" ||
    !Number.isSafeInteger(parsed) ||
    parsed < minimum
  ) {
    throw new Error(
      `Invalid environment variable ${name}: expected an integer >= ${minimum}.`,
    );
  }
  return parsed;
}

const apiBaseUrl = requiredEnv(
  "VITE_GO_API_BASE_URL",
  import.meta.env.VITE_GO_API_BASE_URL,
).replace(/\/+$/, "");

function apiUrl(name: string, path: string | undefined): string {
  const route = requiredEnv(name, path);
  if (!route.startsWith("/")) {
    throw new Error(
      `Invalid environment variable ${name}: expected a path beginning with /.`,
    );
  }
  return `${apiBaseUrl}${route}`;
}

export const appConfig = {
  refreshThreshold: integerEnv(
    "VITE_REFRESH_THRESHOLD",
    import.meta.env.VITE_REFRESH_THRESHOLD,
  ),
  fetchThreshold: integerEnv(
    "VITE_FETCH_THRESHOLD",
    import.meta.env.VITE_FETCH_THRESHOLD,
  ),
  behindBuffer: integerEnv(
    "VITE_BEHIND_BUFFER",
    import.meta.env.VITE_BEHIND_BUFFER,
  ),
  retryCount: integerEnv("VITE_RETRY_COUNT", import.meta.env.VITE_RETRY_COUNT, 1),
  preloadAhead: integerEnv(
    "VITE_PRELOAD_AHEAD",
    import.meta.env.VITE_PRELOAD_AHEAD,
  ),
  fadeMs: integerEnv("VITE_FADE_MS", import.meta.env.VITE_FADE_MS, 1),
  slideshowIntervalMs: integerEnv(
    "VITE_SLIDESHOW_INTERVAL_MS",
    import.meta.env.VITE_SLIDESHOW_INTERVAL_MS,
    1,
  ),
  videoPreloadTimeoutMs: integerEnv(
    "VITE_VIDEO_PRELOAD_TIMEOUT_MS",
    import.meta.env.VITE_VIDEO_PRELOAD_TIMEOUT_MS,
    1,
  ),
  initialPhotoRetryDelayMs: integerEnv(
    "VITE_INITIAL_PHOTO_RETRY_DELAY_MS",
    import.meta.env.VITE_INITIAL_PHOTO_RETRY_DELAY_MS,
  ),
  photoListUrl: apiUrl(
    "VITE_GO_PHOTO_LIST_PATH",
    import.meta.env.VITE_GO_PHOTO_LIST_PATH,
  ),
  refreshUrl: apiUrl(
    "VITE_GO_REFRESH_PATH",
    import.meta.env.VITE_GO_REFRESH_PATH,
  ),
  metadataUrl: apiUrl(
    "VITE_GO_METADATA_PATH",
    import.meta.env.VITE_GO_METADATA_PATH,
  ),
  upcomingUrl: apiUrl(
    "VITE_GO_UPCOMING_PATH",
    import.meta.env.VITE_GO_UPCOMING_PATH,
  ),
};
