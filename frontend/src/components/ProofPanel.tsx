import { type CSSProperties, useEffect, useRef, useState } from "react";
import type { Partner } from "../api/types.ts";
import { bytes32ToUuid } from "../chain/ids.ts";
import { loadProof, type Proof, type ProofEvent } from "../chain/proof.ts";
import { CHAIN_ID, ChainError } from "../chain/provider.ts";
import { tokenBalance } from "../chain/reads.ts";
import { CUSTOMER_COLOR, colorOf, INACTIVE_COLOR } from "../domain/colors.ts";
import { formatDateTime, formatLt, formatRub, shortHex } from "../domain/format.ts";
import { useQuery } from "../hooks/useQuery.ts";
import { Loading } from "./States.tsx";
import "./ProofPanel.css";

export interface ProofPanelProps {
  /** The operation's tx_hash from the API (may be the backend's `confirmed:<id>` form). */
  txHash: string;
  /** Active partners, to name partner IDs found in events. */
  partners: readonly Partner[];
  /** Partner colours by partner UUID (src/domain/colors.ts). */
  colors: ReadonlyMap<string, string>;
  /** Customer's panel: the wallet and the API balance to compare with LoyaltyToken.balanceOf. */
  wallet?: { address: string; apiBalance: number };
  /** One line above the events, e.g. "Spend at Larkspur Books, 3 Dec 2026, 21:42". */
  title?: string;
}

const TX_HASH = /^0x[0-9a-fA-F]{64}$/;

/**
 * The on-chain proof of one operation (spec 001, Behavior 22). It renders the content only, with
 * no heading or border: put it in a `.panel` under an h2, or in a Dialog whose title names it.
 */
export function ProofPanel({ txHash, partners, colors, wallet, title }: ProofPanelProps) {
  const isHash = TX_HASH.test(txHash);
  return (
    <div className="pp">
      {title && <p className="pp-title">{title}</p>}
      {isHash ? (
        // A new hash remounts the body, so it never shows the previous transaction's data.
        <ProofBody
          key={txHash}
          txHash={txHash}
          partners={partners}
          colors={colors}
          you={wallet?.address}
        />
      ) : (
        <p className="note">Recorded on chain; transaction hash not kept.</p>
      )}
      {wallet && (
        <TokenCheck
          key={`${wallet.address}:${wallet.apiBalance}`}
          address={wallet.address}
          apiBalance={wallet.apiBalance}
        />
      )}
    </div>
  );
}

function ProofBody({
  txHash,
  partners,
  colors,
  you,
}: {
  txHash: string;
  partners: readonly Partner[];
  colors: ReadonlyMap<string, string>;
  /** The viewer's wallet address: events about it say "you". */
  you?: string;
}) {
  const proof = useQuery<Proof>(`proof:${txHash}`, () => loadProof(txHash));

  if (proof.loading) return <Loading rows={4} label="Reading the chain" />;
  if (proof.error || !proof.data) {
    return (
      <div className="state state-error" role="alert">
        <span>{chainMessage(proof.error)}</span>
        <button type="button" className="btn btn-small" onClick={proof.refetch}>
          Retry
        </button>
      </div>
    );
  }

  const { blockNumber, timestamp, events, status } = proof.data;
  const name = (id: string) => partnerLabel(id, partners, colors);
  const customer = (address: string) =>
    you && address.toLowerCase() === you.toLowerCase() ? "you" : `customer ${shortHex(address)}`;
  return (
    <>
      <p className={status === 1 ? "pp-verdict ok" : "pp-verdict bad"}>
        <span className="pp-mark" aria-hidden="true">
          {status === 1 ? "✓" : "!"}
        </span>
        {status === 1 ? "Verified on chain" : "Reverted"}
      </p>
      {status !== 1 && <p>The transaction reverted: it changed no balances and no debts.</p>}
      <p className="muted">Anyone with access to the chain node can check it with this hash.</p>
      <dl className="pp-facts">
        <div>
          <dt>Transaction</dt>
          <dd>
            <span className="mono" title={txHash}>
              {shortHex(txHash, 6, 4)}
            </span>
            <CopyButton value={txHash} label="Copy the transaction hash" />
          </dd>
        </div>
        <div>
          <dt>Block</dt>
          <dd className="pp-num">{blockNumber}</dd>
        </div>
        <div>
          <dt>Time</dt>
          <dd>
            {timestamp ? formatDateTime(new Date(timestamp * 1000).toISOString()) : "Unknown"}
          </dd>
        </div>
        <div>
          <dt>Network</dt>
          <dd>Local test network (Anvil), chain ID {CHAIN_ID}</dd>
        </div>
      </dl>
      <h3 className="pp-h">Events in this transaction</h3>
      {events.length === 0 ? (
        <p className="muted">No LoyaltyProgram events in this transaction.</p>
      ) : (
        <ol className="pp-events">
          {inRouteOrder(events).map((event, i) => {
            const view = describeEvent(event, name, customer);
            return (
              // biome-ignore lint/suspicious/noArrayIndexKey: the order is fixed for a receipt
              <li key={i} style={{ "--c": view.color } as CSSProperties}>
                <b>{event.name}</b>
                <span>{view.text}</span>
              </li>
            );
          })}
        </ol>
      )}
    </>
  );
}

