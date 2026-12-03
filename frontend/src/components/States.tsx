import type { ReactNode } from "react";
import { describeError, type ErrorContext } from "../domain/errors.ts";

/** Skeleton rows while a block loads for the first time. */
export function Loading({ rows = 3, label = "Loading" }: { rows?: number; label?: string }) {
  return (
    <div className="state skeleton" role="status" aria-label={label}>
      {Array.from({ length: rows }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: static placeholder rows
        <span key={i} style={{ width: `${92 - i * 14}%` }} />
      ))}
    </div>
  );
}

export function Empty({ children }: { children: ReactNode }) {
  return <p className="state muted">{children}</p>;
}

export function ErrorState({
  error,
  onRetry,
  context = "load",
}: {
  error: unknown;
  onRetry?: () => void;
  context?: ErrorContext;
}) {
  const view = describeError(error, context);
  return (
    <div className="state state-error" role="alert">
      <span>{view.message}</span>
      {view.requestId && <span className="mono muted">Request {view.requestId}</span>}
      {onRetry && (
        <button type="button" className="btn btn-small" onClick={onRetry}>
          Retry
        </button>
      )}
    </div>
  );
}

/** An error line inside a form, with the request ID in small print. */
export function FormError({ error, context }: { error: unknown; context: ErrorContext }) {
  if (!error) return null;
  const view = describeError(error, context);
  return (
    <div className="form-error" role="alert">
      {view.message}
      {view.requestId && <span className="request-id">Request {view.requestId}</span>}
    </div>
  );
}
