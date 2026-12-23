import type { Dispatch, MutableRefObject, SetStateAction } from "react";
import { appConfig } from "../config";

async function getPhotoList(): Promise<string[]> {
  const response = await fetch(appConfig.photoListUrl);
  if (!response.ok) {
    throw new Error(`Photo list request failed with status ${response.status}`);
  }

  const photos: unknown = await response.json();
  if (
    !Array.isArray(photos) ||
    !photos.every((photo: unknown) => typeof photo === "string")
  ) {
    throw new Error("Photo list response must be an array of URLs");
  }
  return photos;
}

async function requestRefresh(): Promise<void> {
  const response = await fetch(appConfig.refreshUrl);
  if (!response.ok) {
    throw new Error(`Photo refresh failed with status ${response.status}`);
  }
}

function wait(delayMs: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, delayMs));
}

export async function initializePhotoList(
  setPhotos: Dispatch<SetStateAction<string[]>>,
  retryCount: number,
): Promise<void> {
  let lastError: unknown;
  for (let attempt = 0; attempt <= retryCount; attempt++) {
    try {
      const photos = await getPhotoList();
      if (photos.length > 0) {
        setPhotos(photos);
        return;
      }
      if (attempt < retryCount) {
        await requestRefresh();
        await wait(appConfig.initialPhotoRetryDelayMs);
      }
    } catch (err) {
      lastError = err;
      if (attempt < retryCount) {
        await wait(appConfig.initialPhotoRetryDelayMs);
      }
    }
  }

  if (lastError instanceof Error) throw lastError;
  throw new Error("No photos were returned after the configured retries");
}

export function refreshPhotos(
  isRefreshing: MutableRefObject<boolean>,
): void {
  void requestRefresh()
    .catch((err: unknown) => {
      console.error("Photo refresh failed:", err);
    })
    .finally(() => {
      isRefreshing.current = false;
    });
}

export async function insertUpcomingPhotos(
  idx: number,
  preloadAhead: number,
  setPhotos: Dispatch<SetStateAction<string[]>>,
  preload: (url: string) => Promise<boolean>,
): Promise<void> {
  let response: Response;
  try {
    response = await fetch(appConfig.upcomingUrl);
  } catch {
    return;
  }
  if (!response.ok) return;
  const photos: unknown = await response.json();
  if (!Array.isArray(photos) || photos.length === 0) return;
  const urls = photos.filter((photo: unknown): photo is string => typeof photo === "string");
  const ready: string[] = [];
  for (const url of urls) {
    if (await preload(url)) ready.push(url);
  }
  if (ready.length === 0) return;

  setPhotos((prev) => {
    const insert = ready.filter((url) => !prev.includes(url));
    if (insert.length === 0) return prev;
    const at = Math.min(prev.length, Math.max(0, idx + preloadAhead + 1));
    return [...prev.slice(0, at), ...insert, ...prev.slice(at)];
  });
}

export function refetchPhotos(
  photos: string[],
  idx: number,
  setPhotos: Dispatch<SetStateAction<string[]>>,
  setIdx: Dispatch<SetStateAction<number>>,
  isFetching: MutableRefObject<boolean>,
  behindBuffer: number,
): void {
  isFetching.current = true;
  void (async () => {
    try {
      const newPhotos = await getPhotoList();
      if (newPhotos.length === 0) return;

      const combined = [...photos, ...newPhotos];
      const trimAmount = Math.max(0, idx - behindBuffer);
      setPhotos(trimAmount > 0 ? combined.slice(trimAmount) : combined);
      if (trimAmount > 0) {
        setIdx((currentIdx) => Math.max(0, currentIdx - trimAmount));
      }
    } catch (err) {
      console.error("Photo list request failed:", err);
    } finally {
      isFetching.current = false;
    }
  })();
}
