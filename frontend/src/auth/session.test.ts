import { describe, expect, it } from "vitest";
import { afterLogin, homeFor, parseSession } from "./session.ts";

const user = { id: "u1", email: "mira@demo.loyaltyhub.test", name: "Mira", role: "client" };

describe("session", () => {
  it("accepts a valid, unexpired session", () => {
    const raw = JSON.stringify({ token: "t", user, expiresAt: 2_000 });
    expect(parseSession(raw, 1_000)?.user.email).toBe("mira@demo.loyaltyhub.test");
  });

  it("rejects expired, broken or incomplete entries", () => {
    expect(parseSession(JSON.stringify({ token: "t", user, expiresAt: 1_000 }), 1_000)).toBeNull();
    expect(parseSession("{not json", 0)).toBeNull();
    expect(parseSession(null, 0)).toBeNull();
    expect(parseSession(JSON.stringify({ token: "", user, expiresAt: 5 }), 0)).toBeNull();
    const badRole = { ...user, role: "root" };
    expect(parseSession(JSON.stringify({ token: "t", user: badRole, expiresAt: 5 }), 0)).toBeNull();
  });

  it("routes each role home and keeps a safe next path", () => {
    expect(homeFor("client")).toBe("/dashboard");
    expect(homeFor("partner")).toBe("/business");
    expect(homeFor("admin")).toBeNull();
    expect(afterLogin("client", "/dashboard")).toBe("/dashboard");
    expect(afterLogin("client", "/business")).toBe("/dashboard");
    expect(afterLogin("partner", "//evil.example")).toBe("/business");
    expect(afterLogin("admin", "/dashboard")).toBeNull();
  });
});
