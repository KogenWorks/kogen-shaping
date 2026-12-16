'use strict';
if (require.main !== module) return;
const {spawn} = require('node:child_process');
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
const child = spawn(process.execPath, process.argv.slice(2), {stdio: ['pipe', 'inherit', 'inherit']});
child.stdin.on('error', () => {});
child.on('exit', code => process.exit(code === null ? 1 : code));
const chunks = [];
process.stdin.on('data', chunk => chunks.push(chunk));
process.stdin.on('end', async () => {
  const input = Buffer.concat(chunks);
  await sleep(300);
  let at = 0;
  let odd = true;
  while (at < input.length && child.exitCode === null) {
    const size = odd ? 32769 : 32768;
    odd = !odd;
    child.stdin.write(input.subarray(at, at + size));
    at += size;
    await sleep(100);
  }
  child.stdin.end();
});
