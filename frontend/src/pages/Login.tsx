import { type FormEvent, useRef, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { useSession } from "../auth/SessionContext.tsx";
import { afterLogin } from "../auth/session.ts";
import { FormError } from "../components/States.tsx";
import { AuthPage, Field, SignedInNote } from "./Register.tsx";

// /login (spec 001, Behavior 2 and 17).

type FieldName = "email" | "password";
type Errors = Partial<Record<FieldName, string>>;

/** The API's email rule, x@y.z (the same as on Register). */
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function validate(email: string, password: string): Errors {
  const errors: Errors = {};
  if (!EMAIL_PATTERN.test(email.trim())) errors.email = "Enter an email like name@example.com";
  if (!password) errors.password = "Enter your password";
  return errors;
}

const ADMIN_NOTE = "Admin accounts use the API's Swagger UI at http://localhost:8080/docs/";

export function Login() {
  const { session, login } = useSession();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const next = params.get("next");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const [admin, setAdmin] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);

  const errors = submitted ? validate(email, password) : {};

  // While sending, the session appears before the navigation; keep the form until then.
  if (session && !sending) {
    return (
      <AuthPage title="You are already logged in" aside="login">
        <SignedInNote session={session} />
      </AuthPage>
    );
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (sending) return;
    setSubmitted(true);
    setError(null);
    setAdmin(false);
    const found = validate(email, password);
    const first = (["email", "password"] as const).find((f) => found[f]);
    if (first) {
      formRef.current?.querySelector<HTMLInputElement>(`[name="${first}"]`)?.focus();
      return;
    }

    setSending(true);
    try {
      const result = await login(email, password);
      if (result.kind === "admin") {
        // No admin session is stored; the page stays (spec 001, Behavior 2).
        setAdmin(true);
        setSending(false);
        return;
      }
      navigate(afterLogin(result.user.role, next) ?? "/", { replace: true });
    } catch (caught) {
      setError(caught);
      setSending(false);
    }
  }

  return (
    <AuthPage
      title="Log in"
      lede={next ? "Log in to continue." : "Customers and partners log in here."}
      aside="login"
    >
      <form ref={formRef} className="form auth-form" noValidate onSubmit={onSubmit}>
        <Field
          id="login-email"
          name="email"
          type="email"
          label="Email"
          autoComplete="username"
          spellCheck={false}
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          error={errors.email}
        />
        <Field
          id="login-password"
          name="password"
          type="password"
          label="Password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          error={errors.password}
        />

        <FormError error={error} context="login" />
        {admin && (
          <p className="note auth-admin" role="status">
            {ADMIN_NOTE}
          </p>
        )}

        <button type="submit" className="btn btn-primary auth-submit" disabled={sending}>
          {sending ? "Logging in…" : "Log in"}
        </button>
      </form>

      <p className="auth-alt">
        No account yet?
        <Link className="btn-link" to="/register">
          Create one
        </Link>
      </p>
    </AuthPage>
  );
}
