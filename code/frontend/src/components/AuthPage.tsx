import { useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { checkCredentials, createAccount, type AuthFailure } from "../lib/organizer-sign-up-and-sign-in";
import { signIn } from "../lib/session";
import { btnPrimary, field, fieldLabel, h1, panel, wrap } from "../lib/ui";
import DrinkGrid from "./DrinkGrid";
import Eyebrow from "./Eyebrow";
import Icon, { type IconName } from "./Icon";

const ERROR_KEY: Record<AuthFailure, string> = {
  EMAIL_TAKEN: "taken",
  INVALID_CREDENTIALS: "invalid",
  RATE_LIMITED: "limited",
  UNREACHABLE: "unreachable",
};

/** Only an address on this site is a place to come back to. */
function safeNext(next: string | null): string {
  return next && next.startsWith("/") && !next.startsWith("//") ? next : "/meetups";
}

/** Sign-in and sign-up share one split screen: the form on the left, the drink tiles on the right. */
export default function AuthPage({ page }: { page: "signin" | "signup" }) {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [email, setEmail] = useState("");
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [failure, setFailure] = useState<AuthFailure | null>(null);
  const [busy, setBusy] = useState(false);
  const perks = useContent<{ icon: IconName; text: string }[] | undefined>(`pages.${page}.perks`) ?? [];
  const switchHref = useContent<string>(`pages.${page}.switchHref`);
  const signUp = page === "signup";
  const next = params.get("next");
  const switchTo = next ? `${switchHref}?next=${encodeURIComponent(next)}` : switchHref;

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setBusy(true);
    setFailure(null);
    const result = signUp ? await createAccount({ email, name, password }) : await checkCredentials({ email, password });
    setBusy(false);
    if (!result.ok) {
      setFailure(result.code);
      return;
    }
    signIn(result.account.email, result.account.name, result.account.role);
    navigate(safeNext(params.get("next")));
  };

  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} grid grid-cols-[minmax(0,1fr)] items-center gap-12 lg:grid-cols-[minmax(0,460px)_minmax(0,1fr)] lg:gap-20`}>
        <div>
          <Eyebrow k={`pages.${page}.eyebrow`} />
          <T k={`pages.${page}.title`} as="h1" className={`mt-6 ${h1}`} />
          <T k={`pages.${page}.lede`} as="p" className="mt-4 max-w-[48ch] text-ink-soft" />
          {perks.length > 0 && (
            <ul className="mt-6 flex flex-col gap-3">
              {perks.map((p, i) => (
                <li key={p.text} className="flex items-center gap-3"><Icon name={p.icon} size={18} className="text-accent" /><T k={`pages.${page}.perks.${i}.text`} /></li>
              ))}
            </ul>
          )}
          <form onSubmit={submit} className={`${panel} mt-8 flex flex-col gap-5 p-6`}>
            <div>
              <label htmlFor="auth-email" className={fieldLabel}><T k={`pages.${page}.email`} /></label>
              <input id="auth-email" type="email" required maxLength={120} autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} className={field} />
            </div>
            <div>
              <label htmlFor="auth-name" className={fieldLabel}><T k={`pages.${page}.name`} /></label>
              <input id="auth-name" type="text" maxLength={60} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} className={field} />
            </div>
            <div>
              <label htmlFor="auth-password" className={fieldLabel}><T k={`pages.${page}.password`} /></label>
              <input id="auth-password" type="password" required minLength={signUp ? 8 : undefined} maxLength={60} autoComplete={signUp ? "new-password" : "current-password"} value={password} onChange={(e) => setPassword(e.target.value)} className={field} />
            </div>
            {failure && (
              <div role="alert" data-testid="auth-error" className="flex items-start gap-2 text-sm text-danger">
                <Icon name="alert" size={16} className="mt-0.5 shrink-0" /><T k={`pages.${page}.errors.${ERROR_KEY[failure]}`} />
              </div>
            )}
            <button type="submit" disabled={busy} data-testid="auth-submit" className={btnPrimary}><Icon name="login" size={16} /><T k={`pages.${page}.submit`} /></button>
            <p className="text-sm text-ink-soft"><T k={`pages.${page}.switchText`} /> <Link to={switchTo} className="font-semibold text-ink underline decoration-accent decoration-2 underline-offset-4"><T k={`pages.${page}.switchLink`} /></Link></p>
          </form>
        </div>
        <div>
          <T k={`pages.${page}.tiles`} as="p" className="mb-4 text-sm font-medium text-ink-soft" />
          <DrinkGrid />
        </div>
      </div>
    </section>
  );
}
