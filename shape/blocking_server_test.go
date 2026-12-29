package shape

import (
	"context"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const blockingServerRequiredMessage = "the server cannot answer while this call blocks; use spawn or execFile and wait for the child to end"

func blockingServerCandidate(stepCode string) map[string]any {
	const feature = `Feature: Server interaction
  Scenario: Run client against server
    When is-even: the client calls the test server
    Then is-even: the request succeeds
`
	const stepPath = "features/steps/is-even__steps.js"
	return map[string]any{"files": []any{
		map[string]any{"path": project.IntentMDPath(shpSlug), "content": shpScopedIntentMD},
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": feature},
		map[string]any{"path": stepPath, "content": stepCode},
	}}
}

func runBlockingServerSelfCheck(t *testing.T, f *shpFx) ([]map[string]any, error) {
	t.Helper()
	const feature = `Feature: Server interaction
  Scenario: Run client against server
    When is-even: the client calls the test server
    Then is-even: the request succeeds
`
	f.setFeatureReport("report", feature, "PASSED", 0)
	f.newSession()
	_, err := Shape(context.Background(), f.S, ShapeInput{
		Project: f.Root, Tools: fixtureTools(f.S), Slug: shpSlug, Request: "Check blocking server step.",
		Client: f.Client,
	})
	return shpNamed(f.events(), "step_selfcheck"), err
}

func findBlockingServerEventItem(events []map[string]any, wantFile string) (map[string]any, bool) {
	for _, ev := range events {
		items, _ := ev["items"].([]any)
		for _, raw := range items {
			m, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if m["check"] == "blocking_server" && m["file"] == wantFile && m["ok"] == false {
				return m, true
			}
		}
	}
	return nil, false
}

func TestStepSelfCheckRefusesBlockingCallOnInProcessServer(t *testing.T) {
	parallel(t)
	const stepPath = "features/steps/is-even__steps.js"
	cases := []struct {
		name           string
		steps          string
		wantServerLine string
		wantCallLine   string
	}{
		{
			name: "direct server port and spawnSync",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const port = server.address().port;
  const result = spawnSync('node', ['-e', 'process.exit(0)', String(port)]);
  this.status = result.status;
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
			wantServerLine: "5",
			wantCallLine:   "8",
		},
		{
			name: "direct server url template and execFileSync",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { execFileSync } = require('node:child_process');
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const url = ` + "`http://127.0.0.1:${server.address().port}`" + `;
  execFileSync('./cli', ['fetch', url]);
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
			wantServerLine: "5",
			wantCallLine:   "8",
		},
		{
			name: "same-file server and blocking helpers",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
function startServer() {
  const srv = http.createServer((req, res) => { res.end('ok'); });
  return new Promise(resolve => srv.listen(0, '127.0.0.1', () => {
    resolve({ server: srv, url: ` + "`http://127.0.0.1:${srv.address().port}`" + ` });
  }));
}
function runClient(targetUrl) {
  return spawnSync('./cli', [targetUrl]);
}
When('is-even: the client calls the test server', async function () {
  const { server, url } = await startServer();
  runClient(url);
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
			wantServerLine: "14",
			wantCallLine:   "15",
		},
		{
			name: "module.exports and this helper calls",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { execSync } = require('node:child_process');
module.exports.openSrv = function () {
  return http.createServer((req, res) => { res.end('ok'); });
};
function callCli(port) {
  return execSync('curl http://127.0.0.1:' + port);
}
When('is-even: the client calls the test server', function () {
  const server = module.exports.openSrv();
  const port = server.address().port;
  this.callCli(port);
});
Then('is-even: the request succeeds', function () {});
`,
			wantServerLine: "11",
			wantCallLine:   "13",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := blockingServerCandidate(tc.steps)
			f := newShpFx(t, shpSubmit("c1", candidate), shpSubmit("c2", candidate), shpSubmit("c3", candidate))
			events, err := runBlockingServerSelfCheck(t, f)
			problem := shpWantError(t, err, "intent", "no_progress", "", 1)
			msg := strings.Join(problem.Lines, "\n")
			shpContains(t, "feedback file", msg, stepPath)
			shpContains(t, "feedback server line", msg, tc.wantServerLine)
			shpContains(t, "feedback call line", msg, tc.wantCallLine)
			shpContains(t, "feedback message", msg, blockingServerRequiredMessage)

			item, ok := findBlockingServerEventItem(events, stepPath)
			if !ok {
				t.Fatalf("step_selfcheck event missing blocking_server item for %s: %v", stepPath, events)
			}
			detail, _ := item["detail"].(string)
			shpContains(t, "event detail server line", detail, tc.wantServerLine)
			shpContains(t, "event detail call line", detail, tc.wantCallLine)
			shpContains(t, "event detail message", detail, blockingServerRequiredMessage)
		})
	}
}

func TestStepSelfCheckAllowsNonBlockingOrUnrelatedServerSteps(t *testing.T) {
	parallel(t)
	const stepPath = "features/steps/is-even__steps.js"
	cases := []struct {
		name  string
		steps string
	}{
		{
			name: "non-blocking spawn with awaited exit",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawn } = require('node:child_process');
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const url = ` + "`http://127.0.0.1:${server.address().port}`" + `;
  const child = spawn('node', ['-e', 'process.exit(0)', url]);
  await new Promise(resolve => child.once('exit', resolve));
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
		},
		{
			name: "unrelated spawnSync such as git",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const sha = spawnSync('git', ['rev-parse', 'HEAD']);
  this.sha = sha.stdout;
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
		},
		{
			name: "blocking call after closing the server",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const port = server.address().port;
  await new Promise(resolve => server.close(resolve));
  spawnSync('node', ['-e', 'process.exit(0)', String(port)]);
});
Then('is-even: the request succeeds', function () {});
`,
		},
		{
			name: "method call on another object matching helper name",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
function invoke(url) {
  return spawnSync('./cli', [url]);
}
const browser = { invoke: () => {} };
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const url = ` + "`http://127.0.0.1:${server.address().port}`" + `;
  browser.invoke(url);
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
		},
		{
			name: "file helper receives url for browser and runs unrelated spawnSync",
			steps: `const { When, Then } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
const browser = { open: () => {} };
function openAndCheckGit(url) {
  browser.open(url);
  return spawnSync('git', ['rev-parse', 'HEAD']);
}
When('is-even: the client calls the test server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const url = ` + "`http://127.0.0.1:${server.address().port}`" + `;
  openAndCheckGit(url);
  server.close();
});
Then('is-even: the request succeeds', function () {});
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := blockingServerCandidate(tc.steps)
			f := newShpFx(t, shpSubmit("c1", candidate))
			events, _ := runBlockingServerSelfCheck(t, f)
			if len(events) == 0 {
				t.Fatalf("expected step_selfcheck event")
			}
			if item, found := findBlockingServerEventItem(events, stepPath); found {
				t.Fatalf("unexpected blocking_server refusal: %v", item)
			}
		})
	}
}

func TestStepSelfCheckIgnoresEarlierIntentServerBlocking(t *testing.T) {
	parallel(t)
	const earlierPath = "features/steps/earlier-intent__steps.js"
	const earlierSteps = `const { When } = require('@cucumber/cucumber');
const http = require('node:http');
const { spawnSync } = require('node:child_process');
When('earlier-intent: blocks its own server', async function () {
  const server = http.createServer((req, res) => { res.end('ok'); });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const port = server.address().port;
  spawnSync('./cli', [String(port)]);
  server.close();
});
`
	const ownPath = "features/steps/is-even__steps.js"
	const ownSteps = `const { When, Then } = require('@cucumber/cucumber');
When('is-even: the client calls the test server', function () {});
Then('is-even: the request succeeds', function () {});
`
	candidate := blockingServerCandidate(ownSteps)
	f := newShpFx(t, shpSubmit("c1", candidate))
	f.write(earlierPath, earlierSteps)
	f.git("add", earlierPath)
	f.git("commit", "-qm", "earlier intent step file with blocking server")

	events, _ := runBlockingServerSelfCheck(t, f)
	if len(events) == 0 {
		t.Fatalf("expected step_selfcheck event")
	}
	if item, found := findBlockingServerEventItem(events, earlierPath); found {
		t.Fatalf("earlier intent step file should be ignored, got refusal: %v", item)
	}
	if item, found := findBlockingServerEventItem(events, ownPath); found {
		t.Fatalf("own clean step file should not be refused, got: %v", item)
	}
}
