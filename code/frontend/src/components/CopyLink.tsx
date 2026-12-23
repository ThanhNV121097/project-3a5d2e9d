import { useState } from "react";
import { T, useContent } from "../editable";
import { btnPrimary, btnSmall } from "../lib/ui";
import Icon from "./Icon";

/** The invite link as one outlined pill with a copy button. */
export default function CopyLink({ code }: { code: string }) {
  const [copied, setCopied] = useState(false);
  const label = useContent<string>("copy.label");
  const path = `/join/${code}`;
  const url = `${window.location.origin}${path}`;
  const copy = () => {
    // The browser may refuse (the page is not focused, or it is not a secure page); the link is still there to select.
    navigator.clipboard?.writeText(url).catch(() => undefined);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1800);
  };
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-[2rem] border border-accent py-2 pl-5 pr-2">
      <Icon name="web" size={16} className="text-accent" />
      <span data-testid="invite-link" title={url} className="min-w-0 basis-[calc(100%-4rem)] whitespace-nowrap text-sm sm:basis-0 sm:flex-1">{path}</span>
      <button type="button" onClick={copy} aria-label={label} className={`${btnPrimary} ${btnSmall}`}>
        <Icon name={copied ? "check" : "copy"} size={14} /> <T k={copied ? "copy.done" : "copy.label"} />
      </button>
    </div>
  );
}
