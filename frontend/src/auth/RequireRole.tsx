import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router";
import type { Role } from "../api/types.ts";
import { useSession } from "./SessionContext.tsx";
import { homeFor } from "./session.ts";

/** Guards a dashboard route (spec 001, Behavior 2). */
export function RequireRole({ allow, children }: { allow: Role; children: ReactNode }) {
  const { session } = useSession();
  const location = useLocation();
  if (!session) {
    const next = encodeURIComponent(location.pathname + location.search);
    return <Navigate to={`/login?next=${next}`} replace />;
  }
  if (session.user.role !== allow) {
    return <Navigate to={homeFor(session.user.role) ?? "/"} replace />;
  }
  return children;
}
