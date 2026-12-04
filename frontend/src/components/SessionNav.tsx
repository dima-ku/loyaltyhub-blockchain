import { Link, NavLink } from "react-router";
import { useSession } from "../auth/SessionContext.tsx";
import { homeFor } from "../auth/session.ts";

/** Header navigation for the app: guest links, or the user's dashboard, name and Log out. */
export function SessionNav({ landingLinks = false }: { landingLinks?: boolean }) {
  const { session, logout } = useSession();

  const anchors = landingLinks ? (
    <>
      <a className="hide-s" href="#partners">
        Partners
      </a>
      <a className="hide-s" href="#how">
        How it works
      </a>
    </>
  ) : null;

  if (!session) {
    return (
      <>
        {anchors}
        <Link className="btn btn-small" to="/login">
          Log in
        </Link>
        <Link className="btn btn-small btn-ink hide-s" to="/register">
          Register
        </Link>
      </>
    );
  }

  const home = homeFor(session.user.role);
  return (
    <>
      {anchors}
      {home && (
        <NavLink className="hide-s" to={home} end>
          {session.user.role === "partner" ? "Business" : "Dashboard"}
        </NavLink>
      )}
      <span className="nav-text hide-s">{session.user.name}</span>
      <button type="button" className="btn btn-small" onClick={logout}>
        Log out
      </button>
    </>
  );
}
