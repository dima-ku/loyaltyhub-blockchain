import assert from 'node:assert/strict';
import { after, before, beforeEach, test } from 'node:test';
import { id, ZeroAddress, ZeroHash } from 'ethers';
import { startTemporaryChain, stopAnvil } from '../scripts/local.mjs';
import {
  deployLoyalty, partnerA, partnerB, partnerC, redemptionDomain, redemptionTypes, signRedemption,
} from '../scripts/loyalty.mjs';

let chain, snapshot, registry, program, token, admin, a, b, c, customer, outsider;

before(async () => {
  chain = await startTemporaryChain();
  ({ admin, registry, program, token } = await deployLoyalty(chain.provider));
  [a, b, c, customer, outsider] = await Promise.all(
    [1, 2, 3, 4, 5].map((index) => chain.provider.getSigner(index)),
  );
  for (const [partnerId, signer] of [[partnerA, a], [partnerB, b], [partnerC, c]]) {
    await (await registry.addPartner(partnerId, signer.address)).wait();
  }
  snapshot = await chain.provider.send('evm_snapshot', []);
});

beforeEach(async () => {
  assert.equal(await chain.provider.send('evm_revert', [snapshot]), true);
  snapshot = await chain.provider.send('evm_snapshot', []);
});

after(async () => {
  if (chain) {
    chain.provider.destroy();
    await stopAnvil(chain.child);
  }
});

async function expectRevert(call, name, contract) {
  const selector = contract.interface.getError(name).selector;
  await assert.rejects(call, (error) => {
    assert.equal(error.code, 'CALL_EXCEPTION');
    assert.equal(error.data?.slice(0, 10), selector, `Expected Solidity error ${name}`);
    return true;
  });
}

async function accrue(signer, operation, amount, purchase = 50_500n) {
  return (await program.connect(signer).accrue(id(operation), customer.address, purchase, amount)).wait();
}

async function makeRedemption(operation, redeemer, allocations) {
  const block = await chain.provider.getBlock('latest');
  return {
    operationId: id(operation),
    customer: customer.address,
    redeemingPartnerId: redeemer,
    amount: allocations.reduce((sum, { amount }) => sum + amount, 0n),
    deadline: BigInt(block.timestamp) + 600n,
    allocations: allocations.toSorted((first, second) => first.issuerId.localeCompare(second.issuerId)),
  };
}

function programEvents(receipt) {
  return receipt.logs.flatMap((log) => (
    log.address === program.target ? [program.interface.parseLog(log)] : []
  ));
}

test('partner registry restricts administration and enforces unique partner IDs and signers', async () => {
  await expectRevert(
    registry.connect(outsider).addPartner.staticCall(id('unauthorized'), outsider.address),
    'OwnableUnauthorizedAccount',
    registry,
  );
  await expectRevert(
    registry.connect(a).setPartnerActive.staticCall(partnerB, false),
    'OwnableUnauthorizedAccount',
    registry,
  );
  await expectRevert(
    registry.connect(a).setPartnerSigner.staticCall(partnerA, outsider.address),
    'OwnableUnauthorizedAccount',
    registry,
  );
  await expectRevert(registry.addPartner.staticCall(partnerA, outsider.address), 'PartnerAlreadyExists', registry);
  await expectRevert(registry.addPartner.staticCall(id('new'), a.address), 'SignerAlreadyRegistered', registry);
  await expectRevert(registry.addPartner.staticCall(ZeroHash, outsider.address), 'InvalidPartnerId', registry);
  await expectRevert(registry.addPartner.staticCall(id('new'), ZeroAddress), 'InvalidSigner', registry);
  await expectRevert(registry.setPartnerActive.staticCall(id('missing'), true), 'UnknownPartner', registry);
  assert.deepEqual([...(await registry.partners(partnerA))], [a.address, true]);
  assert.equal(await registry.owner(), admin.address);
});

