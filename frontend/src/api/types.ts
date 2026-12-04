// Shapes of the team's Go API (../internal/httpapi/api.go and
// internal/store/store.go). Numbers are whole LT or whole RUB.

export type Role = "client" | "partner" | "admin";

export interface User {
  id: string;
  email: string;
  name: string;
  role: Role;
  ethereum_address?: string;
  partner_id?: string;
}

export type PartnerStatus = "pending" | "active" | "inactive";

export interface Partner {
  id: string;
  company_name: string;
  status: PartnerStatus;
  bonus_percent?: number;
  created_at: string;
}

export interface Wallet {
  balance: number;
  reserved: number;
  available: number;
  total_supply: number;
}

/** purchase: pending → confirmed | failed */
export interface Purchase {
  id: string;
  external_id: string;
  client_id: string;
  client_email?: string;
  partner_id: string;
  amount_rub: number;
  bonus_lt: number;
  status: string;
  tx_hash?: string;
  error?: string;
  created_at: string;
}

/** redemption: pending_partner → pending_blockchain → confirmed, or rejected | failed */
export interface Redemption {
  id: string;
  client_id: string;
  client_email?: string;
  partner_id: string;
  partner_name?: string;
  amount_lt: number;
  status: string;
  tx_hash?: string;
  error?: string;
  created_at: string;
}

/** One row of GET /client/operations; amount_lt is negative for redemptions. */
export interface HistoryItem {
  kind: "accrual" | "redemption";
  id: string;
  partner_id: string;
  partner_name: string;
  amount_lt: number;
  status: string;
  tx_hash: string;
  error: string;
  created_at: string;
}

/** On-chain totals of debts between this partner and all others, in RUB. */
export interface Settlement {
  payable_to_platform: number;
  receivable_from_platform: number;
  net: number;
}

export interface Page<T> {
  items: T[];
  limit: number;
  offset: number;
}

export interface LoginResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: User;
}

export interface PartnerRegistration {
  user: User;
  partner: Partner;
}
