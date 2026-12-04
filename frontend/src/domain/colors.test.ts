import { describe, expect, it } from "vitest";
import type { Partner } from "../api/types.ts";
import { colorOf, initial, PARTNER_COLORS, partnerColors } from "./colors.ts";

const partner = (id: string, created_at: string): Partner => ({
  id,
  company_name: id,
  status: "active",
  bonus_percent: 10,
  created_at,
});

describe("partner colours", () => {
  it("assigns colours oldest first, whatever order the API returns", () => {
    const map = partnerColors([
      partner("c", "2026-12-03T10:00:03Z"),
      partner("a", "2026-12-03T10:00:01Z"),
      partner("b", "2026-12-03T10:00:02Z"),
    ]);
    expect([map.get("a"), map.get("b"), map.get("c")]).toEqual(PARTNER_COLORS.slice(0, 3));
  });

  it("cycles after six and greys out unknown partners", () => {
    const many = Array.from({ length: 7 }, (_, i) => partner(`p${i}`, `2026-12-03T10:00:0${i}Z`));
    const map = partnerColors(many);
    expect(map.get("p6")).toBe(PARTNER_COLORS[0]);
    expect(colorOf(map, "missing")).toBe("#454545");
    expect(initial(" larkspur")).toBe("L");
  });
});
