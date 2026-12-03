import assert from 'node:assert/strict';
import { id } from 'ethers';
import { startTemporaryChain, stopAnvil } from './local.mjs';
import { deployLoyalty, partnerA, partnerB, partnerC, signRedemption } from './loyalty.mjs';

const { child, provider } = await startTemporaryChain();
try {
  const { registry, program, token } = await deployLoyalty(provider);
  const [a, b, c, customer] = await Promise.all([1, 2, 3, 4].map((index) => provider.getSigner(index)));
  for (const [partnerId, signer] of [[partnerA, a], [partnerB, b], [partnerC, c]]) {
    await (await registry.addPartner(partnerId, signer.address)).wait();
  }

  await (await program.connect(a).accrue(id('demo-purchase-a'), customer.address, 80_000n, 80n)).wait();
  await (await program.connect(b).accrue(id('demo-purchase-b'), customer.address, 40_000n, 40n)).wait();
  await (await program.connect(c).accrue(id('demo-purchase-c'), customer.address, 20_000n, 20n)).wait();
  const before = await token.balanceOf(customer.address);
  console.log(`Customer balance before redemption: ${before} LT`);

  const block = await provider.getBlock('latest');
  const redemption = {
    operationId: id('demo-redemption'),
    customer: customer.address,
    redeemingPartnerId: partnerB,
    amount: 100n,
    deadline: BigInt(block.timestamp) + 600n,
    allocations: [
      { issuerId: partnerA, amount: 70n },
      { issuerId: partnerB, amount: 15n },
      { issuerId: partnerC, amount: 15n },
    ].sort((first, second) => first.issuerId.localeCompare(second.issuerId)),
  };
  const customerSignature = await signRedemption(customer, program, redemption);
  const receipt = await (await program.connect(b).redeem(redemption, customerSignature)).wait();
  console.log(`Confirmed ${redemption.amount} LT redemption at partner B in block ${receipt.blockNumber}`);

  const after = await token.balanceOf(customer.address);
  const debtAB = await program.debt(partnerA, partnerB);
  const debtCB = await program.debt(partnerC, partnerB);
  const debtBB = await program.debt(partnerB, partnerB);
  assert.deepEqual([before, after, debtAB, debtCB, debtBB], [140n, 40n, 70n, 15n, 0n]);
  console.log(`Customer balance after redemption: ${after} LT`);
  console.log(`Gross debt A → B: ${debtAB} RUB; C → B: ${debtCB} RUB; B → B: ${debtBB} RUB`);
} finally {
  provider.destroy();
  await stopAnvil(child);
}
