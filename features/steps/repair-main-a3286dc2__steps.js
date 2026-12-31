const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

let run;

After(function () {
  if (run) fs.rmSync(run.dir, { recursive: true, force: true });
  run = undefined;
});

Given('repair-main-a3286dc2: stand-ins for go and gofmt that record their calls', function () {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'repair-main-a3286dc2-'));
  const log = path.join(dir, 'calls');
  fs.writeFileSync(log, '');
  fs.writeFileSync(path.join(dir, 'go'), '#!/bin/sh\nprintf \'%s|%s\\n\' "$GOFLAGS" "$*" >> "$REPAIR_MAIN_A3286DC2_LOG"\n', { mode: 0o755 });
  fs.writeFileSync(path.join(dir, 'gofmt'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  run = { dir, log };
});

When('repair-main-a3286dc2: make check runs', async function () {
  const env = { ...process.env, PATH: `${run.dir}${path.delimiter}${process.env.PATH}`, REPAIR_MAIN_A3286DC2_LOG: run.log };
  for (const name of ['GOFLAGS', 'MAKEFLAGS', 'MFLAGS', 'MAKELEVEL']) delete env[name];
  run.result = await new Promise((resolve) => {
    execFile('make', ['check'], { env, timeout: 60000 }, (error, stdout, stderr) => {
      resolve({ error, output: `${stdout}${stderr}` });
    });
  });
  run.calls = fs.readFileSync(run.log, 'utf8').split('\n').filter(Boolean).map((line) => {
    const at = line.indexOf('|');
    return { goflags: line.slice(0, at), args: line.slice(at + 1) };
  });
});

Then('repair-main-a3286dc2: make check ran go with {string}, {string} and {string}', function (first, second, third) {
  assert.equal(run.result.error, null, `make check got a failure, want success:\n${run.result.output}`);
  const got = run.calls.map((call) => call.args);
  const want = [first, second, third];
  assert.deepEqual(got, want, `go calls: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('repair-main-a3286dc2: the go test call had GOFLAGS {string}', function (want) {
  const call = run.calls.find((c) => c.args.startsWith('test '));
  assert.ok(call, `got no go test call, want one:\n${run.result.output}`);
  assert.equal(call.goflags, want, `GOFLAGS: got ${JSON.stringify(call.goflags)}, want ${JSON.stringify(want)}`);
});
