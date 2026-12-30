const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Given, Then } = require('@cucumber/cucumber');

const WORLD_KEY = 'go-test-check-may-take-forty-minutes';
const CONFIG_PATH = path.join('.kogen', 'project.yaml');
const OLD_COMMAND_LINE = "      run: 'GOFLAGS=-trimpath go test ./...'";
const NEW_COMMAND_LINE = "      run: 'GOFLAGS=-trimpath go test -timeout 40m ./...'";

const BASELINE_LINES = [
  'version: 1',
  'commands:',
  '  setup:',
  "    - 'npm ci --prefix testdata/tools/cucumber'",
  "    - 'npm ci --prefix testdata/tools/quint'",
  '  fix:',
  "    - 'gofmt -w .'",
  '  checks:',
  '    - name: format',
  '      run: \'test -z "$(gofmt -l .)"\'',
  '    - name: compile',
  "      run: 'go build ./...'",
  '    - name: vet',
  "      run: 'go vet ./...'",
  '    - name: go-test',
  OLD_COMMAND_LINE,
  '    - name: spec',
  "      run: 'sh spec/check.sh'",
  '  acceptance:',
  '    run: \'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require \'\'features/steps/*.js\'\' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"\'',
  "    steps_dir: 'features/steps'",
];

const EXPECTED_CONTENT = BASELINE_LINES.map((line, index) => (index === 15 ? NEW_COMMAND_LINE : line)).join('\n') + '\n';

Given('go-test-check-may-take-forty-minutes: the project configuration file is read', function () {
  const content = fs.readFileSync(CONFIG_PATH, 'utf8');
  this[WORLD_KEY] = { content };
});

Then('go-test-check-may-take-forty-minutes: the go-test check command includes the 40-minute timeout', function () {
  const content = this[WORLD_KEY].content;
  const lines = content.split('\n');
  const nameIndex = lines.indexOf('    - name: go-test');
  assert.notEqual(nameIndex, -1, 'expected to find "    - name: go-test" in .kogen/project.yaml');
  assert.equal(
    lines[nameIndex + 1],
    NEW_COMMAND_LINE,
    `go-test command line mismatch: got ${JSON.stringify(lines[nameIndex + 1])}, want ${JSON.stringify(NEW_COMMAND_LINE)}`
  );
});

Then('go-test-check-may-take-forty-minutes: every other line of the project configuration file is byte for byte unchanged', function () {
  const content = this[WORLD_KEY].content;
  assert.equal(
    content,
    EXPECTED_CONTENT,
    `expected only line 16 of .kogen/project.yaml to change from ${JSON.stringify(OLD_COMMAND_LINE)} to ${JSON.stringify(NEW_COMMAND_LINE)}`
  );
});
