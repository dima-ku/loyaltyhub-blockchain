import { ApiError } from "../api/client.ts";

/** Where the error happened; some codes need a context-specific sentence (spec 001, Behavior 3). */
export type ErrorContext = "login" | "register" | "purchase" | "redemption" | "decision" | "load";

export interface ErrorView {
  message: string;
  /** Shown in small print under server errors. */
  requestId?: string;
}

export const UNAVAILABLE = "The service is unavailable. Try again.";

export function describeError(error: unknown, context: ErrorContext = "load"): ErrorView {
  if (!(error instanceof ApiError)) return { message: UNAVAILABLE };
  const view = (message: string): ErrorView =>
    error.requestId ? { message, requestId: error.requestId } : { message };

  switch (error.code) {
    case "invalid_credentials":
      return view("Wrong email or password");
    case "validation_error":
    case "invalid_json":
      return view(error.message);
    case "conflict":
      if (context === "register") return view("This email is already registered. Log in instead.");
      if (context === "purchase") return view("This receipt number is already used.");
      return view("Already exists");
    case "insufficient_balance":
      return view("Not enough available LT");
    case "invalid_state":
      if (context === "purchase") return view("The amount is too small to earn 1 LT");
      if (context === "decision") return view("This request was already decided.");
      return view("This action is not possible in the current state");
    case "forbidden":
      if (context === "purchase") return view("Your partner account is not active");
      if (context === "redemption") return view("This partner is not active");
      return view("Your account cannot do this");
    case "not_found":
      if (context === "purchase") return view("No LoyaltyHub customer with this email");
      return view("Not found. Refresh the page.");
    case "unauthorized":
      return view("Your session has ended. Log in again.");
    case "internal_error":
    case "not_ready":
      return view(UNAVAILABLE);
    case "network_error":
      return { message: UNAVAILABLE };
    default:
      return view(error.message || UNAVAILABLE);
  }
}
