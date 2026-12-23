import {
  useEffect,
  useState,
  useCallback,
  useRef,
  type Dispatch,
  type SetStateAction,
} from "react";
import styles from "./styles/styles";
import { QRModal } from "./components/create_qr_code";
import { ShowPaused } from "./components/show_paused";
import { FullscreenButton } from "./components/fullscreen_button";
import { PicturesLoading } from "./components/pictures_loading";
import { type MediaAssetLocationMetadata } from "./components/metadata_icons";
import { fetchMetadataForPhoto } from "./helpers/fetch_metadata";
import { isVideoUrl } from "./helpers/media_type";
import { appConfig } from "./config";

const EXIT_FULLSCREEN_HIDE_MS = 5000;

interface SlideshowProps {
  photos: string[];
  idx: number;
  loading: boolean;
  setIdx: Dispatch<SetStateAction<number>>;
  intervalMs?: number;
}

export default function Slideshow({
  photos,
  idx,
  setIdx,
  loading,
  intervalMs = appConfig.slideshowIntervalMs,
}: SlideshowProps) {
  const [paused, setPaused] = useState(false);
  const [opacity, setOpacity] = useState(1);
  const [showQR, setShowQR] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(
    () => document.fullscreenElement !== null,
  );
  const [showExitControl, setShowExitControl] = useState(false);
  const hideExitControlTimer = useRef<ReturnType<typeof setTimeout> | null>(
    null,
  );
  const photosRef = useRef(photos);
  const navTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [intervalReset, setIntervalReset] = useState(0);
  const [metadata, setMetadata] = useState<MediaAssetLocationMetadata | null>(
    null,
  );
  const currentUrl = photos[idx];
  const currentIsVideo = Boolean(currentUrl) && isVideoUrl(currentUrl);

  const goTo = useCallback(
    (delta: number) => {
      if (navTimer.current) clearTimeout(navTimer.current);
      setOpacity(0);
      navTimer.current = setTimeout(() => {
        setIdx((prev) =>
          Math.max(0, Math.min(prev + delta, photosRef.current.length - 1)),
        );
        setOpacity(1);
        navTimer.current = null;
      }, appConfig.fadeMs);
    },
    [setIdx],
  );

  const next = useCallback(() => {
    goTo(+1);
    setIntervalReset((r) => r + 1);
  }, [goTo]);

  const prev = useCallback(() => {
    goTo(-1);
    setIntervalReset((r) => r + 1);
  }, [goTo]);

  const toggleFullscreen = useCallback(() => {
    if (document.fullscreenElement) {
      void document.exitFullscreen();
      return;
    }
    void document.documentElement.requestFullscreen().catch(() => {});
  }, []);

  const handlePause = useCallback(() => {
    setPaused((pausedNow) => {
      if (pausedNow) {
        setShowQR(false);
        setMetadata(null);
      }
      return !pausedNow;
    });
  }, []);

  useEffect(() => {
    photosRef.current = photos;
  });

  useEffect(() => {
    const onChange = () => {
      const active = document.fullscreenElement !== null;
      setIsFullscreen(active);
      if (!active) setShowExitControl(false);
    };
    document.addEventListener("fullscreenchange", onChange);
    return () => document.removeEventListener("fullscreenchange", onChange);
  }, []);

  useEffect(() => {
    if (!isFullscreen) return;

    const revealExitControl = () => {
      setShowExitControl(true);
      if (hideExitControlTimer.current) {
        clearTimeout(hideExitControlTimer.current);
      }
      hideExitControlTimer.current = setTimeout(() => {
        setShowExitControl(false);
      }, EXIT_FULLSCREEN_HIDE_MS);
    };

    window.addEventListener("mousemove", revealExitControl);
    return () => {
      window.removeEventListener("mousemove", revealExitControl);
      if (hideExitControlTimer.current) {
        clearTimeout(hideExitControlTimer.current);
      }
    };
  }, [isFullscreen]);

  useEffect(() => {
    if (paused || loading) return;
    const id = setInterval(() => {
      if (photosRef.current.length === 0) return;
      next();
    }, intervalMs);
    return () => clearInterval(id);
  }, [paused, next, intervalMs, intervalReset, loading]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target;
      const onControl =
        target instanceof HTMLElement &&
        Boolean(target.closest("button, a, input, textarea"));
      if (onControl && (e.key === " " || e.key === "Enter")) return;

      switch (e.key) {
        case "ArrowRight":
          next();
          break;
        case "ArrowLeft":
          prev();
          break;
        case " ":
          handlePause();
          break;
        case "q":
          if (paused) setShowQR((s) => !s);
          break;
        case "Escape":
          if (document.fullscreenElement) {
            void document.exitFullscreen();
            break;
          }
          window.close();
          break;
      }
    };

    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [next, prev, handlePause, paused]);

  useEffect(() => {
    if (!paused) return;
    void fetchMetadataForPhoto(photos[idx], setMetadata);
  }, [idx, paused, photos]);

  const fullscreenButton =
    !isFullscreen || showExitControl ? (
      <FullscreenButton active={isFullscreen} onClick={toggleFullscreen} />
    ) : null;

  if (photos.length === 0) {
    return (
      <div style={styles.container}>
        <p style={styles.empty}>No photos found.</p>
        {fullscreenButton}
      </div>
    );
  }

  if (loading) {
    return (
      <>
        <PicturesLoading />
        {fullscreenButton}
      </>
    );
  }

  const mediaStyle = {
    ...(currentIsVideo ? styles.video : styles.image),
    opacity,
    transition: `opacity ${appConfig.fadeMs}ms ease-in-out`,
  };

  return (
    <div style={styles.container}>
      {showQR && paused && (
        <QRModal
          url={currentUrl}
          onClose={() => setShowQR(false)}
          metadata={metadata}
        />
      )}
      {paused && <ShowPaused />}
      {fullscreenButton}
      {currentIsVideo ? (
        <video
          key={currentUrl}
          src={currentUrl}
          autoPlay
          muted
          loop
          playsInline
          style={mediaStyle}
        />
      ) : (
        <img src={currentUrl} alt="" style={mediaStyle} />
      )}
    </div>
  );
}
