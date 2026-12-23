import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import Icon, { iconFor, type IconName } from "./Icon";
import Logo from "./Logo";
import PhotoCredits from "./PhotoCredits";
import { LegalLine } from "./PolicyPage";

interface Group { title: string; links: { label: string; href: string }[] }

export default function SiteFooter() {
  const groups = useContent<Group[]>("footer.groups");
  return (
    <footer className="relative z-10 border-t border-line">
      <div className="mx-auto flex max-w-page flex-col gap-12 px-[var(--gutter)] py-12 lg:flex-row lg:justify-between">
        <div className="max-w-[32ch]">
          <Link to="/"><Logo /></Link>
          <T k="footer.line" as="p" className="mt-4 text-ink-soft" />
        </div>
        <div className="flex flex-wrap gap-x-16 gap-y-8">
          {groups.map((g, i) => (
            <nav key={g.title} aria-label={g.title}>
              <T k={`footer.groups.${i}.title`} as="p" className="text-xs font-medium text-ink" />
              <span aria-hidden="true" className="mt-2 block h-[2px] w-[18px] bg-accent" />
              <ul className="mt-4 flex flex-col gap-2">
                {g.links.map((l, j) => (
                  <li key={l.href}><Link to={l.href} className="inline-flex items-center gap-2 text-ink-soft transition-colors hover:text-ink">{iconFor(l.label) && <Icon name={iconFor(l.label) as IconName} size={14} />}<T k={`footer.groups.${i}.links.${j}.label`} /></Link></li>
                ))}
              </ul>
            </nav>
          ))}
        </div>
      </div>
      <div className="mx-auto flex max-w-page flex-col gap-2 px-[var(--gutter)] pb-10 text-xs text-ink-soft sm:flex-row sm:items-center sm:justify-between">
        <PhotoCredits />
        <div className="flex items-center gap-4">
          <LegalLine />
          <Link to="/admin" className="underline-offset-4 hover:underline"><T k="footer.admin" /></Link>
        </div>
      </div>
    </footer>
  );
}
