import { describe, expect, it } from "vitest";
import { bytes32ToUuid, uuidToBytes32 } from "./ids.ts";

// A partner ID from the API and the bytes32 the backend registered for it on 2026-12-03.
const PARTNER = "b78a12f0-aee4-431d-a9c7-7e84eead3c45";
const ON_CHAIN = "0xb78a12f0aee4431da9c77e84eead3c4500000000000000000000000000000000";

describe("partner IDs", () => {
  it("matches the backend's bytes32FromUUID", () => {
    expect(uuidToBytes32(PARTNER)).toBe(ON_CHAIN);
    expect(uuidToBytes32(PARTNER.toUpperCase())).toBe(ON_CHAIN);
  });

  it("round-trips and rejects other IDs", () => {
    expect(bytes32ToUuid(ON_CHAIN)).toBe(PARTNER);
    expect(bytes32ToUuid(`0x${"ab".repeat(32)}`)).toBeNull();
    expect(() => uuidToBytes32("partner-a")).toThrow();
  });
});
