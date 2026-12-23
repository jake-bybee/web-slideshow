import { useEffect, useRef, useState } from "react";
import { toCanvas } from "qrcode";
import { appConfig } from "../config";
import Metadata, { type MediaAssetLocationMetadata } from "./metadata_icons";

export function QRModal({
  url,
  onClose,
  metadata,
}: {
  url: string;
  onClose: () => void;
  metadata: MediaAssetLocationMetadata | null;
}) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [qrSize, setQrSize] = useState(200);
  const [shareUrl, setShareUrl] = useState<string | null>(null);
  const [shareError, setShareError] = useState<string | null>(null);
  const assetId = url.match(/\/assets\/([0-9a-fA-F-]{36})/)?.[1];

  useEffect(() => {
    if (!assetId) {
      setShareUrl(url);
      setShareError(null);
      return;
    }
    let cancelled = false;
    setShareUrl(null);
    setShareError(null);
    void fetch(`${appConfig.metadataUrl}/${assetId}/share`)
      .then(async (response) => {
        if (!response.ok) {
          throw new Error("Could not create the share link");
        }
        const body: unknown = await response.json();
        if (
          typeof body !== "object" ||
          body === null ||
          typeof (body as { url?: unknown }).url !== "string"
        ) {
          throw new Error("Could not create the share link");
        }
        return (body as { url: string }).url;
      })
      .then((link) => {
        if (!cancelled) setShareUrl(link);
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setShareError(err instanceof Error ? err.message : "Could not create the share link");
        }
      });
    return () => {
      cancelled = true;
    };
  }, [assetId, url]);

  useEffect(() => {
    const updateQrSize = () => {
      const shortestViewportEdge = Math.min(
        window.innerWidth,
        window.innerHeight,
      );
      // Keep QR at a stable proportion of the screen while avoiding extremes.
      const nextSize = Math.round(
        Math.max(160, Math.min(520, shortestViewportEdge * 0.24)),
      );
      setQrSize(nextSize);
    };

    updateQrSize();
    window.addEventListener("resize", updateQrSize);
    return () => window.removeEventListener("resize", updateQrSize);
  }, []);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || !shareUrl) return;
    void toCanvas(canvas, shareUrl, {
      width: qrSize,
      margin: 1,
      color: { dark: "#000000", light: "#ffffff" },
    });
  }, [shareUrl, qrSize]);

  return (
    <div
      onClick={onClose}
      style={{
        position: "fixed",
        inset: 0,
        background: "rgba(0,0,0,0.6)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        zIndex: 1000,
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          background: "#fff",
          borderRadius: 12,
          padding: "clamp(20px, 3vmin, 32px)",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          gap: 16,
        }}
      >
        <p style={{ margin: 0, fontWeight: 600, fontSize: 16 }}>Scan to open</p>
        {shareUrl ? (
          <canvas ref={canvasRef} />
        ) : (
          <div
            style={{
              width: qrSize,
              height: qrSize,
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              justifyContent: "center",
              gap: 12,
            }}
          >
            {shareError ? null : (
              <div
                style={{
                  width: 36,
                  height: 36,
                  border: "4px solid #e5e5e5",
                  borderTop: "4px solid #111",
                  borderRadius: "50%",
                  animation: "spin 0.8s linear infinite",
                }}
              />
            )}
            <style>{`@keyframes spin { to { transform: rotate(360deg); } }`}</style>
            <p style={{ margin: 0, fontSize: 13, color: "#444", textAlign: "center" }}>
              {shareError ?? "Creating link..."}
            </p>
          </div>
        )}
        <p
          style={{
            margin: 0,
            fontSize: 12,
            color: "#888",
            maxWidth: qrSize,
            wordBreak: "break-all",
            textAlign: "center",
          }}
        >
          {shareUrl ?? ""}
        </p>
        <button
          onClick={onClose}
          style={{
            padding: "8px 24px",
            borderRadius: 8,
            border: "none",
            background: "#111",
            color: "#fff",
            cursor: "pointer",
          }}
        >
          Close
        </button>
        {metadata && <Metadata metadata={metadata} />}
      </div>
    </div>
  );
}
