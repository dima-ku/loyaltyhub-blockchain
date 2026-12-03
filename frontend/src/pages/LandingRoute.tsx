import { Link } from "react-router";
import { api } from "../api/endpoints.ts";
import { useSession } from "../auth/SessionContext.tsx";
import { homeFor } from "../auth/session.ts";
import { SessionNav } from "../components/SessionNav.tsx";
import { useQuery } from "../hooks/useQuery.ts";
import { Landing, type PartnersView, type ProofTerms } from "./Landing.tsx";

/** Hero clips in play order: barista, phone payment, bookshop, bakery. */
const CLIPS = [
  "/video/6683369-hd_1280_720_25fps.mp4",
  "/video/6683943-hd_1280_720_25fps.mp4",
  "/video/4860892-hd_1366_720_25fps.mp4",
  "/video/5261362-hd_1280_720_30fps.mp4",
];

/** The LoyaltyProgram events the proof panel decodes (src/chain/abi.ts). */
const PROOF_TERMS: ProofTerms = {
  accrued: "Accrued",
  redeemed: "Redeemed",
  consumed: "AllocationConsumed",
  debt: "DebtIncreased",
};

/** The landing on the live API: partners from GET /partners, links into the app. */
export function LandingRoute() {
  const { session } = useSession();
  const partners = useQuery("partners", (signal) => api.partners(signal));
  const view: PartnersView = partners.data
    ? { state: "ready", partners: partners.data.items, demo: false }
    : partners.error
      ? { state: "error", error: partners.error, retry: partners.refetch }
      : { state: "loading" };

  const home = session ? homeFor(session.user.role) : null;
  const ctas = home ? (
    <Link className="btn btn-primary" to={home}>
      Open your dashboard
    </Link>
  ) : (
    <>
      <Link className="btn btn-primary" to="/register">
        Create account
      </Link>
      <Link className="btn" to="/login">
        Log in
      </Link>
    </>
  );

  return (
    <Landing
      nav={<SessionNav landingLinks />}
      partners={view}
      plainProof={false}
      proofTerms={PROOF_TERMS}
      clips={CLIPS}
      ctas={ctas}
      joinCta={
        <Link className="btn btn-ink" to="/register?type=partner">
          Become a partner
        </Link>
      }
    />
  );
}
