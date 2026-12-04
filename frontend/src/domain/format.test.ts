import { describe, expect, it } from "vitest";
import { formatLt, formatLtDelta, formatRub, shortHex } from "./format.ts";

describe("format", () => {
  it("shortens hashes and leaves short values alone", () => {
    expect(shortHex("0x66c5e88098c3f2330f9a6c6c0e493e73c3dc3581cd5a889e5428118539609d0b")).toBe(
      "0x66c5…9d0b",
    );
    expect(shortHex("0x1234")).toBe("0x1234");
    expect(shortHex("abc")).toBe("abc");
  });

  it("formats LT and RUB with grouping", () => {
    expect(formatLt(40)).toBe("40 LT");
    expect(formatLt(1250)).toBe("1 250 LT");
    expect(formatRub(100)).toBe("100 RUB");
  });

  it("signs history deltas with a real minus", () => {
    expect(formatLtDelta(80)).toBe("+80 LT");
    expect(formatLtDelta(-100)).toBe("−100 LT");
    expect(formatLtDelta(0)).toBe("0 LT");
  });
});
