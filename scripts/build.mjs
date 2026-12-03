import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import solc from 'solc';

const root = fileURLToPath(new URL('../', import.meta.url));
const names = ['LoyaltyProgram', 'LoyaltyToken', 'PartnerRegistry'];
const sources = Object.fromEntries(names.map((name) => {
  const file = `contracts/${name}.sol`;
  return [file, { content: readFileSync(join(root, file), 'utf8') }];
}));
const input = {
  language: 'Solidity',
  sources,
  settings: {
    optimizer: { enabled: true, runs: 200 },
    evmVersion: 'cancun',
    outputSelection: { '*': { '*': ['abi', 'evm.bytecode.object'] } },
  },
};
const output = JSON.parse(solc.compile(JSON.stringify(input), {
  import(path) {
    if (!path.startsWith('@openzeppelin/contracts/')) return { error: `Unknown import: ${path}` };
    return { contents: readFileSync(join(root, 'node_modules', path), 'utf8') };
  },
}));
for (const diagnostic of output.errors ?? []) {
  console.error(diagnostic.formattedMessage.trimEnd());
}
if (output.errors?.some(({ severity }) => severity === 'error')) process.exit(1);

const check = process.argv.includes('--check');
mkdirSync(join(root, 'abi'), { recursive: true });
mkdirSync(join(root, 'artifacts'), { recursive: true });
for (const name of names) {
  const { abi, evm } = output.contracts[`contracts/${name}.sol`][name];
  const abiPath = join(root, 'abi', `${name}.json`);
  const formattedAbi = JSON.stringify(abi, null, 2) + '\n';
  if (check) {
    if (readFileSync(abiPath, 'utf8') !== formattedAbi) {
      throw new Error(`Outdated ABI for ${name}. Run npm run build.`);
    }
  } else {
    writeFileSync(abiPath, formattedAbi);
  }
  writeFileSync(join(root, 'artifacts', `${name}.json`), JSON.stringify({
    abi,
    bytecode: `0x${evm.bytecode.object}`,
  }));
}
console.log(`${check ? 'Verified' : 'Built'} ${names.join(', ')} (solc ${solc.version()})`);
