import type { ReactNode } from "react";
import { Navigate } from "react-router-dom";
import { useSession } from "../lib/session";
import RequireRole from "./RequireRole";

/** The management area is for the people who run Chốt: nobody signed in is sent to its door, and an organizer is told it is not theirs. */
export default function AdminGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (!session) return <Navigate to="/admin/sign-in" replace />;
  return <RequireRole roles={["admin"]}>{children}</RequireRole>;
}
