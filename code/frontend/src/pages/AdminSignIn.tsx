import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import Icon, { type IconName } from "../components/Icon";
import Logo from "../components/Logo";
import { SignInForm } from "../components/admin/SignInPage";

/** The door to the management area: what is behind it on the left, the mock sign-in (as an admin) on the right. */
export default function AdminSignIn() {
  const title = useContent<string>("admin.signInTitle");
  const text = useContent<string>("admin.signInText");
  const points = useContent<{ icon: IconName; text: string }[]>("admin.signInPoints");
  return (
    <div data-dashboard="true" className="flex min-h-svh flex-col bg-ground font-body text-ink">
      <header className="flex h-16 items-center border-b border-line px-8 sm:px-12"><Logo /></header>
      <main className="grid flex-1 grid-cols-[minmax(0,1fr)] lg:grid-cols-2">
        <div className="flex flex-col justify-center border-b border-line bg-surface p-8 sm:p-12 lg:border-b-0 lg:border-r">
          <div className="max-w-md">
            <h1 className="text-3xl font-semibold leading-tight">{title}</h1>
            <p className="mt-4 text-ink-soft">{text}</p>
            <ul className="mt-8 flex flex-col gap-4">
              {points.map((p) => <li key={p.text} className="flex items-center gap-3"><Icon name={p.icon} size={18} className="text-accent" />{p.text}</li>)}
            </ul>
          </div>
        </div>
        <div className="flex items-center justify-center p-8 sm:p-12">
          <div className="w-full max-w-sm"><SignInForm to="/admin" roles={[["admin", "Admin"]]} /></div>
        </div>
      </main>
      <footer className="border-t border-line px-8 py-4 text-sm text-ink-soft sm:px-12">
        <Link to="/" className="inline-flex items-center gap-2 hover:text-ink"><Icon name="back" size={16} /><T k="admin.backToSite" /></Link>
      </footer>
    </div>
  );
}