test('accrual records purchase data, increases integer LT supply and prevents direct movement', async () => {
  const receipt = await accrue(a, 'purchase', 51n);
  assert.equal(await token.decimals(), 0n);
  assert.equal(await token.symbol(), 'LT');
  assert.equal(await token.name(), 'Loyalty Token');
  assert.equal(await token.program(), await program.getAddress());
  assert.equal(await token.balanceOf(customer.address), 51n);
  assert.equal(await token.totalSupply(), 51n);
  assert.equal(await program.balanceByIssuer(customer.address, partnerA), 51n);
  assert.deepEqual([...(await program.operations(id('purchase')))], [1n, customer.address, partnerA, 51n, 50_500n]);
  const [event] = programEvents(receipt);
  assert.equal(event.name, 'Accrued');
  assert.deepEqual([...event.args], [id('purchase'), customer.address, partnerA, 50_500n, 51n]);
  const accountToken = token.connect(customer);
  await expectRevert(accountToken.transfer.staticCall(outsider.address, 1n), 'NonTransferable', token);
  await expectRevert(accountToken.transferFrom.staticCall(customer.address, outsider.address, 1n), 'NonTransferable', token);
  await expectRevert(accountToken.approve.staticCall(outsider.address, 1n), 'NonTransferable', token);
  await expectRevert(token.connect(a).mint.staticCall(customer.address, 1n), 'OnlyProgram', token);
  await expectRevert(token.connect(admin).burn.staticCall(customer.address, 1n), 'OnlyProgram', token);
});

test('only active partners can accrue valid purchases', async () => {
  const args = [id('purchase'), customer.address, 1_000n, 10n];
  await expectRevert(program.connect(outsider).accrue.staticCall(...args), 'InactivePartnerSigner', registry);
  await (await registry.setPartnerActive(partnerA, false)).wait();
  await expectRevert(program.connect(a).accrue.staticCall(...args), 'InactivePartnerSigner', registry);
  await (await registry.setPartnerActive(partnerA, true)).wait();
  await expectRevert(program.connect(a).accrue.staticCall(ZeroHash, ...args.slice(1)), 'InvalidOperationId', program);
  await expectRevert(program.connect(a).accrue.staticCall(args[0], ZeroAddress, 1n, 1n), 'InvalidCustomer', program);
  await expectRevert(program.connect(a).accrue.staticCall(...args.slice(0, 3), 0n), 'InvalidAmount', program);
  await expectRevert(program.connect(a).accrue.staticCall(...args.slice(0, 2), 0n, 1n), 'InvalidPurchaseAmount', program);
  assert.equal(await token.totalSupply(), 0n);
  await accrue(a, 'purchase', 10n);
  assert.equal(await token.totalSupply(), 10n);
});

test('one operation ID is shared by all partners and both operation kinds', async () => {
  await accrue(a, 'purchase', 10n);
  await expectRevert(
    program.connect(b).accrue.staticCall(id('purchase'), customer.address, 1_000n, 10n),
    'DuplicateOperation',
    program,
  );
  const reused = await makeRedemption('purchase', partnerB, [{ issuerId: partnerA, amount: 3n }]);
  await expectRevert(program.connect(b).redeem.staticCall(reused, '0x'), 'DuplicateOperation', program);

  const redemption = { ...reused, operationId: id('redemption') };
  const signature = await signRedemption(customer, program, redemption);
  await (await program.connect(b).redeem(redemption, signature)).wait();
  await expectRevert(program.connect(b).redeem.staticCall(redemption, signature), 'DuplicateOperation', program);
  await expectRevert(
    program.connect(a).accrue.staticCall(id('redemption'), customer.address, 1_000n, 10n),
    'DuplicateOperation',
    program,
  );
  assert.equal(await token.totalSupply(), 7n);
  assert.equal(await program.debt(partnerA, partnerB), 3n);
});

