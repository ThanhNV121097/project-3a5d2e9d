import type { ReactNode } from "react";
import { Navigate } from "react-router-dom";
import { allowed, useSession, useSessionReady } from "../lib/session";

/**
 * The management area is for the people who run Chốt: anyone else, an organizer included, is sent to its door
 * before any figure shows. Nothing is drawn until the server has said who is signed in, so a reload neither
 * flashes the page nor sends a signed-in admin away.
 */
export default function AdminGate({ children }: { children: ReactNode }) {
  const session = useSession();
  const ready = useSessionReady();
  if (!ready) return null;
  if (!allowed(session, ["admin"])) return <Navigate to="/admin/sign-in" replace />;
  return <>{children}</>;
}
