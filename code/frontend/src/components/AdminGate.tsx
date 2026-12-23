import type { ReactNode } from "react";
import { Navigate } from "react-router-dom";
import { allowed, useSession } from "../lib/session";

/** The management area is for the people who run Chốt: anyone else, an organizer included, is sent to its door before any figure shows. */
export default function AdminGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (!allowed(session, ["admin"])) return <Navigate to="/admin/sign-in" replace />;
  return <>{children}</>;
}