/** The customer's LoyaltyToken balance next to the API's (spec 001, Behavior 22). */
function TokenCheck({ address, apiBalance }: { address: string; apiBalance: number }) {
  const chain = useQuery<number>(`token:${address}`, () => tokenBalance(address));
  return (
    <div className="pp-token">
      <h3 className="pp-h">Your balance in the token contract</h3>
      {chain.loading ? (
        <Loading rows={1} label="Reading the token balance" />
      ) : chain.error || chain.data === undefined ? (
        <p className="pp-token-error" role="alert">
          {chainMessage(chain.error)}
        </p>
      ) : (
        <p className="pp-token-row">
          <span>
            <span className="muted">LoyaltyToken.balanceOf</span>{" "}
            <strong>{formatLt(chain.data)}</strong>
          </span>
          <span>
            <span className="muted">API balance</span> <strong>{formatLt(apiBalance)}</strong>
          </span>
          <span className={chain.data === apiBalance ? "pp-match ok" : "pp-match bad"}>
            {chain.data === apiBalance ? "matches" : "differs"}
          </span>
        </p>
      )}
    </div>
  );
}

/** A Copy button that says "Copied" for a moment. */
export function CopyButton({ value, label }: { value: string; label: string }) {
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setState("copied");
    } catch {
      setState("failed");
    }
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setState("idle"), 2000);
  };

  return (
    <button type="button" className="btn btn-small" aria-label={label} onClick={copy}>
      <span aria-live="polite">
        {state === "copied" ? "Copied" : state === "failed" ? "Copy failed" : "Copy"}
      </span>
    </button>
  );
}

const ROUTE_ORDER: Record<ProofEvent["name"], number> = {
  Accrued: 0,
  Redeemed: 0,
  AllocationConsumed: 1,
  DebtIncreased: 2,
};

/** The customer's step first, then the issuers whose LT were used, then the debts they leave. */
function inRouteOrder(events: readonly ProofEvent[]): ProofEvent[] {
  return [...events].sort((a, b) => ROUTE_ORDER[a.name] - ROUTE_ORDER[b.name]);
}

function chainMessage(error: unknown): string {
  if (error instanceof ChainError) {
    if (error.kind === "not_found") return "Not found on this chain (was the chain reset?)";
    if (error.kind === "no_contract") return "No LoyaltyProgram at the configured address";
  }
  return "Can't reach the local chain";
}

type Named = { name: string; color: string };

function partnerLabel(
  id: string,
  partners: readonly Partner[],
  colors: ReadonlyMap<string, string>,
): Named {
  const uuid = bytes32ToUuid(id);
  const partner = uuid ? partners.find((p) => p.id.toLowerCase() === uuid) : undefined;
  if (partner) return { name: partner.company_name, color: colorOf(colors, partner.id) };
  return { name: `Partner ${id.slice(0, 6)}…`, color: INACTIVE_COLOR };
}

function describeEvent(
  event: ProofEvent,
  name: (id: string) => Named,
  customer: (address: string) => string,
): { color: string; text: string } {
  switch (event.name) {
    case "Accrued": {
      const issuer = name(event.partnerId);
      return {
        color: issuer.color,
        text: `${formatLt(event.amountLt)} to ${customer(event.customer)} for a ${formatRub(event.purchaseRub)} purchase at ${issuer.name}`,
      };
    }
    case "Redeemed":
      return {
        color: CUSTOMER_COLOR,
        text: `${formatLt(event.amountLt)} from ${customer(event.customer)} at ${name(event.partnerId).name}`,
      };
    case "AllocationConsumed": {
      const issuer = name(event.issuerId);
      return { color: issuer.color, text: `${formatLt(event.amountLt)} issued by ${issuer.name}` };
    }
    case "DebtIncreased": {
      const debtor = name(event.debtorId);
      return {
        color: debtor.color,
        text: `${debtor.name} owes ${name(event.creditorId).name} ${formatRub(event.amountRub)} more, ${formatRub(event.resultingDebtRub)} in total`,
      };
    }
  }
}
