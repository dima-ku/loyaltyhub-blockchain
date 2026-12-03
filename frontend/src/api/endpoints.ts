import { clearSession, loadSession } from "../auth/session.ts";
import { createApiClient } from "./client.ts";
import type {
  HistoryItem,
  LoginResponse,
  Page,
  Partner,
  PartnerRegistration,
  Purchase,
  Redemption,
  Settlement,
  User,
  Wallet,
} from "./types.ts";

type Listener = () => void;
const unauthorizedListeners = new Set<Listener>();

/** Subscribes to "the token was rejected"; the session layer logs out and redirects. */
export function onUnauthorized(listener: Listener): () => void {
  unauthorizedListeners.add(listener);
  return () => unauthorizedListeners.delete(listener);
}

const client = createApiClient({
  getToken: () => loadSession()?.token ?? null,
  onUnauthorized: () => {
    clearSession();
    for (const listener of unauthorizedListeners) listener();
  },
});

export const api = {
  registerClient: (body: { name: string; email: string; password: string }) =>
    client.request<User>("POST", "/auth/register/client", body),
  registerPartner: (body: {
    representative_name: string;
    company_name: string;
    email: string;
    password: string;
  }) => client.request<PartnerRegistration>("POST", "/auth/register/partner", body),
  login: (body: { email: string; password: string }) =>
    client.request<LoginResponse>("POST", "/auth/login", body),
  partners: (signal?: AbortSignal) =>
    client.request<Page<Partner>>("GET", "/partners?limit=100", undefined, signal),
  me: (signal?: AbortSignal) => client.request<User>("GET", "/me", undefined, signal),

  wallet: (signal?: AbortSignal) =>
    client.request<Wallet>("GET", "/client/wallet", undefined, signal),
  history: (signal?: AbortSignal) =>
    client.request<Page<HistoryItem>>("GET", "/client/operations", undefined, signal),
  myRedemptions: (signal?: AbortSignal) =>
    client.request<Page<Redemption>>("GET", "/client/redemptions", undefined, signal),
  requestRedemption: (body: { partner_id: string; amount_lt: number }) =>
    client.request<Redemption>("POST", "/client/redemptions", body),

  partnerProfile: (signal?: AbortSignal) =>
    client.request<Partner>("GET", "/partner/profile", undefined, signal),
  purchases: (signal?: AbortSignal) =>
    client.request<Page<Purchase>>("GET", "/partner/purchases", undefined, signal),
  createPurchase: (body: { external_id: string; client_email: string; amount_rub: number }) =>
    client.request<Purchase>("POST", "/partner/purchases", body),
  incomingRedemptions: (signal?: AbortSignal) =>
    client.request<Page<Redemption>>("GET", "/partner/redemptions", undefined, signal),
  confirmRedemption: (id: string) =>
    client.request<Redemption>("POST", `/partner/redemptions/${encodeURIComponent(id)}/confirm`),
  rejectRedemption: (id: string) =>
    client.request<Redemption>("POST", `/partner/redemptions/${encodeURIComponent(id)}/reject`),
  settlements: (signal?: AbortSignal) =>
    client.request<Settlement>("GET", "/partner/settlements", undefined, signal),
};
