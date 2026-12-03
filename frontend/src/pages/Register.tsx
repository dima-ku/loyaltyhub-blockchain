import {
  type CSSProperties,
  type FormEvent,
  type InputHTMLAttributes,
  type ReactNode,
  useRef,
  useState,
} from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { api } from "../api/endpoints.ts";
import { useSession } from "../auth/SessionContext.tsx";
import { homeFor, type Session } from "../auth/session.ts";
import { Footer } from "../components/Footer.tsx";
import { Header } from "../components/Header.tsx";
import { SessionNav } from "../components/SessionNav.tsx";
import { FormError } from "../components/States.tsx";
import type { ErrorContext } from "../domain/errors.ts";
import "./Auth.css";

// /register (spec 001, Behavior 16). The page shell, field and side panel below are shared with
// Login.tsx.

type AccountType = "customer" | "partner";
type FieldName = "name" | "company" | "email" | "password";
type Values = Record<FieldName, string>;
type Errors = Partial<Record<FieldName, string>>;

const FIELD_ORDER: FieldName[] = ["name", "company", "email", "password"];
const EMPTY: Values = { name: "", company: "", email: "", password: "" };

/** The API's email rule, x@y.z (the same as on Login). */
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** Client rules matching the API: non-empty names, email x@y.z, password of at least 8. */
function validate(type: AccountType, v: Values): Errors {
  const errors: Errors = {};
  if (!v.name.trim()) {
    errors.name = type === "partner" ? "Enter the representative's name" : "Enter your name";
  }
  if (type === "partner" && !v.company.trim()) errors.company = "Enter the company name";
  if (!EMAIL_PATTERN.test(v.email.trim())) errors.email = "Enter an email like name@example.com";
  if (v.password.length < 8) errors.password = "The password needs at least 8 characters";
  return errors;
}

export function Register() {
  const { session, login } = useSession();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const type: AccountType = params.get("type") === "partner" ? "partner" : "customer";
  const [values, setValues] = useState<Values>(EMPTY);
  const [submitted, setSubmitted] = useState(false);
  const [sending, setSending] = useState(false);
  const [failure, setFailure] = useState<{ error: unknown; context: ErrorContext } | null>(null);
  const formRef = useRef<HTMLFormElement>(null);

  // Field errors show after the first submit and then follow the input.
  const errors = submitted ? validate(type, values) : {};

  // While sending, the session appears before the navigation; keep the form until then.
  if (session && !sending) {
    return (
      <AuthPage
        title="You are already logged in"
        aside={session.user.role === "partner" ? "partner" : "customer"}
      >
        <SignedInNote session={session} />
      </AuthPage>
    );
  }

  function choose(next: AccountType) {
    if (next === type) return;
    setParams(
      (prev) => {
        const p = new URLSearchParams(prev);
        if (next === "partner") p.set("type", "partner");
        else p.delete("type");
        return p;
      },
      { replace: true },
    );
    setSubmitted(false);
    setFailure(null);
  }

  const update = (field: FieldName) => (event: { target: { value: string } }) =>
    setValues((v) => ({ ...v, [field]: event.target.value }));

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (sending) return;
    setSubmitted(true);
    setFailure(null);
    const found = validate(type, values);
    const first = FIELD_ORDER.find((f) => found[f]);
    if (first) {
      formRef.current?.querySelector<HTMLInputElement>(`[name="${first}"]`)?.focus();
      return;
    }

    setSending(true);
    const email = values.email.trim();
    try {
      if (type === "partner") {
        await api.registerPartner({
          representative_name: values.name.trim(),
          company_name: values.company.trim(),
          email,
          password: values.password,
        });
      } else {
        await api.registerClient({ name: values.name.trim(), email, password: values.password });
      }
    } catch (error) {
      setFailure({ error, context: "register" });
      setSending(false);
      return;
    }

    try {
      const result = await login(email, values.password);
      const home = result.kind === "ok" ? homeFor(result.user.role) : null;
      navigate(home ?? "/", { replace: true });
    } catch (error) {
      setFailure({ error, context: "login" });
      setSending(false);
    }
  }

  const partner = type === "partner";

  return (
    <AuthPage
      title="Create an account"
      lede="Customers earn LT at one shop and spend them at another. Partners give LT and accept them."
      aside={type}
    >
      <form ref={formRef} className="form auth-form" noValidate onSubmit={onSubmit}>
        <fieldset className="auth-type" disabled={sending}>
          <legend>Account type</legend>
          <div className="segmented">
            <button type="button" aria-pressed={!partner} onClick={() => choose("customer")}>
              Customer
            </button>
            <button type="button" aria-pressed={partner} onClick={() => choose("partner")}>
              Partner
            </button>
          </div>
        </fieldset>

        <Field
          id="reg-name"
          name="name"
          label={partner ? "Representative name" : "Your name"}
          autoComplete="name"
          value={values.name}
          onChange={update("name")}
          error={errors.name}
        />
        {partner && (
          <Field
            id="reg-company"
            name="company"
            label="Company name"
            autoComplete="organization"
            value={values.company}
            onChange={update("company")}
            error={errors.company}
          />
        )}
        <Field
          id="reg-email"
          name="email"
          type="email"
          label="Email"
          autoComplete="email"
          spellCheck={false}
          value={values.email}
          onChange={update("email")}
          error={errors.email}
        />
        <Field
          id="reg-password"
          name="password"
          type="password"
          label="Password"
          autoComplete="new-password"
          hint="At least 8 characters"
          value={values.password}
          onChange={update("password")}
          error={errors.password}
        />

        {partner && (
          <p className="note auth-pending">
            A new partner account waits until the LoyaltyHub admin activates it and sets your bonus
            percent.
          </p>
        )}

        {failure && <FormError error={failure.error} context={failure.context} />}
        {failure?.context === "login" && (
          <p>
            Your account was created. <Link to="/login">Log in</Link> to continue.
          </p>
        )}

        <button type="submit" className="btn btn-primary auth-submit" disabled={sending}>
          {sending ? "Creating account…" : partner ? "Create partner account" : "Create account"}
        </button>
      </form>

      <p className="auth-alt">
        Already have an account?
        <Link className="btn-link" to="/login">
          Log in
        </Link>
      </p>
    </AuthPage>
  );
}

