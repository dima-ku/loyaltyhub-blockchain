import { Contract, FetchRequest, JsonRpcProvider } from "ethers";
import { PROGRAM_ABI, TOKEN_ABI } from "./abi.ts";

/** Local Anvil only (AGENTS.md). Reached through this origin's /rpc proxy. */
export const CHAIN_ID = 31337;

/** The LoyaltyProgram address of a fresh deploy; confirmed in the compose manifest, 2026-12-04. */
export const PROGRAM_ADDRESS: string =
  import.meta.env.VITE_LOYALTY_PROGRAM_ADDRESS || "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512";

export type ChainErrorKind = "unreachable" | "no_contract" | "not_found";

export class ChainError extends Error {
  readonly kind: ChainErrorKind;

  constructor(kind: ChainErrorKind, message: string) {
    super(message);
    this.name = "ChainError";
    this.kind = kind;
  }
}

let provider: JsonRpcProvider | null = null;

export function getProvider(): JsonRpcProvider {
  if (!provider) {
    const request = new FetchRequest(new URL("/rpc", window.location.origin).href);
    request.timeout = 8000;
    provider = new JsonRpcProvider(request, CHAIN_ID, { staticNetwork: true, batchMaxCount: 20 });
  }
  return provider;
}

export function programContract(): Contract {
  return new Contract(PROGRAM_ADDRESS, PROGRAM_ABI, getProvider());
}

let tokenAddress: Promise<string> | null = null;

export async function tokenContract(): Promise<Contract> {
  tokenAddress ??= (programContract().getFunction("token")() as Promise<string>).catch(
    (error: unknown) => {
      tokenAddress = null;
      throw error;
    },
  );
  return new Contract(await tokenAddress, TOKEN_ABI, getProvider());
}

let programChecked: Promise<void> | null = null;

/** Throws a ChainError when the chain is down or no LoyaltyProgram is deployed at the address. */
export function ensureProgram(): Promise<void> {
  programChecked ??= getProvider()
    .getCode(PROGRAM_ADDRESS)
    .then(
      (code) => {
        if (code === "0x") {
          throw new ChainError("no_contract", "No LoyaltyProgram at the configured address");
        }
      },
      () => {
        throw new ChainError("unreachable", "Can't reach the local chain");
      },
    )
    .catch((error: unknown) => {
      programChecked = null;
      throw error;
    });
  return programChecked;
}

/** Runs a chain read and turns transport failures into ChainError("unreachable"). */
export async function chainRead<T>(read: () => Promise<T>): Promise<T> {
  await ensureProgram();
  try {
    return await read();
  } catch (error) {
    if (error instanceof ChainError) throw error;
    throw new ChainError("unreachable", "Can't reach the local chain");
  }
}
