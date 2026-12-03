import { useState } from "react";
import { Dialog } from "../components/Dialog.tsx";
import { DEMO_PARTNERS } from "../data/demoPartners.ts";
import { Landing } from "./Landing.tsx";

/** Hero clips in play order. The bookshop clip (9.2 MB) is left out of the public build. */
const CLIPS = [
  "/video/6683369-hd_1280_720_25fps.mp4",
  "/video/6683943-hd_1280_720_25fps.mp4",
  "/video/5261362-hd_1280_720_30fps.mp4",
];

/** The public landing (Vercel): demo partners, and a note instead of the dashboards. */
export function StaticLanding() {
  const [noteOpen, setNoteOpen] = useState(false);
  const open = () => setNoteOpen(true);

  return (
    <>
      <Landing
        nav={
          <>
            <a className="hide-s" href="#partners">
              Partners
            </a>
            <a className="hide-s" href="#how">
              How it works
            </a>
            <button type="button" className="btn btn-small" onClick={open}>
              Log in
            </button>
            <button type="button" className="btn btn-small btn-ink hide-s" onClick={open}>
              Register
            </button>
          </>
        }
        partners={{ state: "ready", partners: DEMO_PARTNERS, demo: true }}
        plainProof
        clips={CLIPS}
        ctas={
          <>
            <button type="button" className="btn btn-primary" onClick={open}>
              Create account
            </button>
            <button type="button" className="btn" onClick={open}>
              Log in
            </button>
          </>
        }
        joinCta={
          <button type="button" className="btn btn-ink" onClick={open}>
            Become a partner
          </button>
        }
      />
      <Dialog open={noteOpen} title="The dashboards run locally" onClose={() => setNoteOpen(false)}>
        <p>
          Accounts, the customer and partner dashboards and the proof panel run with the team's API
          on a local test network (chain ID 31337, no real money). This public page shows the
          landing only, with the demo partners.
        </p>
        <div className="dialog-actions">
          <button type="button" className="btn btn-ink" onClick={() => setNoteOpen(false)}>
            Got it
          </button>
        </div>
      </Dialog>
    </>
  );
}
