import { statusInfo } from "../domain/status.ts";

export function StatusBadge({ status }: { status: string }) {
  const info = statusInfo(status);
  return <span className={`badge tone-${info.tone}`}>{info.label}</span>;
}
