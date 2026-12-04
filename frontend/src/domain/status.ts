// One mapping of API statuses to labels (spec 001, Behavior 4).

export type Tone = "progress" | "waiting" | "success" | "neutral" | "error";

export interface StatusInfo {
  label: string;
  tone: Tone;
}

const STATUSES: Record<string, StatusInfo> = {
  pending: { label: "Writing to chain", tone: "progress" },
  pending_blockchain: { label: "Writing to chain", tone: "progress" },
  pending_partner: { label: "Awaiting partner", tone: "waiting" },
  confirmed: { label: "Confirmed", tone: "success" },
  rejected: { label: "Rejected", tone: "neutral" },
  failed: { label: "Failed", tone: "error" },
};

export function statusInfo(status: string): StatusInfo {
  return STATUSES[status] ?? { label: status, tone: "neutral" };
}

/** Not final yet: the list holding it keeps polling. */
export function isPending(status: string): boolean {
  return status === "pending" || status === "pending_partner" || status === "pending_blockchain";
}
