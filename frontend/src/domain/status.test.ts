import { describe, expect, it } from "vitest";
import { isPending, statusInfo } from "./status.ts";

describe("status", () => {
  it("maps every API status to the spec's label", () => {
    expect(statusInfo("pending")).toEqual({ label: "Writing to chain", tone: "progress" });
    expect(statusInfo("pending_blockchain").label).toBe("Writing to chain");
    expect(statusInfo("pending_partner")).toEqual({ label: "Awaiting partner", tone: "waiting" });
    expect(statusInfo("confirmed").label).toBe("Confirmed");
    expect(statusInfo("rejected").label).toBe("Rejected");
    expect(statusInfo("failed")).toEqual({ label: "Failed", tone: "error" });
  });

  it("shows an unknown status as it is", () => {
    expect(statusInfo("queued")).toEqual({ label: "queued", tone: "neutral" });
  });

  it("knows which statuses are still moving", () => {
    expect(["pending", "pending_partner", "pending_blockchain"].every(isPending)).toBe(true);
    expect(["confirmed", "rejected", "failed"].some(isPending)).toBe(false);
  });
});
