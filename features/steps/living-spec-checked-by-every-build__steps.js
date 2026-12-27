'use strict';

const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { Given, Then } = require('@cucumber/cucumber');

const WORLD_KEY = 'living-spec-checked-by-every-build';

function expectedScenarioIDs() {
  const ranges = [
    ['CMD', 1, 6],
    ['SHP', 1, 14],
    ['EVD', 1, 9],
    ['APR', 1, 9],
    ['PRE', 1, 8],
    ['REQ', 1, 5],
    ['REV', 1, 2],
    ['MOD', 1, 1],
  ];
  const ids = [];
  for (const [prefix, start, end] of ranges) {
    for (let i = start; i <= end; i += 1) {
      ids.push(`@${prefix}-${i}`);
    }
  }
  return ids;
}

Given('living-spec-checked-by-every-build: the repository checkout is ready', function () {
  this[WORLD_KEY] = { cwd: process.cwd() };
});

Then(
  'living-spec-checked-by-every-build: the shell check succeeds:',
  { timeout: 115000 },
  function (command) {
    const cwd = (this[WORLD_KEY] && this[WORLD_KEY].cwd) || process.cwd();
    const script = String(command).trim();
    return new Promise((resolve, reject) => {
      execFile(
        '/bin/sh',
        ['-c', script],
        { cwd, maxBuffer: 10 * 1024 * 1024 },
        (err, stdout, stderr) => {
          if (!err) {
            resolve();
            return;
          }
          const code = typeof err.code === 'number' ? err.code : String(err.code);
          reject(
            new Error(
              `command failed (exit ${code}): ${script}\nstdout:\n${stdout}\nstderr:\n${stderr}`
            )
          );
        }
      );
    });
  }
);

Then('living-spec-checked-by-every-build: the file {string} exists', function (relPath) {
  const cwd = (this[WORLD_KEY] && this[WORLD_KEY].cwd) || process.cwd();
  const fullPath = path.join(cwd, relPath);
  assert.ok(fs.existsSync(fullPath), `expected file to exist: ${relPath}`);
  assert.ok(fs.statSync(fullPath).isFile(), `expected regular file: ${relPath}`);
});

Then('living-spec-checked-by-every-build: the spec features contain all 54 required scenario IDs', function () {
  const cwd = (this[WORLD_KEY] && this[WORLD_KEY].cwd) || process.cwd();
  const featuresDir = path.join(cwd, 'spec', 'features');
  assert.ok(fs.existsSync(featuresDir), 'expected spec/features directory to exist');
  const entries = fs
    .readdirSync(featuresDir)
    .filter((name) => name.endsWith('.feature'))
    .sort();
  assert.ok(entries.length > 0, 'expected feature files under spec/features');
  const combined = entries
    .map((name) => fs.readFileSync(path.join(featuresDir, name), 'utf8'))
    .join('\n');
  const missing = expectedScenarioIDs().filter((id) => !new RegExp(`(^|\\s)${id}(\\s|$)`).test(combined));
  assert.deepEqual(missing, [], `missing required scenario IDs in spec/features/: ${missing.join(', ')}`);
});
