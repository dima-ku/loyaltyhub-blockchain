import { describe, expect, it } from "vitest";
import { bonusFor, minBillFor, receiptNumber } from "./bonus.ts";

describe("bonus", () => {
  it("floors like the backend", () => {
    expect(bonusFor(1000, 10)).toBe(100);
    expect(bonusFor(999, 10)).toBe(99);
    expect(bonusFor(9, 10)).toBe(0);
    expect(bonusFor(1_000_000_000, 100)).toBe(1_000_000_000);
  });

  it("returns 0 for invalid input", () => {
    expect(bonusFor(0, 10)).toBe(0);
    expect(bonusFor(10.5, 10)).toBe(0);
    expect(bonusFor(100, 0)).toBe(0);
  });

  it("knows the smallest bill that earns 1 LT", () => {
    expect(minBillFor(10)).toBe(10);
    expect(minBillFor(8)).toBe(13);
    expect(bonusFor(minBillFor(8), 8)).toBe(1);
  });

  it("makes receipt numbers in the agreed shape", () => {
    expect(receiptNumber(new Date(2026, 11, 4), () => 0)).toBe("R-261204-0000");
    expect(receiptNumber(new Date(2026, 0, 9), () => 0.5)).toMatch(/^R-260109-[0-9A-Z]{4}$/);
  });
});
