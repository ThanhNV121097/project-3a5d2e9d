import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useDemo } from "../lib/demo";
import { useSession, useSessionReady } from "../lib/session";

/**
 * A page for a signed-in organizer: anybody else is sent to sign in, and
 * brought back after. Nothing is drawn until the server has said who is signed
 * in, so a reload neither flashes the page nor redirects a signed-in organizer.
 * A page that is being looked at (the Studio, the walk, a preview) is shown as
 * it is rather than as its own redirect.
 */
export default function RequireSignIn({ children }: { children: ReactNode }) {
  const session = useSession();
  const ready = useSessionReady();
  const demo = useDemo();
  const { pathname, search } = useLocation();
  if (demo) return <>{children}</>;
  if (!ready) return null;
  if (session?.role !== "organizer") return <Navigate to={`/sign-in?next=${encodeURIComponent(pathname + search)}`} replace />;
  return <>{children}</>;
}
