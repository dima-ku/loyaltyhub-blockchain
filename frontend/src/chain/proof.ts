import { Interface, type Log } from "ethers";
import { PROGRAM_ABI } from "./abi.ts";
import { ChainError, chainRead, getProvider, PROGRAM_ADDRESS } from "./provider.ts";

/** A LoyaltyProgram event decoded from a receipt. Partner IDs stay bytes32; amounts are numbers. */
export type ProofEvent =
  | {
      name: "Accrued";
      operationId: string;
      customer: string;
      partnerId: string;
      purchaseRub: number;
      amountLt: number;
    }
  | { name: "Redeemed"; operationId: string; customer: string; partnerId: string; amountLt: number }
  | { name: "AllocationConsumed"; operationId: string; issuerId: string; amountLt: number }
  | {
      name: "DebtIncreased";
      operationId: string;
      debtorId: string;
      creditorId: string;
      amountRub: number;
      resultingDebtRub: number;
    };

export interface Proof {
  txHash: string;
  /** 1 = success; 0 = the transaction reverted and changed nothing. */
  status: number;
  blockNumber: number;
  /** Unix seconds of the block. */
  timestamp: number;
  events: ProofEvent[];
}

const program = new Interface(PROGRAM_ABI);

export function decodeProgramLogs(logs: readonly Pick<Log, "address" | "topics" | "data">[]) {
  const events: ProofEvent[] = [];
  for (const log of logs) {
    if (log.address.toLowerCase() !== PROGRAM_ADDRESS.toLowerCase()) continue;
    const parsed = program.parseLog({ topics: [...log.topics], data: log.data });
    if (!parsed) continue;
    const a = parsed.args;
    switch (parsed.name) {
      case "Accrued":
        events.push({
          name: "Accrued",
          operationId: a.operationId,
          customer: a.customer,
          partnerId: a.issuingPartnerId,
          purchaseRub: Number(a.purchaseAmountKopecks) / 100,
          amountLt: Number(a.amount),
        });
        break;
      case "Redeemed":
        events.push({
          name: "Redeemed",
          operationId: a.operationId,
          customer: a.customer,
          partnerId: a.redeemingPartnerId,
          amountLt: Number(a.amount),
        });
        break;
      case "AllocationConsumed":
        events.push({
          name: "AllocationConsumed",
          operationId: a.operationId,
          issuerId: a.issuerId,
          amountLt: Number(a.amount),
        });
        break;
      case "DebtIncreased":
        events.push({
          name: "DebtIncreased",
          operationId: a.operationId,
          debtorId: a.debtorId,
          creditorId: a.creditorId,
          amountRub: Number(a.amount),
          resultingDebtRub: Number(a.resultingDebt),
        });
        break;
    }
  }
  return events;
}

/** Reads the receipt and block of a transaction and decodes its LoyaltyProgram events. */
export async function loadProof(txHash: string): Promise<Proof> {
  const provider = getProvider();
  const receipt = await chainRead(() => provider.getTransactionReceipt(txHash));
  if (!receipt) {
    throw new ChainError("not_found", "Not found on this chain (was the chain reset?)");
  }
  const block = await chainRead(() => provider.getBlock(receipt.blockNumber));
  return {
    txHash,
    status: receipt.status ?? 0,
    blockNumber: receipt.blockNumber,
    timestamp: block?.timestamp ?? 0,
    events: decodeProgramLogs(receipt.logs),
  };
}
