import type { CSSProperties } from "react";

const pauseBar: CSSProperties = {
  width: 5,
  height: 24,
  background: "#fff",
  borderRadius: 2,
};

export function ShowPaused() {
  return (
    <div
      style={{
        position: "fixed",
        bottom: "18%",
        left: "50%",
        transform: "translateX(-50%)",
        zIndex: 999,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        width: 72,
        height: 72,
        borderRadius: "50%",
        background: "rgba(0,0,0,0.55)",
        pointerEvents: "none",
      }}
    >
      <div style={{ display: "flex", gap: 6 }}>
        <div style={pauseBar} />
        <div style={pauseBar} />
      </div>
    </div>
  );
}
