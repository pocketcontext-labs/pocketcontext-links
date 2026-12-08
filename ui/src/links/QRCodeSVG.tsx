import { useMemo } from "react";
import { encode } from "uqr";

export function QRCodeSVG({
  value,
  size = 112,
  fg = "#111827",
  bg = "#ffffff",
}: {
  value: string;
  size?: number;
  fg?: string;
  bg?: string;
}) {
  const matrix = useMemo(() => {
    try {
      return encode(value || "https://pocketcontext.com", { ecc: "M" });
    } catch {
      return null;
    }
  }, [value]);

  if (!matrix) return null;
  const n = matrix.size;
  const cells: string[] = [];
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      if (matrix.data[y][x]) {
        cells.push(`M${x} ${y}h1v1h-1z`);
      }
    }
  }
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox={`-2 -2 ${n + 4} ${n + 4}`}
      width={size}
      height={size}
      role="img"
      aria-label={`QR code for ${value}`}
      style={{ display: "block", borderRadius: 8, background: bg }}
    >
      <rect x={-2} y={-2} width={n + 4} height={n + 4} fill={bg} />
      <path d={cells.join("")} fill={fg} />
    </svg>
  );
}
