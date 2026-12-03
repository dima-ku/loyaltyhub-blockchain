import { createContext, type ReactNode, useCallback, useContext, useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { api, onUnauthorized } from "../api/endpoints.ts";
import type { User } from "../api/types.ts";
import { clearSession, loadSession, type Session, saveSession } from "./session.ts";

export type LoginResult = { kind: "ok"; user: User } | { kind: "admin" };

interface SessionValue {
  session: Session | null;
  login: (email: string, password: string) => Promise<LoginResult>;
  logout: () => void;
}

const SessionContext = createContext<SessionValue | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(() => loadSession());
  const navigate = useNavigate();

  useEffect(
    () =>
      onUnauthorized(() => {
        setSession(null);
        const next = window.location.pathname;
        navigate(`/login?next=${encodeURIComponent(next)}`, { replace: true });
      }),
    [navigate],
  );

  // Another tab logged in or out.
  useEffect(() => {
    const onStorage = () => setSession(loadSession());
    window.addEventListener("storage", onStorage);
    return () => window.removeEventListener("storage", onStorage);
  }, []);

  const login = useCallback(async (email: string, password: string): Promise<LoginResult> => {
    const response = await api.login({ email: email.trim(), password });
    // Admins work in Swagger; the app keeps no admin session (spec 001, Behavior 2).
    if (response.user.role === "admin") return { kind: "admin" };
    const next: Session = {
      token: response.access_token,
      user: response.user,
      expiresAt: Date.now() + response.expires_in * 1000,
    };
    saveSession(next);
    setSession(next);
    return { kind: "ok", user: response.user };
  }, []);

  // Log out to the landing with a full reload: it drops every query and timer of the dashboard, and
  // the route guard never sees a missing session (which would send the user to /login?next=…).
  const logout = useCallback(() => {
    clearSession();
    window.location.assign("/");
  }, []);

  return (
    <SessionContext.Provider value={{ session, login, logout }}>{children}</SessionContext.Provider>
  );
}

export function useSession(): SessionValue {
  const value = useContext(SessionContext);
  if (!value) throw new Error("useSession outside SessionProvider");
  return value;
}
