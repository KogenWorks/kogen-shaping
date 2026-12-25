'use strict'

const assert = require('node:assert')
const { spawnSync } = require('node:child_process')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { Then } = require('@cucumber/cucumber')

const moduleName = 'github.com/KogenAI/kogen-verification'
const driverPackage = './features/steps/shape-leaves-short-values-alone__driver'

// run gives a command the caller's environment without Kogen's and Git's own variables.
function run(command, args, extra = {}) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !/^(KOGEN|GIT)_/.test(name)))
  return spawnSync(command, args, { env: { ...env, ...extra }, encoding: 'utf8', timeout: 110000, maxBuffer: 16 * 1024 * 1024 })
}

function succeeded(result, command) {
  assert.ok(result.status === 0, `${command}: got status ${result.status} ${result.error || ''}, want 0\n${result.stdout}${result.stderr}`)
  return result.stdout
}

Then('shape-leaves-short-values-alone: kogen-verification resolves to {string} without a replacement', { timeout: 115000 }, function (version) {
  const format = '{{.Version}} replaced={{if .Replace}}yes{{else}}no{{end}}'
  const got = succeeded(run('go', ['list', '-m', '-f', format, moduleName]), `go list -m ${moduleName}`).trim()
  assert.strictEqual(got, `${version} replaced=no`, `${moduleName}: got ${got}, want ${version} replaced=no`)
})

Then('shape-leaves-short-values-alone: the test {string} in {string} passes with the environment entry {string}', { timeout: 115000 }, function (test, pkg, entry) {
  const cut = entry.indexOf('=')
  const args = ['test', '-json', '-count=1', '-run', `^${test}$`, pkg]
  const command = `${entry} go ${args.join(' ')}`
  const result = run('go', args, { [entry.slice(0, cut)]: entry.slice(cut + 1), GOFLAGS: '-trimpath' })
  let outcome = 'absent'
  let output = ''
  for (const line of (result.stdout || '').split('\n')) {
    if (!line.startsWith('{')) continue
    const event = JSON.parse(line)
    output += event.Output || ''
    if (event.Test === test && ['pass', 'fail', 'skip'].includes(event.Action)) outcome = event.Action
  }
  assert.ok(result.status === 0 && outcome === 'pass', `${test}: got ${outcome} (status ${result.status} ${result.error || ''}), want pass\n$ ${command}\n${output.slice(-3000)}${result.stderr}`)
})

Then('shape-leaves-short-values-alone: the resolved redactor given the environment entry {string} and no home directory returns {string} unchanged', { timeout: 115000 }, function (entry, text) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'short-values-'))
  try {
    const binary = path.join(dir, 'driver')
    succeeded(run('go', ['build', '-o', binary, driverPackage]), `go build ${driverPackage}`)
    const got = succeeded(run(binary, [entry, text]), 'driver')
    assert.strictEqual(got, text, `redaction with ${entry}: got ${JSON.stringify(got)}, want ${JSON.stringify(text)}`)
  } finally {
    fs.rmSync(dir, { recursive: true, force: true })
  }
})
