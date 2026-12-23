import { useContent } from "../editable";
import Icon, { type IconName } from "../components/Icon";
import Logo from "../components/Logo";
import { SignInForm } from "../components/admin/SignInPage";

/** The door to the management area: what is behind it on the left, the mock sign-in (as an admin) on the right. */
export default function AdminSignIn() {
  const title = useContent<string>("admin.signInTitle");
  const text = useContent<string>("admin.signInText");
  const points = useContent<{ icon: IconName; text: string }[]>("admin.signInPoints");
  return (
    <main data-dashboard="true" className="grid min-h-svh grid-cols-[minmax(0,1fr)] bg-ground font-body text-ink lg:grid-cols-2">
      <div className="flex flex-col gap-10 border-b border-line bg-surface p-8 sm:p-12 lg:border-b-0 lg:border-r">
        <Logo />
        <div className="my-auto max-w-md">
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
  );
}
