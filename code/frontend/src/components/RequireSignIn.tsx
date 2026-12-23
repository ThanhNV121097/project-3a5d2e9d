import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useSession } from "../lib/session";

/** A page for a signed-in organizer: anybody else is sent to sign in, and brought back after. */
export default function RequireSignIn({ children }: { children: ReactNode }) {
  const session = useSession();
  const { pathname } = useLocation();
  if (!session) return <Navigate to={`/sign-in?next=${encodeURIComponent(pathname)}`} replace />;
  return <>{children}</>;
}
