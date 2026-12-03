import { readFileSync } from 'node:fs';
import { Contract, ContractFactory, id } from 'ethers';
import { chainId } from './local.mjs';

export const partnerA = id('partner-a');
export const partnerB = id('partner-b');
export const partnerC = id('partner-c');

export const redemptionTypes = {
  Redemption: [
    { name: 'operationId', type: 'bytes32' },
    { name: 'customer', type: 'address' },
    { name: 'redeemingPartnerId', type: 'bytes32' },
    { name: 'amount', type: 'uint256' },
    { name: 'deadline', type: 'uint256' },
    { name: 'allocations', type: 'Allocation[]' },
  ],
  Allocation: [
    { name: 'issuerId', type: 'bytes32' },
    { name: 'amount', type: 'uint256' },
  ],
};

export function redemptionDomain(programAddress) {
  return { name: 'LoyaltyHub', version: '1', chainId, verifyingContract: programAddress };
}

export function loadAbi(name) {
  return JSON.parse(readFileSync(new URL(`../abi/${name}.json`, import.meta.url)));
}

async function deployContract(name, admin, ...args) {
  const artifact = JSON.parse(readFileSync(new URL(`../artifacts/${name}.json`, import.meta.url)));
  return new ContractFactory(artifact.abi, artifact.bytecode, admin).deploy(...args);
}

export async function deployLoyalty(provider) {
  const admin = await provider.getSigner(0);
  const registry = await deployContract('PartnerRegistry', admin, admin.address);
  await registry.waitForDeployment();
  const program = await deployContract('LoyaltyProgram', admin, await registry.getAddress());
  await program.waitForDeployment();
  const token = new Contract(await program.token(), loadAbi('LoyaltyToken'), provider);
  return { admin, registry, program, token };
}

export async function signRedemption(customer, program, redemption) {
  return customer.signTypedData(redemptionDomain(await program.getAddress()), redemptionTypes, redemption);
}
