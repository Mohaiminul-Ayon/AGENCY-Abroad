import { ImageResponse } from "next/og";

// App icons for the browser tab and for installing the PWA (manifest.ts points at /icon/192 and /icon/512).
// Raw hex is fine here: this renders a PNG, not themed UI.
const SIZES = [32, 192, 512] as const;

export function generateImageMetadata() {
  return SIZES.map((s) => ({ id: String(s), size: { width: s, height: s }, contentType: "image/png" }));
}

export function AppMark({ size }: { size: number }) {
  return (
    <div
      style={{
        width: "100%",
        height: "100%",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        background: "linear-gradient(135deg, #6C7BFF 0%, #2DD4BF 100%)",
        borderRadius: size * 0.22,
        color: "#0b0d12",
        fontSize: size * 0.56,
        fontWeight: 800,
        fontFamily: "sans-serif",
      }}
    >
      A
    </div>
  );
}

export default async function Icon({ id }: { id: Promise<string> }) {
  const size = Number(await id);
  return new ImageResponse(<AppMark size={size} />, { width: size, height: size });
}
