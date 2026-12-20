'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const {Given, When, Then} = require('@cucumber/cucumber');
const driver = require('./shape-refuses-unloadable-replacement__driver/run.js');
const P = 'shape-refuses-unloadable-replacement: ';
let replacementLoadObservations;

Given(P + 'the supplied scripted Shape observer is available', function () {
  assert.ok(fs.existsSync(driver.harness), 'supplied Shape observer is missing');
});

When(P + 'the scripted shapings run with real Node and Cucumber', {timeout: 110000}, function () {
  replacementLoadObservations ||= driver.run();
});

Then(P + 'the {string} refusal starts with {string}, says nothing was published, and names {string}, line {int}, and {string}', function (name, prefix, file, line, errText) {
  driver.checks.refusal(replacementLoadObservations, name, prefix, file, line, errText);
});

Then(P + 'the {string} case reaches the shaper and accepts a loadable resubmission with exit {int} and no {string} text', function (name, exit, forbidden) {
  driver.checks.resubmissionReady(replacementLoadObservations, name, exit, forbidden);
});

Then(P + 'the {string} case does not publish the package', function (name) {
  driver.checks.notPublished(replacementLoadObservations, name);
});

Then(P + 'the {string} case ends ready with exit {int} and no {string} text', function (name, exit, forbidden) {
  driver.checks.ready(replacementLoadObservations, name, exit, forbidden);
});
