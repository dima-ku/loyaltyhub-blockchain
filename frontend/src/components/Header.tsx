import type { ReactNode } from "react";

export function Logo() {
  return (
    <svg className="logo" viewBox="0 0 44 28" aria-hidden="true">
      <rect
        x="1.5"
        y="1.5"
        width="41"
        height="25"
        rx="12.5"
        fill="none"
        stroke="currentColor"
        strokeWidth="3"
      />
      <rect x="8" y="10" width="28" height="8" rx="4" fill="currentColor" />
      <circle cx="16" cy="14" r="6" fill="#D4006E" stroke="var(--white)" strokeWidth="3" />
    </svg>
  );
}

/**
 * The top bar. It holds no session logic so the static landing can use it: pages pass the
 * navigation they need (see SessionNav for the app's).
 */
export function Header({ children, overlay = false }: { children?: ReactNode; overlay?: boolean }) {
  return (
    <header className={overlay ? "top overlay" : "top"}>
      <div className="wrap bar">
        <a className="brand" href="/">
          <Logo />
          LoyaltyHub
        </a>
        <nav className="nav" aria-label="Main">
          {children}
        </nav>
      </div>
    </header>
  );
}