test('redemption binds the active partner, customer, operation, amount, allocations, deadline and EIP-712 domain', async () => {
  await accrue(a, 'purchase-a', 20n);
  await accrue(c, 'purchase-c', 20n);
  const redemption = await makeRedemption('redemption', partnerB, [{ issuerId: partnerA, amount: 10n }]);
  const signature = await signRedemption(customer, program, redemption);
  await expectRevert(program.connect(outsider).redeem.staticCall(redemption, signature), 'InactivePartnerSigner', registry);
  await expectRevert(program.connect(c).redeem.staticCall(redemption, signature), 'WrongRedeemingPartner', program);
  await (await registry.setPartnerActive(partnerB, false)).wait();
  await expectRevert(program.connect(b).redeem.staticCall(redemption, signature), 'InactivePartnerSigner', registry);
  await (await registry.setPartnerActive(partnerB, true)).wait();
  const redeem = program.connect(b).redeem;
  await expectRevert(redeem.staticCall(redemption, '0x'), 'InvalidCustomerSignature', program);
  const wrongSigner = await signRedemption(outsider, program, redemption);
  await expectRevert(redeem.staticCall(redemption, wrongSigner), 'InvalidCustomerSignature', program);

  const changed = [
    { operationId: id('other-redemption') },
    { deadline: redemption.deadline + 1n },
    { allocations: [{ issuerId: partnerC, amount: 10n }] },
    { amount: 11n, allocations: [{ issuerId: partnerA, amount: 11n }] },
  ];
  for (const change of changed) {
    await expectRevert(redeem.staticCall({ ...redemption, ...change }, signature), 'InvalidCustomerSignature', program);
  }
  const customerChange = { ...redemption, customer: outsider.address };
  await (await program.connect(a).accrue(id('outsider-purchase'), outsider.address, 1_000n, 10n)).wait();
  await expectRevert(redeem.staticCall(customerChange, signature), 'InvalidCustomerSignature', program);
  await expectRevert(
    program.connect(c).redeem.staticCall({ ...redemption, redeemingPartnerId: partnerC }, signature),
    'InvalidCustomerSignature',
    program,
  );

  const domain = redemptionDomain(await program.getAddress());
  for (const change of [{ chainId: 1 }, { verifyingContract: await registry.getAddress() }]) {
    const wrongDomain = await customer.signTypedData({ ...domain, ...change }, redemptionTypes, redemption);
    await expectRevert(redeem.staticCall(redemption, wrongDomain), 'InvalidCustomerSignature', program);
  }

  await chain.provider.send('evm_setNextBlockTimestamp', [Number(redemption.deadline) + 1]);
  await chain.provider.send('evm_mine', []);
  await expectRevert(redeem.staticCall(redemption, signature), 'AuthorizationExpired', program);
  assert.equal(await token.balanceOf(customer.address), 40n);
  assert.equal((await program.operations(redemption.operationId)).kind, 0n);
});

test('insufficient total balance or bad allocation never consumes the operation ID', async () => {
  await accrue(a, 'purchase', 20n);
  const redemption = await makeRedemption('redemption', partnerB, [{ issuerId: partnerA, amount: 10n }]);
  const redeem = program.connect(b).redeem;
  const [low, high] = [partnerA, partnerB].sort();
  const cases = [
    [{ amount: 21n, allocations: [{ issuerId: partnerA, amount: 21n }] }, 'InsufficientBalance'],
    [{ allocations: [] }, 'InvalidAllocationCount'],
    [{ allocations: Array(33).fill(redemption.allocations[0]) }, 'InvalidAllocationCount'],
    [{ allocations: [{ issuerId: high, amount: 5n }, { issuerId: low, amount: 5n }] }, 'InvalidAllocationOrder'],
    [{ allocations: [{ issuerId: low, amount: 5n }, { issuerId: low, amount: 5n }] }, 'InvalidAllocationOrder'],
    [{ allocations: [{ issuerId: ZeroHash, amount: 10n }] }, 'InvalidAllocationOrder'],
    [{ allocations: [{ issuerId: low, amount: 0n }] }, 'InvalidAmount'],
    [{ allocations: [{ issuerId: low, amount: 9n }] }, 'AllocationTotalMismatch'],
    [{ allocations: [{ issuerId: low, amount: 11n }] }, 'AllocationTotalMismatch'],
  ];
  for (const [change, error] of cases) {
    await expectRevert(redeem.staticCall({ ...redemption, ...change }, '0x'), error, program);
    assert.equal((await program.operations(redemption.operationId)).kind, 0n);
  }
  assert.equal(await token.totalSupply(), 20n);
  const signature = await signRedemption(customer, program, redemption);
  await (await redeem(redemption, signature)).wait();
  assert.equal(await token.totalSupply(), 10n);
});

