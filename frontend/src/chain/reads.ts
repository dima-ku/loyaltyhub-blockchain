import { uuidToBytes32 } from "./ids.ts";
import { chainRead, programContract, tokenContract } from "./provider.ts";

/** LoyaltyToken.balanceOf: the customer's LT according to the contract. */
export async function tokenBalance(address: string): Promise<number> {
  return chainRead(async () => {
    const token = await tokenContract();
    return Number(await token.getFunction("balanceOf")(address));
  });
}

/** LoyaltyProgram.balanceByIssuer for each partner UUID: how much of the customer's LT each issued. */
export async function balancesByIssuer(
  address: string,
  partnerIds: readonly string[],
): Promise<Map<string, number>> {
  return chainRead(async () => {
    const program = programContract();
    const read = program.getFunction("balanceByIssuer");
    const values = await Promise.all(partnerIds.map((id) => read(address, uuidToBytes32(id))));
    return new Map(partnerIds.map((id, i) => [id, Number(values[i] ?? 0n)]));
  });
}

export interface PairDebt {
  partnerId: string;
  /** RUB this partner owes the other: debt(self, other). */
  payable: number;
  /** RUB the other owes this partner: debt(other, self). */
  receivable: number;
}

/** LoyaltyProgram.debt in both directions between one partner and each of the others. */
export async function pairwiseDebts(
  selfId: string,
  otherIds: readonly string[],
): Promise<PairDebt[]> {
  return chainRead(async () => {
    const debt = programContract().getFunction("debt");
    const self = uuidToBytes32(selfId);
    const others = otherIds.filter((id) => id !== selfId);
    const rows = await Promise.all(
      others.map(async (id) => {
        const other = uuidToBytes32(id);
        const [payable, receivable] = await Promise.all([debt(self, other), debt(other, self)]);
        return { partnerId: id, payable: Number(payable), receivable: Number(receivable) };
      }),
    );
    return rows;
  });
}
