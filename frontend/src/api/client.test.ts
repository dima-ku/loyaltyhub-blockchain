import { describe, expect, it, vi } from "vitest";
import { ApiError, createApiClient } from "./client.ts";

function reply(status: number, body: unknown): Promise<Response> {
  const text = typeof body === "string" ? body : JSON.stringify(body);
  return Promise.resolve(new Response(text, { status }));
}

describe("api client", () => {
  it("sends JSON with the bearer token and returns the body", async () => {
    const fetch = vi.fn((_input: RequestInfo | URL, _init?: RequestInit) =>
      reply(200, { balance: 40 }),
    );
    const api = createApiClient({ fetch, getToken: () => "jwt" });

    await expect(api.request("POST", "/x", { a: 1 })).resolves.toEqual({ balance: 40 });
    const [url, init] = fetch.mock.calls[0] ?? [];
    expect(url).toBe("/api/v1/x");
    expect(init?.headers).toMatchObject({
      authorization: "Bearer jwt",
      "content-type": "application/json",
    });
    expect(init?.body).toBe('{"a":1}');
  });

  it("parses the API error body", async () => {
    const api = createApiClient({
      fetch: () =>
        reply(409, {
          error: { code: "insufficient_balance", message: "Not enough available LT" },
          request_id: "r-1",
        }),
    });
    const error = await api.request("GET", "/x").catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 409, code: "insufficient_balance", requestId: "r-1" });
  });

  it("calls onUnauthorized on a 401 outside /auth/, with or without a token", async () => {
    const onUnauthorized = vi.fn();
    const body = { error: { code: "unauthorized", message: "expired" } };
    const withToken = createApiClient({
      fetch: () => reply(401, body),
      getToken: () => "old",
      onUnauthorized,
    });
    await expect(withToken.request("GET", "/me")).rejects.toMatchObject({ code: "unauthorized" });
    expect(onUnauthorized).toHaveBeenCalledTimes(1);

    // The stored token had expired and was dropped: the request went out without one.
    const expired = createApiClient({ fetch: () => reply(401, body), onUnauthorized });
    await expect(expired.request("GET", "/client/wallet")).rejects.toBeInstanceOf(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(2);

    // A wrong password on login is not a session ending.
    const login = createApiClient({ fetch: () => reply(401, body), onUnauthorized });
    await expect(login.request("POST", "/auth/login")).rejects.toBeInstanceOf(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(2);
  });

  it("maps network failures and proxy errors to network_error", async () => {
    const down = createApiClient({ fetch: () => Promise.reject(new TypeError("fetch failed")) });
    await expect(down.request("GET", "/partners")).rejects.toMatchObject({
      status: 0,
      code: "network_error",
    });
    const proxy = createApiClient({ fetch: () => reply(502, "Bad Gateway") });
    await expect(proxy.request("GET", "/partners")).rejects.toMatchObject({
      status: 502,
      code: "network_error",
    });
  });
});
