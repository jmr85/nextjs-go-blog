import { ImageResponse } from "next/og";

export const alt = "Go / Blog — Next.js 16.5 + Go Route Handlers";
export const size = {
  width: 1200,
  height: 630,
};
export const contentType = "image/png";

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          background: "#f7f4ee",
          padding: 64,
          fontFamily: "sans-serif",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 18 }}>
          <div
            style={{
              width: 64,
              height: 64,
              borderRadius: 16,
              background: "#1d1a17",
              color: "#f7f4ee",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              fontSize: 28,
              fontWeight: 700,
            }}
          >
            Go
          </div>
          <div style={{ display: "flex", flexDirection: "column" }}>
            <span style={{ fontSize: 28, fontWeight: 700, color: "#1d1a17" }}>
              Go / Blog
            </span>
            <span
              style={{
                marginTop: 4,
                fontSize: 16,
                letterSpacing: 4,
                textTransform: "uppercase",
                color: "#6b655f",
              }}
            >
              Next.js 16.5 · Route Handlers
            </span>
          </div>
        </div>

        <div style={{ display: "flex", flexDirection: "column" }}>
          <span
            style={{
              fontSize: 18,
              letterSpacing: 4,
              textTransform: "uppercase",
              color: "#0f766e",
            }}
          >
            TypeScript UI · Go API · SQLite pure-Go
          </span>
          <span
            style={{
              marginTop: 20,
              fontSize: 68,
              lineHeight: 1.04,
              letterSpacing: -2,
              color: "#1d1a17",
              maxWidth: 900,
            }}
          >
            Un blog con la API en Go y la UI en React.
          </span>
        </div>

        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            borderTop: "1px solid #e2ddd4",
            paddingTop: 22,
            fontSize: 18,
            color: "#6b655f",
          }}
        >
          <span>route.go · net/http · modernc.org/sqlite</span>
          <span style={{ color: "#0f766e" }}>Experimental</span>
        </div>
      </div>
    ),
    { ...size },
  );
}
