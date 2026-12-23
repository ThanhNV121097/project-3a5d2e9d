import QRCode from "qrcode";
import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import { btnOutline, btnSmall, panel } from "../lib/ui";
import Icon from "./Icon";

const GHOST = "Add the bank account that receives the money to see the real code";

function modules(text: string): string {
  const qr = QRCode.create(text, { errorCorrectionLevel: "M" });
  const n = qr.modules.size;
  let d = "";
  for (let r = 0; r < n; r += 1) {
    for (let c = 0; c < n; c += 1) if (qr.modules.get(r, c)) d += `M${c} ${r}h1v1h-1z`;
  }
  return `${n}|${d}`;
}

/**
 * One person's transfer code. With the organizer's bank account it is a real
 * VietQR payload; without one the card says so over a greyed placeholder —
 * an account number is never made up.
 */
export default function QrCard({ payload, name, amount, testId = "qr-code", preview = false, nothing = false }: { payload: string | null; name: string; amount: number; testId?: string; preview?: boolean; nothing?: boolean }) {
  const nothingText = useContent<string>("qr.nothing");
  if (nothing) {
    return (
      <div className={`${panel} flex flex-col items-center gap-4 p-6 text-center`} data-testid={testId} data-ready="none">
        <p className="text-sm font-medium text-ink-soft">{fill(nothingText, { name })}</p>
      </div>
    );
  }
  const [size, path] = modules(payload ?? GHOST).split("|");
  const n = Number(size);
  return (
    <div className={`${panel} flex flex-col items-center gap-4 p-6 text-center`} data-testid={testId} data-ready={payload ? "yes" : "no"}>
      {!preview && <p className="text-sm font-medium text-ink-soft"><T k="qr.for" /> {name}</p>}
      {!preview && <p className="text-3xl font-semibold tabular-nums">{formatPrice(amount)}</p>}
      <div className="relative rounded-sm bg-ink p-3">
        <svg viewBox={`0 0 ${n} ${n}`} width={176} height={176} shapeRendering="crispEdges" role="img" aria-label={name}
          className={`text-ground ${payload ? "" : "opacity-15 blur-[2px]"}`}>
          <path d={path} fill="currentColor" />
        </svg>
        {!payload && <Icon name="lock" size={28} className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 text-ground" />}
      </div>
      {payload ? (
        <T k="qr.scan" as="p" className="max-w-[30ch] text-sm text-ink-soft" />
      ) : (
        <>
          <T k="qr.missing" as="p" className="max-w-[30ch] text-sm text-ink-soft" />
          <Link to="/account" className={`${btnOutline} ${btnSmall}`}><Icon name="card" size={14} /><T k="qr.add" /></Link>
        </>
      )}
    </div>
  );
}
