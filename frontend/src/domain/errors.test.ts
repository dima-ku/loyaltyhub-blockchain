import { describe, expect, it } from "vitest";
import { ApiError } from "../api/client.ts";
import { describeError, UNAVAILABLE } from "./errors.ts";

const err = (code: string, status = 409, message = "server text") =>
  new ApiError(status, code, message, "req-7");

describe("describeError", () => {
  it("gives each code of spec 001 its message", () => {
    expect(describeError(err("invalid_credentials", 401), "login").message).toBe(
      "Wrong email or password",
    );
    expect(describeError(err("conflict"), "register").message).toMatch(/already registered/);
    expect(describeError(err("conflict"), "purchase").message).toBe(
      "This receipt number is already used.",
    );
    expect(describeError(err("insufficient_balance")).message).toBe("Not enough available LT");
    expect(describeError(err("not_found", 404), "purchase").message).toBe(
      "No LoyaltyHub customer with this email",
    );
    expect(describeError(err("not_found", 404), "decision").message).toBe(
      "Not found. Refresh the page.",
    );
    expect(describeError(err("forbidden", 403), "purchase").message).toBe(
      "Your partner account is not active",
    );
    expect(describeError(err("forbidden", 403), "redemption").message).toBe(
      "This partner is not active",
    );
    expect(describeError(err("invalid_state"), "purchase").message).toBe(
      "The amount is too small to earn 1 LT",
    );
    expect(describeError(err("invalid_state"), "decision").message).toBe(
      "This request was already decided.",
    );
  });

  it("shows the API's own text for validation errors", () => {
    const text = "partner_id and positive amount_lt are required";
    expect(describeError(err("validation_error", 400, text), "redemption").message).toBe(text);
  });

  it("keeps the request ID and hides internal details", () => {
    expect(describeError(err("internal_error", 500))).toEqual({
      message: UNAVAILABLE,
      requestId: "req-7",
    });
    expect(describeError(new ApiError(502, "network_error", "x"))).toEqual({
      message: UNAVAILABLE,
    });
    expect(describeError(new TypeError("x")).message).toBe(UNAVAILABLE);
  });
});
