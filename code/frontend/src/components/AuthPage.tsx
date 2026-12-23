import { useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { signIn } from "../lib/session";
import { btnPrimary, field, fieldLabel, h1, panel, wrap } from "../lib/ui";
import DrinkGrid from "./DrinkGrid";
import Eyebrow from "./Eyebrow";
import Icon, { type IconName } from "./Icon";

/** Sign-in and sign-up share one split screen: the form on the left, the drink tiles on the right. */
export default function AuthPage({ page }: { page: "signin" | "signup" }) {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [email, setEmail] = useState("");
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const perks = useContent<{ icon: IconName; text: string }[] | undefined>(`pages.${page}.perks`) ?? [];
  const switchHref = useContent<string>(`pages.${page}.switchHref`);

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    signIn(email, name, "organizer");
    navigate(params.get("next") || "/meetups");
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
              <input id="auth-password" type="password" maxLength={60} autoComplete={page === "signin" ? "current-password" : "new-password"} value={password} onChange={(e) => setPassword(e.target.value)} className={field} />
            </div>
            <button type="submit" data-testid="auth-submit" className={btnPrimary}><Icon name="login" size={16} /><T k={`pages.${page}.submit`} /></button>
            <p className="text-sm text-ink-soft"><T k={`pages.${page}.switchText`} /> <Link to={switchHref} className="font-semibold text-ink underline decoration-accent decoration-2 underline-offset-4"><T k={`pages.${page}.switchLink`} /></Link></p>
          </form>
        </div>
        <div><DrinkGrid /></div>
      </div>
    </section>
  );
}
