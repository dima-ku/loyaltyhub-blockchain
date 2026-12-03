import { type FormEvent, useId, useState } from "react";
import { ApiError } from "../api/client.ts";
import { api } from "../api/endpoints.ts";
import type { Purchase } from "../api/types.ts";
import { bonusFor, minBillFor, receiptNumber } from "../domain/bonus.ts";
import { formatLt, formatRub } from "../domain/format.ts";
import "../pages/PartnerDashboard.css";
import { FormError } from "./States.tsx";
import { StatusBadge } from "./StatusBadge.tsx";

const MAX_RUB = 1_000_000_000;
const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

type Field = "receipt" | "email" | "amount";

/** Whole rubles typed by the cashier; spaces are allowed as thousands separators. */
function parseAmount(value: string): number | null {
  const digits = value.replace(/\s/g, "");
  if (!/^\d+$/.test(digits)) return null;
  const amount = Number(digits);
  return amount >= 1 && amount <= MAX_RUB ? amount : null;
}

function fieldErrors(
  receipt: string,
  email: string,
  amount: string,
): Partial<Record<Field, string>> {
  const errors: Partial<Record<Field, string>> = {};
  if (!receipt.trim()) errors.receipt = "Enter the receipt number";
  if (!EMAIL.test(email.trim())) errors.email = "Enter the customer's email, like name@example.com";
  if (parseAmount(amount) === null) errors.amount = "Enter whole rubles from 1 to 1 000 000 000";
  return errors;
}

/**
 * Records a purchase for a customer (spec 001, Behavior 24). The partner's rate gives a live LT
 * preview; a bill too small to earn 1 LT cannot be sent.
 */
export function PurchaseForm({
  percent,
  disabledReason,
  recent,
  onCreated,
}: {
  /** The partner's bonus percent; unknown until the admin activates the account. */
  percent: number | undefined;
  /** Set when the partner may not record purchases; the form is shown but locked. */
  disabledReason?: string;
  /** The last purchase this form created, as the purchases list now reports it. */
  recent?: Purchase;
  onCreated: (purchase: Purchase) => void;
}) {
  const id = useId();
  const [receipt, setReceipt] = useState(() => receiptNumber(new Date()));
  const [email, setEmail] = useState("");
  const [amount, setAmount] = useState("");
  const [touched, setTouched] = useState<Partial<Record<Field, boolean>>>({});
  const [submitted, setSubmitted] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<unknown>(null);

  const locked = Boolean(disabledReason) || percent === undefined;
  const errors = fieldErrors(receipt, email, amount);
  const shown = (field: Field) => (submitted || touched[field] ? errors[field] : undefined);
  const serverCode = error instanceof ApiError ? error.code : null;

  const rub = parseAmount(amount);
  const earns = rub !== null && percent !== undefined ? bonusFor(rub, percent) : null;
  const tooSmall = earns === 0;

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitted(true);
    if (locked || sending || tooSmall || Object.keys(errors).length > 0 || rub === null) return;
    setSending(true);
    setError(null);
    try {
      const purchase = await api.createPurchase({
        external_id: receipt.trim(),
        client_email: email.trim(),
        amount_rub: rub,
      });
      onCreated(purchase);
      setReceipt(receiptNumber(new Date()));
      setEmail("");
      setAmount("");
      setTouched({});
      setSubmitted(false);
    } catch (reason) {
      setError(reason);
    } finally {
      setSending(false);
    }
  }

  const describedBy = (field: Field, hint?: boolean) =>
    [hint ? `${id}-${field}-hint` : "", shown(field) ? `${id}-${field}-error` : ""]
      .filter(Boolean)
      .join(" ") || undefined;

  return (
    <form className="form pd-purchase" noValidate onSubmit={submit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`} className="pd-form-head">
        New purchase
      </h2>
      {disabledReason && <p className="note warn">{disabledReason}</p>}

      <fieldset className="pd-fieldset" disabled={locked}>
        <legend className="visually-hidden">Purchase details</legend>
        <div className="field">
          <label htmlFor={`${id}-receipt`}>Receipt number</label>
          <input
            id={`${id}-receipt`}
            value={receipt}
            autoComplete="off"
            spellCheck={false}
            aria-invalid={Boolean(shown("receipt")) || serverCode === "conflict"}
            aria-describedby={describedBy("receipt", true)}
            onChange={(event) => {
              setReceipt(event.target.value);
              setError(null);
            }}
            onBlur={() => setTouched((t) => ({ ...t, receipt: true }))}
          />
          <span id={`${id}-receipt-hint`} className="hint">
            From the till. Each receipt can earn LT once.
          </span>
          {shown("receipt") && (
            <span id={`${id}-receipt-error`} className="error">
              {shown("receipt")}
            </span>
          )}
        </div>

        <div className="field">
          <label htmlFor={`${id}-email`}>Customer email</label>
          <input
            id={`${id}-email`}
            type="email"
            inputMode="email"
            autoComplete="off"
            spellCheck={false}
            value={email}
            aria-invalid={Boolean(shown("email")) || serverCode === "not_found"}
            aria-describedby={describedBy("email")}
            onChange={(event) => {
              setEmail(event.target.value);
              setError(null);
            }}
            onBlur={() => setTouched((t) => ({ ...t, email: true }))}
          />
          {shown("email") && (
            <span id={`${id}-email-error`} className="error">
              {shown("email")}
            </span>
          )}
        </div>

        <div className="field">
          <label htmlFor={`${id}-amount`}>Bill, RUB</label>
          <input
            id={`${id}-amount`}
            inputMode="numeric"
            autoComplete="off"
            value={amount}
            aria-invalid={Boolean(shown("amount"))}
            aria-describedby={describedBy("amount")}
            onChange={(event) => {
              setAmount(event.target.value);
              setError(null);
            }}
            onBlur={() => setTouched((t) => ({ ...t, amount: true }))}
          />
          {shown("amount") && (
            <span id={`${id}-amount-error`} className="error">
              {shown("amount")}
            </span>
          )}
        </div>

        <div className={tooSmall ? "pd-preview is-warn" : "pd-preview"} aria-live="polite">
          {percent === undefined ? (
            <p className="muted">The LT rate is set when the admin activates your account.</p>
          ) : tooSmall ? (
            <p>
              <strong>Too small to earn 1 LT at {percent}%</strong>
              <span>Bills from {formatRub(minBillFor(percent))} earn LT.</span>
            </p>
          ) : earns !== null && rub !== null ? (
            <p>
              <span className="pd-preview-lt">+{formatLt(earns)}</span>
              <span>
                Customer earns {formatLt(earns)}: {percent}% of {formatRub(rub)}, rounded down.
              </span>
            </p>
          ) : (
            <p className="muted">Customer earns {percent}% of the bill in LT, rounded down.</p>
          )}
        </div>

        <FormError error={error} context="purchase" />

        <button type="submit" className="btn btn-primary pd-submit" disabled={sending || tooSmall}>
          {sending ? "Recording…" : "Record purchase"}
        </button>
      </fieldset>

      {recent && (
        <div className="pd-recent" role="status">
          <p>
            <strong>Recorded {recent.external_id}</strong>
            <span>
              +{formatLt(recent.bonus_lt)}
              {recent.client_email ? ` for ${recent.client_email}` : ""}
            </span>
          </p>
          <StatusBadge status={recent.status} />
        </div>
      )}
    </form>
  );
}
