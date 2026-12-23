import { useEffect, useState } from "react";
import { Link, NavLink, useLocation } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import Icon from "./Icon";
import Logo from "./Logo";
import MenuToggle from "./MenuToggle";
import MobileMenu from "./MobileMenu";
import { useCart } from "../lib/cart";
import { useSession } from "../lib/session";
import { useActiveCode } from "../lib/mock/guest";
import { btnOutline, btnSmall } from "../lib/ui";

const iconButton =
  "relative inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-[var(--radius-pill)] text-ink transition-colors hover:bg-surface";

/** Logo, five links, an outlined orange pill, the order and the account. A solid full-screen menu below 1024px. */
export default function SiteHeader() {
  const links = useList<{ label: string; href: string }>("nav.links");
  const cta = useContent<string>("nav.cta.href");
  const name = useContent<string>("site.name");
  const cartLabel = useContent<string>("nav.cart");
  const accountLabel = useContent<string>("nav.account");
  const signInLabel = useContent<string>("nav.signin");
  const mainLabel = useContent<string>("nav.main");
  const session = useSession();
  const { count } = useCart();
  const active = useActiveCode();
  const { pathname } = useLocation();
  const [open, setOpen] = useState(false);
  useEffect(() => { setOpen(false); }, [pathname]);

  const cartTo = active ? `/join/${active}/order` : "/venues";
  const accountTo = session ? "/account" : "/sign-in";
  const linkClass = ({ isActive }: { isActive: boolean }) =>
    `text-xs font-medium transition-colors hover:text-accent ${isActive ? "text-accent" : "text-ink"}`;

  return (
    <header className="sticky top-0 z-[70] bg-ground/85 backdrop-blur-md">
      <div className="mx-auto flex h-[var(--header-h)] max-w-page items-center justify-between gap-6 px-[var(--gutter)]">
        <Link to="/" aria-label={name}><Logo /></Link>
        <nav aria-label={mainLabel} className="hidden items-center gap-8 lg:flex">
          {links.map((l, i) => (
            <NavLink key={l.href} to={l.href} end={l.href === "/"} className={linkClass}><T k={`nav.links.${i}.label`} /></NavLink>
          ))}
          <Link to={cta} className={`${btnOutline} ${btnSmall}`}><T k="nav.cta.label" /></Link>
        </nav>
        <div className="flex items-center gap-1">
          <Link to={cartTo} aria-label={cartLabel} title={cartLabel} className={iconButton}>
            <Icon name="cart" size={20} />
            {count > 0 && (
              <span className="absolute -right-0.5 -top-0.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-accent px-1 text-[0.6875rem] font-semibold text-accent-ink">{count}</span>
            )}
          </Link>
          <Link to={accountTo} aria-label={session ? accountLabel : signInLabel} title={session ? accountLabel : signInLabel} className={iconButton}>
            <Icon name="account" size={20} />
          </Link>
          <MenuToggle open={open} onToggle={() => setOpen((o) => !o)} className="lg:hidden" />
        </div>
      </div>
      <MobileMenu open={open} onClose={() => setOpen(false)}>
        <nav aria-label={mainLabel} className="flex flex-col gap-1">
          {links.map((l, i) => (
            <NavLink key={l.href} to={l.href} end={l.href === "/"}
              className={({ isActive }) => `border-b border-line py-4 text-2xl font-semibold ${isActive ? "text-accent" : "text-ink"}`}>
              <T k={`nav.links.${i}.label`} />
            </NavLink>
          ))}
        </nav>
        <Link to={cta} className={`${btnOutline} self-start`}><T k="nav.cta.label" /></Link>
      </MobileMenu>
    </header>
  );
}
