import { useRef } from "react";
import { Copy, Download, X } from "lucide-react";
import type { ShortLink } from "../links/types";
import { QRCodeSVG } from "../links/QRCodeSVG";
import {
  Button,
  Dialog,
  DialogBackdrop,
  DialogClose,
  DialogContent,
  DialogTitle,
  toast,
} from "../components/ui/primitives";

export function QRModal({
  link,
  onClose,
}: {
  link: ShortLink | null;
  onClose: () => void;
}) {
  const wrapRef = useRef<HTMLDivElement>(null);
  const qrURL = link ? `${link.short_url}?qr=1` : "";

  const downloadSVG = () => {
    const svg = wrapRef.current?.querySelector("svg");
    if (!svg || !link) return;
    const blob = new Blob([svg.outerHTML], { type: "image/svg+xml;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `qr-${link.key}.svg`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  };

  return (
    <Dialog open={Boolean(link)} onOpenChange={(o) => !o && onClose()}>
      <DialogBackdrop className="pc-dialog-backdrop" />
      <DialogContent className="pc-dialog-content !max-w-[380px] space-y-4">
        <div className="flex items-center justify-between">
          <DialogTitle className="text-base font-semibold">
            QR Code · /{link?.key}
          </DialogTitle>
          <DialogClose className="pc-btn pc-btn--ghost pc-btn--icon" aria-label="Close">
            <X size={16} />
          </DialogClose>
        </div>

        {link && (
          <div className="flex flex-col items-center gap-3 py-2">
            <div ref={wrapRef} className="p-4 rounded-2xl bg-white border border-[var(--pc-border)]">
              <QRCodeSVG value={qrURL} size={200} />
            </div>
            <code className="text-xs text-[var(--pc-text-muted)] break-all text-center">
              {qrURL}
            </code>
            <p className="text-xs text-[var(--pc-text-muted)] text-center">
              Scans automatically track as QR scans in Analytics.
            </p>
            <div className="flex gap-2 w-full">
              <Button
                variant="secondary"
                className="flex-1"
                onClick={async () => {
                  await navigator.clipboard.writeText(qrURL);
                  toast({ title: "QR link copied" });
                }}
              >
                <Copy size={14} />
                Copy URL
              </Button>
              <Button variant="primary" className="flex-1" onClick={downloadSVG}>
                <Download size={14} />
                Download SVG
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
