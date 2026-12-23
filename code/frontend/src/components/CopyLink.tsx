import { useState } from "react";
import { T, useContent } from "../editable";
import { btnPrimary, btnSmall } from "../lib/ui";
import Icon from "./Icon";

/** The invite link as one outlined pill with a copy button. */
export default function CopyLink({ code }: { code: string }) {
  const [copied, setCopied] = useState(false);
  const label = useContent<string>("copy.label");
  const url = `${window.location.origin}/join/${code}`;
  const copy = () => {
    void navigator.clipboard?.writeText(url);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1800);
  };
  return (
    <div className="flex items-center gap-3 rounded-[var(--radius-pill)] border border-accent py-1.5 pl-5 pr-1.5">
      <Icon name="web" size={16} className="text-accent" />
      <span data-testid="invite-link" className="min-w-0 flex-1 break-all text-sm">{url}</span>
      <button type="button" onClick={copy} aria-label={label} className={`${btnPrimary} ${btnSmall}`}>
        <Icon name={copied ? "check" : "copy"} size={14} /> <T k={copied ? "copy.done" : "copy.label"} />
      </button>
    </div>
  );
}
