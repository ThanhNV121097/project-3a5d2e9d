import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useContent } from "../editable";
import { adminSignIn, type SignInResult } from "../lib/admin-sign-in-and-overview-figures-dashboard";
import { signIn } from "../lib/session";
import { Button, Field, Input } from "./admin";

/** The admin's email and password. A refusal says the same thing whichever of the two was wrong. */
export default function AdminSignInForm() {
  const navigate = useNavigate();
  const t = useContent<Record<string, string>>("admin.signIn");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [problem, setProblem] = useState<Exclude<SignInResult, "ok"> | "">("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setProblem("");
    const outcome = await adminSignIn(email, password);
    setBusy(false);
    if (outcome.result === "ok") {
      signIn(outcome.account.email, outcome.account.name, "admin");
      navigate("/admin");
      return;
    }
    setProblem(outcome.result);
  }

  return (
    <div data-dashboard="true" className="bg-transparent">
      <form onSubmit={submit} className="grid gap-5">
        <Field label={t.email}>
          <Input type="email" required autoComplete="username" placeholder={t.emailPlaceholder} value={email}
            onChange={(e) => setEmail(e.target.value)} />
        </Field>
        <Field label={t.password}>
          <Input type="password" required autoComplete="current-password" value={password}
            onChange={(e) => setPassword(e.target.value)} />
        </Field>
        {problem && <p role="alert" className="text-sm text-danger">{t[problem]}</p>}
        <Button kind="primary" type="submit" disabled={busy} className="h-9 w-full">{busy ? t.busy : t.submit}</Button>
      </form>
    </div>
  );
}
