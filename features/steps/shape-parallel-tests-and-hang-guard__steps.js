'use strict';

const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then } = require('@cucumber/cucumber');

const driverSource = path.join(__dirname, 'shape-parallel-tests-and-hang-guard__driver', 'main.go');

function runDriver(check) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'shp-hang-guard-'));
  const bin = path.join(dir, 'driver');
  try {
    execFileSync('go', ['build', '-o', bin, driverSource], { encoding: 'utf8' });
    execFileSync(bin, [process.cwd(), check], { encoding: 'utf8' });
  } catch (err) {
    const output = `${err.stdout || ''}${err.stderr || ''}`.trim();
    assert.fail(`driver check ${check} failed (exit ${err.status}): ${output || err.message}`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

Given('shape-parallel-tests-and-hang-guard: the checkout contains shape fixture and clock tests', function () {
  assert.ok(fs.existsSync(path.join(process.cwd(), 'shape', 'helper_test.go')), 'shape/helper_test.go missing');
  assert.ok(fs.existsSync(path.join(process.cwd(), 'shape', 'controls_time_cap_test.go')), 'shape/controls_time_cap_test.go missing');
  assert.ok(fs.existsSync(path.join(process.cwd(), '.kogen', 'project.yaml')), '.kogen/project.yaml missing');
});

Then('shape-parallel-tests-and-hang-guard: newShpFxRun reuses a shared template repository and avoids per-fixture accept.sh writes', function () {
  runDriver('fixture-reuse');
});

Then('shape-parallel-tests-and-hang-guard: TestControlsTimeCapHungRunEndedAndNamed does not rely on global Aux\\/trace line count', function () {
  runDriver('clock-order');
});

Then('shape-parallel-tests-and-hang-guard: go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed .\\/shape passes', function () {
  try {
    execFileSync('go', ['test', '-count=5', '-run', '^TestControlsTimeCapHungRunEndedAndNamed$', './shape'], {
      cwd: process.cwd(),
      encoding: 'utf8',
    });
  } catch (err) {
    const output = `${err.stdout || ''}${err.stderr || ''}`.trim();
    assert.fail(`go test -count=5 -run TestControlsTimeCapHungRunEndedAndNamed ./shape failed (exit ${err.status}): ${output || err.message}`);
  }
});

Then('shape-parallel-tests-and-hang-guard: ".kogen\\/project.yaml" is unchanged', function () {
  runDriver('project-yaml');
});
