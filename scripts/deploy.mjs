import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { chainId, connectLocal, localPort, rpcUrl } from './local.mjs';
import { deployLoyalty } from './loyalty.mjs';

const port = localPort();
const provider = await connectLocal(port);
try {
  const path = new URL('../deployments/', import.meta.url);
  const manifestPath = new URL('local.json', path);
  try {
    const current = JSON.parse(await readFile(manifestPath, 'utf8'));
    const addresses = Object.values(current.contracts ?? {});
    const reusable = current.chainId === chainId && addresses.length === 3
      && (await Promise.all(addresses.map((address) => provider.getCode(address)))).every((code) => code !== '0x');
    if (reusable) {
      console.log(JSON.stringify(current, null, 2));
      process.exit(0);
    }
  } catch (error) {
    if (error.code !== 'ENOENT') throw error;
  }
  const { admin, registry, program, token } = await deployLoyalty(provider);
  const manifest = {
    chainId,
    rpcUrl: rpcUrl(port),
    admin: admin.address,
    contracts: {
      PartnerRegistry: await registry.getAddress(),
      LoyaltyProgram: await program.getAddress(),
      LoyaltyToken: await token.getAddress(),
    },
    deploymentTransactions: {
      PartnerRegistry: registry.deploymentTransaction().hash,
      LoyaltyProgram: program.deploymentTransaction().hash,
    },
  };
  await mkdir(path, { recursive: true });
  const json = JSON.stringify(manifest, null, 2) + '\n';
  await writeFile(manifestPath, json);
  console.log(json.trimEnd());
} finally {
  provider.destroy();
}
