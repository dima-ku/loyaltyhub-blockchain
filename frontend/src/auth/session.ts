import type { Role, User } from "../api/types.ts";

export interface Session {
  token: string;
  user: User;
  /** Unix milliseconds. */
  expiresAt: number;
}

export const SESSION_KEY = "loyaltyhub.session";

/** A stored session, or null when it is missing, unparsable or expired. */
export function parseSession(raw: string | null, now: number): Session | null {
  if (!raw) return null;
  let value: unknown;
  try {
    value = JSON.parse(raw);
  } catch {
    return null;
  }
  if (!value || typeof value !== "object") return null;
  const s = value as Partial<Session>;
  if (typeof s.token !== "string" || !s.token) return null;
  if (typeof s.expiresAt !== "number" || s.expiresAt <= now) return null;
  const user = s.user as Partial<User> | undefined;
  if (!user || typeof user.id !== "string" || typeof user.email !== "string") return null;
  if (user.role !== "client" && user.role !== "partner" && user.role !== "admin") return null;
  return s as Session;
}

export function loadSession(storage: Storage = localStorage, now = Date.now()): Session | null {
  const session = parseSession(storage.getItem(SESSION_KEY), now);
  if (!session) storage.removeItem(SESSION_KEY);
  return session;
}

export function saveSession(session: Session, storage: Storage = localStorage): void {
  storage.setItem(SESSION_KEY, JSON.stringify(session));
}

export function clearSession(storage: Storage = localStorage): void {
  storage.removeItem(SESSION_KEY);
}

/** The dashboard of a role; admins have none in this app. */
export function homeFor(role: Role): string | null {
  if (role === "client") return "/dashboard";
  if (role === "partner") return "/business";
  return null;
}

/** Where to go after login: `next` if it is a local path the role may open, else the home. */
export function afterLogin(role: Role, next: string | null): string | null {
  const home = homeFor(role);
  if (!home) return null;
  if (next?.startsWith("/") && !next.startsWith("//") && next.startsWith(home)) return next;
  return home;
}
