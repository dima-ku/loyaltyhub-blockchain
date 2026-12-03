import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { createServer } from 'node:net';
import { setTimeout as sleep } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import { JsonRpcProvider } from 'ethers';

export const chainId = 31337;
const host = process.env.LOYALTYHUB_RPC_HOST ?? '127.0.0.1';
const bindHost = process.env.LOYALTYHUB_BIND_HOST ?? '127.0.0.1';
const anvil = fileURLToPath(new URL('../node_modules/@foundry-rs/anvil/bin.mjs', import.meta.url));

export function localPort() {
  const port = Number(process.env.LOYALTYHUB_PORT ?? 8545);
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw new Error('Invalid LOYALTYHUB_PORT');
  return port;
}

export function rpcUrl(port) {
  return `http://${host}:${port}`;
}

export function startAnvil(port, stdio = 'inherit') {
  const args = [
    anvil, '--host', bindHost, '--port', String(port), '--chain-id', String(chainId),
    '--hardfork', 'cancun', '--quiet',
  ];
  if (process.env.LOYALTYHUB_STATE_PATH) {
    args.push('--state', process.env.LOYALTYHUB_STATE_PATH, '--state-interval', '1');
  }
  return spawn(process.execPath, args, { stdio });
}

export async function connectLocal(port) {
  const url = rpcUrl(port);
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'eth_chainId', params: [] }),
    signal: AbortSignal.timeout(1000),
  });
  const result = await response.json();
  if (Number(result.result) !== chainId) throw new Error(`Expected local chain ID ${chainId} at ${url}`);
  return new JsonRpcProvider(url, chainId, { staticNetwork: true, cacheTimeout: -1 });
}

export async function stopAnvil(child) {
  if (child.exitCode !== null || child.signalCode !== null) return;
  const exit = once(child, 'exit');
  child.kill();
  await exit;
}

export async function startTemporaryChain() {
  const server = createServer();
  server.listen(0, host);
  await once(server, 'listening');
  const { port } = server.address();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
  const child = startAnvil(port, ['ignore', 'ignore', 'inherit']);
  try {
    let lastError;
    for (let attempt = 0; attempt < 100 && child.exitCode === null; ++attempt) {
      try {
        return { port, child, provider: await connectLocal(port) };
      } catch (error) {
        lastError = error;
      }
      await sleep(50);
    }
    throw new Error('Could not start the temporary Anvil chain', { cause: lastError });
  } catch (error) {
    await stopAnvil(child);
    throw error;
  }
}
