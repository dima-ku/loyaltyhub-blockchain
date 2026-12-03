import { mkdir, writeFile } from 'node:fs/promises';
import { chainId, connectLocal, localPort, rpcUrl } from './local.mjs';
import { deployLoyalty } from './loyalty.mjs';

const port = localPort();
const provider = await connectLocal(port);
try {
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
  const path = new URL('../deployments/', import.meta.url);
  await mkdir(path, { recursive: true });
  const json = JSON.stringify(manifest, null, 2) + '\n';
  await writeFile(new URL('local.json', path), json);
  console.log(json.trimEnd());
} finally {
  provider.destroy();
}
