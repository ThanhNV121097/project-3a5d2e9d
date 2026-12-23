import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useDemo } from "../lib/demo";
import { useSession } from "../lib/session";

/**
 * A page for a signed-in organizer: anybody else is sent to sign in, and
 * brought back after. A page that is being looked at (the Studio, the walk, a
 * preview) is shown as it is rather than as its own redirect.
 */
export default function RequireSignIn({ children }: { children: ReactNode }) {
  const session = useSession();
  const demo = useDemo();
  const { pathname, search } = useLocation();
  if (!session && !demo) return <Navigate to={`/sign-in?next=${encodeURIComponent(pathname + search)}`} replace />;
  return <>{children}</>;
}
