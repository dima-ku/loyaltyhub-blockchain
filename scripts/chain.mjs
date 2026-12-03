import { once } from 'node:events';
import { localPort, rpcUrl, startAnvil } from './local.mjs';

const port = localPort();
const child = startAnvil(port);
for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => child.kill(signal));
}
console.log(`Starting local LoyaltyHub RPC at ${rpcUrl(port)}`);
const [code] = await once(child, 'exit');
process.exitCode = code ?? 0;
