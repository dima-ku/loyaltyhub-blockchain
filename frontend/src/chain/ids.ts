// The backend turns a partner's UUID into the contracts' bytes32 ID by copying the UUID's 16 bytes
// into the first half and leaving the rest zero (internal/blockchain/ethereum.go, bytes32FromUUID).

const UUID = /^[0-9a-f]{8}-?[0-9a-f]{4}-?[0-9a-f]{4}-?[0-9a-f]{4}-?[0-9a-f]{12}$/i;
const ZERO_HALF = "0".repeat(32);

export function uuidToBytes32(uuid: string): string {
  if (!UUID.test(uuid)) throw new Error(`Not a UUID: ${uuid}`);
  return `0x${uuid.replace(/-/g, "").toLowerCase()}${ZERO_HALF}`;
}

/** The UUID behind a partner's bytes32 ID, or null if the ID was not made from a UUID. */
export function bytes32ToUuid(id: string): string | null {
  const hex = id.toLowerCase().replace(/^0x/, "");
  if (!/^[0-9a-f]{64}$/.test(hex) || !hex.endsWith(ZERO_HALF)) return null;
  const h = hex.slice(0, 32);
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}
