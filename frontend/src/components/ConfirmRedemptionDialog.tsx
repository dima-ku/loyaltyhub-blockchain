import { useEffect, useState } from "react";
import { ApiError } from "../api/client.ts";
import { api } from "../api/endpoints.ts";
import type { Redemption } from "../api/types.ts";
import { formatDateTime, formatLt, formatRub } from "../domain/format.ts";
import "../pages/PartnerDashboard.css";
import { Dialog } from "./Dialog.tsx";
import { FormError } from "./States.tsx";

export type Decision = "confirmed" | "rejected";

/**
 * The partner reviews a customer's request to spend LT at the till (spec 001, Behavior 26).
 * Confirm sends it to the chain; Reject asks once more first.
 */
export function ConfirmRedemptionDialog({
  redemption,
  partnerName,
  onClose,
  onDecided,
  onStale,
}: {
  /** The request under review; null keeps the dialog closed. */
  redemption: Redemption | null;
  partnerName: string;
  onClose: () => void;
  onDecided: (decision: Decision, redemption: Redemption) => void;
  /** The request was decided elsewhere (409 invalid_state): the list should reload. */
  onStale: () => void;
}) {
  const [step, setStep] = useState<"review" | "reject">("review");
  const [sending, setSending] = useState<Decision | null>(null);
  const [error, setError] = useState<unknown>(null);
  const requestId = redemption?.id;

  // A new request starts at the first step with no error.
  useEffect(() => {
    if (!requestId) return;
    setStep("review");
    setError(null);
    setSending(null);
  }, [requestId]);

  const stale = error instanceof ApiError && error.code === "invalid_state";

  async function decide(decision: Decision) {
    if (!redemption || sending) return;
    setSending(decision);
    setError(null);
    try {
      if (decision === "confirmed") await api.confirmRedemption(redemption.id);
      else await api.rejectRedemption(redemption.id);
      onDecided(decision, redemption);
    } catch (reason) {
      setError(reason);
      if (reason instanceof ApiError && reason.code === "invalid_state") onStale();
    } finally {
      setSending(null);
    }
  }

  const lt = redemption?.amount_lt ?? 0;

  return (
    <Dialog open={redemption !== null} title="Review request" onClose={onClose}>
      {redemption && (
        <>
          <div className="pd-claim">
            <p className="pd-claim-lt">{formatLt(lt)}</p>
            <p className="pd-claim-rub">= {formatRub(lt)} off this bill</p>
          </div>

          <dl className="pd-facts">
            <div>
              <dt>Customer</dt>
              <dd>{redemption.client_email || "Unknown customer"}</dd>
            </div>
            <div>
              <dt>Partner</dt>
              <dd>{partnerName}</dd>
            </div>
            <div>
              <dt>Requested</dt>
              <dd>{formatDateTime(redemption.created_at)}</dd>
            </div>
            <div>
              <dt>Request ID</dt>
              <dd className="mono">{redemption.id}</dd>
            </div>
          </dl>

          <p className="note warn">
            This request is not linked to a receipt in LoyaltyHub. Check the customer's bill and
            take {formatRub(lt)} off it before you confirm.
          </p>

          <FormError error={error} context="decision" />

          {stale ? (
            <div className="dialog-actions">
              <button type="button" className="btn" onClick={onClose}>
                Close
              </button>
            </div>
          ) : step === "review" ? (
            <>
              <div className="dialog-actions">
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={sending !== null}
                  onClick={() => decide("confirmed")}
                >
                  {sending === "confirmed" ? "Confirming…" : `Confirm ${formatLt(lt)}`}
                </button>
                <button
                  type="button"
                  className="btn"
                  disabled={sending !== null}
                  onClick={() => setStep("reject")}
                >
                  Reject
                </button>
              </div>
              <p className="muted">
                Confirm writes the redemption to the local test chain. LoyaltyHub signs it with the
                key it keeps for the customer.
              </p>
            </>
          ) : (
            <div className="pd-reject">
              <p>
                <strong>Reject this request?</strong> The customer keeps the {formatLt(lt)} and gets
                no discount.
              </p>
              <div className="dialog-actions">
                <button
                  type="button"
                  className="btn btn-ink"
                  disabled={sending !== null}
                  onClick={() => decide("rejected")}
                >
                  {sending === "rejected" ? "Rejecting…" : "Yes, reject"}
                </button>
                <button
                  type="button"
                  className="btn"
                  disabled={sending !== null}
                  onClick={() => setStep("review")}
                >
                  Back
                </button>
              </div>
            </div>
          )}
        </>
      )}
    </Dialog>
  );
}
