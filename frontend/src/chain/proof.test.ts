import { describe, expect, it } from "vitest";
import receipt from "./fixtures/redemption-receipt.json" with { type: "json" };
import { bytes32ToUuid } from "./ids.ts";
import { decodeProgramLogs } from "./proof.ts";

// The fixture is a real receipt from the local chain: the customer redeemed 40 LT at partner B,
// all of it issued by partner A, so A owes B 40 RUB.
const A = "b78a12f0-aee4-431d-a9c7-7e84eead3c45";
const B = "303f15dd-67f0-4807-98a8-355fa877cc78";

describe("decodeProgramLogs", () => {
  const events = decodeProgramLogs(receipt.logs);

  it("decodes only LoyaltyProgram logs (the token's Transfer is skipped)", () => {
    expect(receipt.logs).toHaveLength(4);
    expect(events.map((e) => e.name).sort()).toEqual([
      "AllocationConsumed",
      "DebtIncreased",
      "Redeemed",
    ]);
  });

  it("reads amounts and partner IDs", () => {
    const redeemed = events.find((e) => e.name === "Redeemed");
    expect(redeemed?.name === "Redeemed" && redeemed.amountLt).toBe(40);
    expect(redeemed?.name === "Redeemed" && bytes32ToUuid(redeemed.partnerId)).toBe(B);

    const allocation = events.find((e) => e.name === "AllocationConsumed");
    expect(allocation?.name === "AllocationConsumed" && bytes32ToUuid(allocation.issuerId)).toBe(A);

    const debt = events.find((e) => e.name === "DebtIncreased");
    expect(debt).toMatchObject({ amountRub: 40, resultingDebtRub: 40 });
    expect(debt?.name === "DebtIncreased" && bytes32ToUuid(debt.debtorId)).toBe(A);
    expect(debt?.name === "DebtIncreased" && bytes32ToUuid(debt.creditorId)).toBe(B);
  });
});