// Shared with Login.tsx ---------------------------------------------------------------------

type AsideKind = "customer" | "partner" | "login";

/** Header, the form column and the side panel with a route drawing, then the footer. */
export function AuthPage({
  title,
  lede,
  aside,
  children,
}: {
  title: string;
  lede?: ReactNode;
  aside: AsideKind;
  children: ReactNode;
}) {
  return (
    <>
      <Header>
        <SessionNav />
      </Header>
      <main className="wrap auth">
        <section className="auth-main" aria-labelledby="auth-title">
          <h1 id="auth-title">{title}</h1>
          {lede && <p className="auth-lede">{lede}</p>}
          {children}
        </section>
        <AuthAside kind={aside} />
      </main>
      <Footer />
    </>
  );
}

/** A labelled input with its hint or its error under it. */
export function Field({
  id,
  label,
  hint,
  error,
  ...input
}: {
  id: string;
  label: string;
  hint?: string;
  error?: string;
} & InputHTMLAttributes<HTMLInputElement>) {
  // The error replaces the hint while it shows.
  const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        {...input}
      />
      {error ? (
        <p className="error" id={`${id}-error`}>
          {error}
        </p>
      ) : (
        hint && (
          <p className="hint" id={`${id}-hint`}>
            {hint}
          </p>
        )
      )}
    </div>
  );
}

/** Shown instead of the form to a user who already has a session. */
export function SignedInNote({ session }: { session: Session }) {
  const home = homeFor(session.user.role);
  return (
    <div className="auth-signed">
      <p>
        You are logged in as <strong>{session.user.name}</strong>{" "}
        <span className="auth-email">({session.user.email})</span>.
      </p>
      {home && (
        <Link className="btn btn-primary" to={home}>
          {session.user.role === "partner" ? "Open your business dashboard" : "Open your dashboard"}
        </Link>
      )}
    </div>
  );
}

const ASIDE: Record<AsideKind, { title: string; stops: { text: string; color: string }[] }> = {
  customer: {
    title: "With a customer account",
    stops: [
      { text: "One LT balance that works at every partner shop.", color: "var(--mira)" },
      { text: "Spend it at any partner: 1 LT takes 1 RUB off the bill.", color: "var(--mira)" },
      {
        text: "No wallet app to install. LoyaltyHub keeps your wallet's key and signs your redemption when the partner confirms it.",
        color: "var(--mira)",
      },
    ],
  },
  partner: {
    title: "With a partner account",
    stops: [
      {
        text: "New customers from the shops next door: they spend LT earned at other partners with you.",
        color: "var(--ink)",
      },
      {
        text: "You confirm each spend at the till before it is written to the chain.",
        color: "var(--ink)",
      },
      {
        text: "The contract records what partners owe each other; you settle in rubles outside the chain.",
        color: "var(--ink)",
      },
    ],
  },
  login: {
    title: "One login for both sides",
    stops: [
      {
        text: "Customers see their balance and spend LT at any partner.",
        color: "var(--mira)",
      },
      { text: "Partners record purchases and confirm spends at the till.", color: "var(--ink)" },
      {
        text: "Each confirmed operation links to its transaction on the local test chain.",
        color: "var(--line-2)",
      },
    ],
  },
};

