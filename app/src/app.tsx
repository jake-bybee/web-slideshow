import { useState, useEffect, useRef, useCallback } from "react";
import Slideshow from "./Slideshow";
import {
  initializePhotoList,
  insertUpcomingPhotos,
  refetchPhotos,
  refreshPhotos,
} from "./helpers/go_api";
import { isVideoUrl } from "./helpers/media_type";
import { appConfig } from "./config";

function App() {
  const [photos, setPhotos] = useState<string[]>([]);
  const [idx, setIdx] = useState(0);
  const isRefreshing = useRef(false);
  const isFetching = useRef(false);
  const refreshedRef = useRef(false);
  const idxRef = useRef(idx);
  idxRef.current = idx;
  const [loading, setLoading] = useState(true);

  const preloadUrl = useCallback(
    (url: string, onError: () => void, onReady?: () => void) => {
      if (isVideoUrl(url)) {
        const video = document.createElement("video");
        video.preload = "metadata";
        video.muted = true;
        video.playsInline = true;

        let settled = false;
        let timeoutId = 0;

        const cleanup = () => {
          window.clearTimeout(timeoutId);
          video.onloadedmetadata = null;
          video.oncanplay = null;
          video.onerror = null;
          video.onstalled = null;
          video.onabort = null;
          video.pause();
          video.src = "";
          video.load();
        };

        const finish = (ok: boolean) => {
          if (settled) return;
          settled = true;
          cleanup();
          if (ok) onReady?.();
          else onError();
        };

        timeoutId = window.setTimeout(
          () => finish(false),
          appConfig.videoPreloadTimeoutMs,
        );

        const markReady = () => {
          void video
            .play()
            .then(() => {
              video.pause();
              finish(true);
            })
            .catch((err: unknown) => {
              // Autoplay rejection still means the file can decode.
              const playable =
                err instanceof DOMException && err.name === "NotAllowedError";
              finish(playable);
            });
        };

        video.onloadedmetadata = markReady;
        video.oncanplay = markReady;
        video.onerror = () => finish(false);
        video.onstalled = () => finish(false);
        video.onabort = () => finish(false);
        video.src = url;
        video.load();
        return;
      }

      const img = new Image();
      let settled = false;
      const timeoutId = window.setTimeout(() => {
        if (settled) return;
        settled = true;
        img.onload = null;
        img.onerror = null;
        onError();
      }, appConfig.videoPreloadTimeoutMs);
      const finish = (ok: boolean) => {
        if (settled) return;
        settled = true;
        window.clearTimeout(timeoutId);
        if (ok) onReady?.();
        else onError();
      };
      img.onload = () => finish(true);
      img.onerror = () => finish(false);
      img.src = url;
    },
    [],
  );

  const preloadAhead = useCallback(
    (basePhotos: string[]) => {
      for (let i = 1; i <= appConfig.preloadAhead; i++) {
        const url = basePhotos[i];
        if (!url) break;
        preloadUrl(url, () => {
          setPhotos((prev) => prev.filter((p) => p !== url));
        });
      }
    },
    [preloadUrl],
  );

  useEffect(() => {
    let stopped = false;
    const run = async () => {
      while (!stopped) {
        try {
          await initializePhotoList(setPhotos, appConfig.retryCount);
          return;
        } catch (err) {
          console.error("Photo initialization failed:", err);
        }
        await new Promise((resolve) =>
          setTimeout(resolve, appConfig.initialPhotoRetryDelayMs),
        );
      }
    };
    void run();
    return () => {
      stopped = true;
    };
  }, []);

  useEffect(() => {
    if (
      photos.length - idx <= appConfig.refreshThreshold &&
      !isRefreshing.current &&
      !refreshedRef.current
    ) {
      isRefreshing.current = true;
      refreshedRef.current = true;
      refreshPhotos(isRefreshing);
    }

    const ahead = photos.length - idx - 1;
    if (ahead <= appConfig.fetchThreshold && !isFetching.current) {
      refetchPhotos(
        photos,
        idx,
        setPhotos,
        setIdx,
        isFetching,
        appConfig.behindBuffer,
      );
      refreshedRef.current = false;
    }
  }, [photos, idx]);

  useEffect(() => {
    if (photos.length === 0 || !loading) return;
    const firstUrl = photos[0];
    preloadUrl(
      firstUrl,
      () => {
        setPhotos((prev) => prev.filter((p) => p !== firstUrl));
      },
      () => {
        setLoading(false);
        preloadAhead(photos);
      },
    );
  }, [photos, loading, preloadAhead, preloadUrl]);

  useEffect(() => {
    if (loading) return;
    let stopped = false;
    let inflight = false;
    const preloadReady = (url: string) =>
      new Promise<boolean>((resolve) => {
        preloadUrl(url, () => resolve(false), () => resolve(true));
      });
    const pull = () => {
      if (stopped || inflight) return;
      inflight = true;
      void insertUpcomingPhotos(
        idxRef.current,
        appConfig.preloadAhead,
        setPhotos,
        preloadReady,
      )
        .catch(() => undefined)
        .finally(() => {
          inflight = false;
        });
    };
    const id = window.setInterval(pull, 2000);
    return () => {
      stopped = true;
      window.clearInterval(id);
    };
  }, [loading, preloadUrl]);

  useEffect(() => {
    const url = photos[idx + appConfig.preloadAhead];
    if (!url) return;
    preloadUrl(url, () => {
      setPhotos((prev) => prev.filter((p) => p !== url));
    });
  }, [idx, photos, preloadUrl]);

  return (
    <Slideshow
      photos={photos}
      loading={loading}
      idx={idx}
      setIdx={setIdx}
    />
  );
}

export default App;