test('a later allocation failure rolls back an earlier allocation and debt in a mined transaction', async () => {
  const [first, second] = [
    { issuerId: partnerA, signer: a },
    { issuerId: partnerC, signer: c },
  ].sort((left, right) => left.issuerId.localeCompare(right.issuerId));
  await accrue(first.signer, 'purchase-first', 20n);
  await accrue(second.signer, 'purchase-second', 2n);
  const redemption = await makeRedemption('redemption', partnerB, [
    { issuerId: first.issuerId, amount: 10n },
    { issuerId: second.issuerId, amount: 3n },
  ]);
  const signature = await signRedemption(customer, program, redemption);
  const redeem = program.connect(b).redeem;
  await expectRevert(redeem.staticCall(redemption, signature), 'InsufficientIssuerBalance', program);

  const tx = await redeem(redemption, signature, { gasLimit: 700_000n });
  await assert.rejects(tx.wait(), (error) => error.code === 'CALL_EXCEPTION' && error.receipt.status === 0);
  assert.equal((await program.operations(redemption.operationId)).kind, 0n);
  assert.equal(await token.totalSupply(), 22n);
  assert.equal(await token.balanceOf(customer.address), 22n);
  assert.equal(await program.balanceByIssuer(customer.address, first.issuerId), 20n);
  assert.equal(await program.balanceByIssuer(customer.address, second.issuerId), 2n);
  assert.equal(await program.debt(first.issuerId, partnerB), 0n);

  await accrue(second.signer, 'purchase-more', 1n);
  await (await redeem(redemption, signature)).wait();
  assert.equal(await program.debt(first.issuerId, partnerB), 10n);
  assert.equal(await program.debt(second.issuerId, partnerB), 3n);
  assert.equal(await token.totalSupply(), 10n);
});

test('mixed redemption burns LT and records gross debts under stable partner IDs', async () => {
  await accrue(a, 'purchase-a', 80n);
  await accrue(b, 'purchase-b', 40n);
  await accrue(c, 'purchase-c', 20n);
  await (await registry.setPartnerActive(partnerC, false)).wait();
  const redemption = await makeRedemption('mixed', partnerB, [
    { issuerId: partnerA, amount: 70n },
    { issuerId: partnerB, amount: 15n },
    { issuerId: partnerC, amount: 15n },
  ]);
  const signature = await signRedemption(customer, program, redemption);
  await (await registry.setPartnerSigner(partnerB, outsider.address)).wait();
  await expectRevert(program.connect(b).redeem.staticCall(redemption, signature), 'InactivePartnerSigner', registry);
  assert.equal(await registry.partnerIdBySigner(b.address), ZeroHash);
  assert.equal(await registry.partnerIdBySigner(outsider.address), partnerB);

  const receipt = await (await program.connect(outsider).redeem(redemption, signature)).wait();
  const events = programEvents(receipt);
  const allocations = events.filter(({ name }) => name === 'AllocationConsumed');
  assert.deepEqual(
    allocations.map(({ args }) => [...args]),
    redemption.allocations.map(({ issuerId, amount }) => [redemption.operationId, issuerId, amount]),
  );
  const debtEvents = events.filter(({ name }) => name === 'DebtIncreased');
  assert.deepEqual(
    debtEvents.map(({ args }) => [...args]),
    redemption.allocations
      .filter(({ issuerId }) => issuerId !== partnerB)
      .map(({ issuerId, amount }) => [redemption.operationId, issuerId, partnerB, amount, amount]),
  );
  assert.deepEqual([...events.at(-1).args], [redemption.operationId, customer.address, partnerB, 100n]);
  assert.equal(events.at(-1).name, 'Redeemed');
  const transfer = receipt.logs.find((log) => log.address === token.target);
  assert.deepEqual([...token.interface.parseLog(transfer).args], [customer.address, ZeroAddress, 100n]);
  assert.deepEqual([...(await program.operations(redemption.operationId))], [2n, customer.address, partnerB, 100n, 0n]);

  const repeated = await makeRedemption('mixed-again', partnerB, [{ issuerId: partnerA, amount: 2n }]);
  await (await program.connect(outsider).redeem(repeated, await signRedemption(customer, program, repeated))).wait();
  const reverse = await makeRedemption('reverse', partnerA, [{ issuerId: partnerB, amount: 12n }]);
  await (await program.connect(a).redeem(reverse, await signRedemption(customer, program, reverse))).wait();
  assert.deepEqual(
    await Promise.all([partnerA, partnerB, partnerC].map((issuer) => program.balanceByIssuer(customer.address, issuer))),
    [8n, 13n, 5n],
  );
  assert.equal(await token.balanceOf(customer.address), 26n);
  assert.equal(await token.totalSupply(), 26n);
  assert.equal(await program.debt(partnerA, partnerB), 72n);
  assert.equal(await program.debt(partnerB, partnerA), 12n);
  assert.equal(await program.debt(partnerC, partnerB), 15n);
  assert.equal(await program.debt(partnerB, partnerB), 0n);
});