function AuthAside({ kind }: { kind: AsideKind }) {
  const content = ASIDE[kind];
  return (
    <aside className="panel auth-side" aria-labelledby="auth-side-title">
      {kind === "partner" ? <PartnerRoute /> : <CustomerRoute />}
      <h2 id="auth-side-title">{content.title}</h2>
      <ol className="auth-stops">
        {content.stops.map((stop) => (
          <li key={stop.text} style={{ "--c": stop.color } as CSSProperties}>
            {stop.text}
          </li>
        ))}
      </ol>
    </aside>
  );
}

/** Three shops' lines meet at the customer and run on to any partner. */
function CustomerRoute() {
  return (
    <svg
      className="auth-map"
      viewBox="0 0 360 168"
      role="img"
      aria-label="Lines from a café, a bookshop and a bakery meet at you and run on to any partner"
    >
      <g fill="none" strokeLinejoin="round" strokeWidth="8">
        <path d="M100 28H130L168 76H340" stroke="var(--line-1)" />
        <path d="M100 88H340" stroke="var(--line-2)" />
        <path d="M100 148H130L168 100H340" stroke="var(--line-3)" />
      </g>
      <circle className="auth-stn" cx="100" cy="28" r="12" />
      <circle className="auth-stn" cx="100" cy="88" r="12" />
      <circle className="auth-stn" cx="100" cy="148" r="12" />
      <rect className="auth-xchg" x="186" y="58" width="36" height="60" rx="18" />
      <rect className="auth-stn" x="318" y="58" width="36" height="60" rx="18" />
      <circle className="auth-tok" cx="270" cy="76" r="17" />
      <text className="auth-on" x="270" y="82" textAnchor="middle">
        LT
      </text>
      <text x="78" y="34" textAnchor="end">
        Café
      </text>
      <text x="78" y="94" textAnchor="end">
        Books
      </text>
      <text x="78" y="154" textAnchor="end">
        Bakery
      </text>
      <text className="auth-who" x="204" y="150" textAnchor="middle">
        You
      </text>
      <text x="356" y="150" textAnchor="end">
        Any partner
      </text>
    </svg>
  );
}

/** Customers bring LT from other shops to yours; the debt runs back as a dashed line. */
function PartnerRoute() {
  return (
    <svg
      className="auth-map"
      viewBox="0 0 360 164"
      role="img"
      aria-label="A customer brings LT from a café and a bakery to your shop; the café's debt to you runs back as a dashed line"
    >
      <g fill="none" strokeLinejoin="round">
        <path
          d="M336 72V44Q336 24 316 24H120Q100 24 100 44V52"
          stroke="var(--line-1)"
          strokeWidth="6"
          strokeDasharray="12 8"
        />
        <path d="M100 64H128L156 92H336" stroke="var(--line-1)" strokeWidth="8" />
        <path d="M100 136H128L156 104H336" stroke="var(--line-3)" strokeWidth="8" />
      </g>
      <rect className="auth-chip" x="132" y="8" width="168" height="32" rx="16" />
      <text x="216" y="30" textAnchor="middle">
        Café owes you
      </text>
      <circle className="auth-stn" cx="100" cy="64" r="12" />
      <circle className="auth-stn" cx="100" cy="136" r="12" />
      <rect className="auth-xchg" x="186" y="72" width="36" height="52" rx="18" />
      <rect className="auth-stn" x="318" y="72" width="36" height="52" rx="18" />
      <circle className="auth-tok" cx="270" cy="92" r="17" />
      <text className="auth-on" x="270" y="98" textAnchor="middle">
        LT
      </text>
      <text x="78" y="70" textAnchor="end">
        Café
      </text>
      <text x="78" y="142" textAnchor="end">
        Bakery
      </text>
      <text className="auth-who" x="204" y="152" textAnchor="middle">
        Customer
      </text>
      <text x="356" y="152" textAnchor="end">
        Your shop
      </text>
    </svg>
  );
}
