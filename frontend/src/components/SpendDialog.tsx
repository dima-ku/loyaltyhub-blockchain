import { type CSSProperties, type FormEvent, useId, useState } from "react";
import { ApiError } from "../api/client.ts";
import { api } from "../api/endpoints.ts";
import type { Partner, Redemption } from "../api/types.ts";
import { colorOf, initial } from "../domain/colors.ts";
import { formatLt, formatRub } from "../domain/format.ts";
import { Dialog } from "./Dialog.tsx";
import { FormError } from "./States.tsx";

export const NOT_ENOUGH = "Not enough available LT";

interface SpendDialogProps {
  open: boolean;
  onClose: () => void;
  /** Active partners in colour order. */
  partners: readonly Partner[];
  colors: ReadonlyMap<string, string>;
  /** The wallet's available LT. */
  available: number;
  /** The request was accepted: it now waits for the partner. */
  onRequested: (redemption: Redemption) => void;
  /** The server said the balance is too low: the wallet should reload. */
  onInsufficient: () => void;
  /**
   * A spend of this customer is being written to the chain. A new request then waits: it would make
   * the backend re-read the wallet during the burn, which can stall its worker (spec 001, Risks).
   */
  writing: boolean;
}

/** Spend LT at a partner (spec 001, Behavior 19). Styles: CustomerDashboard.css, prefix `sd-`. */
export function SpendDialog({ open, onClose, ...form }: SpendDialogProps) {
  return (
    <Dialog open={open} title="Spend LT" onClose={onClose}>
      {/* Mounted only while open, so every opening starts with an empty form. */}
      <SpendForm {...form} onCancel={onClose} />
    </Dialog>
  );
}

function SpendForm({
  partners,
  colors,
  available,
  onRequested,
  onInsufficient,
  writing,
  onCancel,
}: Omit<SpendDialogProps, "open" | "onClose"> & { onCancel: () => void }) {
  const ids = useId();
  const [partnerId, setPartnerId] = useState<string | null>(null);
  const [raw, setRaw] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const [sending, setSending] = useState(false);
  const [serverError, setServerError] = useState<unknown>(null);

  const partner = partners.find((p) => p.id === partnerId);
  const text = raw.trim();
  const amount = /^\d+$/.test(text) ? Number(text) : Number.NaN;
  const over = amount > available;
  const amountError =
    text === ""
      ? submitted
        ? "Enter how many LT to spend"
        : null
      : !Number.isInteger(amount)
        ? "Whole LT only, for example 30"
        : amount < 1
          ? "At least 1 LT"
          : over
            ? NOT_ENOUGH
            : null;
  const partnerError = submitted && !partner ? "Choose a partner" : null;
  const valid = Boolean(partner) && amountError === null && text !== "";

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSubmitted(true);
    if (!valid || !partner || sending || writing) return;
    setSending(true);
    setServerError(null);
    try {
      const redemption = await api.requestRedemption({ partner_id: partner.id, amount_lt: amount });
      onRequested(redemption);
    } catch (error) {
      setServerError(error);
      if (error instanceof ApiError && error.code === "insufficient_balance") onInsufficient();
    } finally {
      setSending(false);
    }
  };

  return (
    <form className="form sd" onSubmit={submit} noValidate>
      <fieldset className="sd-partners" aria-describedby={partnerError ? `${ids}-perr` : undefined}>
        <legend className="label">Where do you spend it?</legend>
        {partners.length === 0 ? (
          <p className="muted">No partner accepts LT right now.</p>
        ) : (
          <div className="sd-cards">
            {partners.map((p) => (
              <label
                key={p.id}
                className="sd-card"
                style={{ "--c": colorOf(colors, p.id) } as CSSProperties}
              >
                <input
                  type="radio"
                  name={`${ids}-partner`}
                  value={p.id}
                  checked={partnerId === p.id}
                  onChange={() => setPartnerId(p.id)}
                />
                <span className="bullet" aria-hidden="true">
                  {initial(p.company_name)}
                </span>
                <span className="sd-card-name">{p.company_name}</span>
              </label>
            ))}
          </div>
        )}
        {partnerError && (
          <p className="error" id={`${ids}-perr`}>
            {partnerError}
          </p>
        )}
      </fieldset>

      <div className="field">
        <label htmlFor={`${ids}-amount`}>How many LT</label>
        <input
          id={`${ids}-amount`}
          inputMode="numeric"
          autoComplete="off"
          value={raw}
          onChange={(event) => setRaw(event.target.value)}
          aria-invalid={amountError ? true : undefined}
          aria-describedby={`${ids}-hint${amountError ? ` ${ids}-aerr` : ""}`}
        />
        {amountError && (
          <p className="error" id={`${ids}-aerr`}>
            {amountError}
          </p>
        )}
        <p className="hint" id={`${ids}-hint`}>
          Whole LT from 1 to {available}. You have {formatLt(available)} available.
        </p>
      </div>

      <div className="sd-preview" aria-live="polite">
        {valid && partner ? (
          <>
            <strong>
              {formatRub(amount)} off at {partner.company_name}
            </strong>
            <span>Available after this request: {formatLt(available - amount)}</span>
          </>
        ) : (
          <span className="muted">Choose a partner and an amount to see your discount.</span>
        )}
      </div>

      <p className="note">
        {partner?.company_name ?? "The partner"} confirms the request at the till. Until then these
        LT are reserved; if the partner rejects the request, they return to your available balance.
      </p>

      <FormError error={serverError} context="redemption" />
      {writing && (
        <p className="note warn" role="status">
          Your last spend is being written to the chain. You can send this request in a moment.
        </p>
      )}

      <div className="dialog-actions">
        <button type="submit" className="btn btn-primary" disabled={sending || over || writing}>
          {sending ? "Sending…" : "Request spend"}
        </button>
        <button type="button" className="btn" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </form>
  );
}
