import { Link, useLocation } from "react-router";
import { Footer } from "../components/Footer.tsx";
import { Header } from "../components/Header.tsx";
import { SessionNav } from "../components/SessionNav.tsx";
import "./Landing.css";

/** Any unknown route: a line that runs out before its last station, and the way back home. */
export function NotFound() {
  const { pathname } = useLocation();
  return (
    <>
      <Header>
        <SessionNav />
      </Header>
      <main className="wrap lost">
        <svg className="lost-map" viewBox="0 0 600 150" aria-hidden="true">
          <path d="M40 60H380" stroke="#111" strokeWidth="12" fill="none" />
          <path
            d="M380 60H520"
            stroke="#111"
            strokeWidth="12"
            strokeDasharray="18 14"
            fill="none"
          />
          <circle cx="40" cy="60" r="20" fill="#fff" stroke="#111" strokeWidth="8" />
          <circle cx="210" cy="60" r="20" fill="#fff" stroke="#111" strokeWidth="8" />
          <rect
            x="520"
            y="40"
            width="64"
            height="40"
            rx="20"
            fill="#fff"
            stroke="#D4006E"
            strokeWidth="8"
          />
          <text x="40" y="132" textAnchor="middle">
            Home
          </text>
          <text x="552" y="132" textAnchor="middle" style={{ fill: "#D4006E" }}>
            404
          </text>
        </svg>
        <p className="tag">Error 404</p>
        <h1>This stop is not on the map</h1>
        <p className="lost-text">
          There is no page at <span className="mono">{pathname}</span>. The line ends here; take it
          back to the start.
        </p>
        <div className="cta">
          <Link className="btn btn-primary" to="/">
            Back to the home page
          </Link>
        </div>
      </main>
      <Footer />
    </>
  );
}
