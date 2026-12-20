'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const {Given, When, Then} = require('@cucumber/cucumber');
const driver = require('./shape-refuses-foreign-hook-failure__driver/run.js');
const P = 'shape-refuses-foreign-hook-failure: ';
let foreignHookObservations;

Given(P + 'the supplied scripted Shape observer is available', function () {
  assert.ok(fs.existsSync(driver.harness), 'supplied Shape observer is missing');
});

When(P + 'the scripted shapings run with real Cucumber', {timeout: 110000}, function () {
  foreignHookObservations ||= driver.run();
});

Then(P + 'the {string} refusal starts with {string} and names {string}, line {int}, and {string}', function (name, prefix, file, line, errText) {
  driver.checks.refusal(foreignHookObservations, name, prefix, file, line, errText);
});

Then(P + 'the {string} case accepts the renamed World key with exit {int} and {string}', function (name, exit, scenarios) {
  driver.checks.accepted(foreignHookObservations, name, exit, scenarios);
});

Then(P + 'the {string} refusal names {string} and line {int} once', function (name, file, line) {
  driver.checks.namedOnce(foreignHookObservations, name, file, line);
});

Then(P + 'the {string} and {string} cases finish with exit {int} and no {string} text', function (first, second, exit, forbidden) {
  driver.checks.noCollision(foreignHookObservations, [first, second], exit, forbidden);
});

Then(P + 'the {string} case is accepted as ordinary red with {int} failed scenarios, {int} passed, and no {string} text', function (name, failed, passed, forbidden) {
  driver.checks.reusedAccepted(foreignHookObservations, name, failed, passed, forbidden);
});
