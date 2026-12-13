'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const {Given, Then} = require('@cucumber/cucumber');
const h = require('./shape-approval-complete-pipe-input__driver/run.js');
const prefix = 'shape-approval-complete-pipe-input: ';
Given(prefix + 'the Node and Cucumber tools and the step ownership source are available', function() {
  assert.ok(process.env.KOGEN_NODE && fs.statSync(process.env.KOGEN_NODE).isFile(), 'KOGEN_NODE must name the Node executable');
  assert.ok(process.env.KOGEN_CUCUMBER && fs.statSync(process.env.KOGEN_CUCUMBER).isDirectory(), 'KOGEN_CUCUMBER must name the Cucumber installation');
  assert.ok(fs.statSync('shape/stepownership.go').isFile());
});
Then(prefix + 'every pair of a batch of {int} step pairs larger than {int} bytes, written in separate chunks, has the same ordered matches as when the whole input is available', {timeout: 115000}, function(pairs, bytes) {
  const report = h.run('matches');
  assert.equal(report.slugs.length, pairs);
  assert.ok(report.inputBytes > bytes, 'the batch must exceed ' + bytes + ' bytes: ' + report.inputBytes);
  h.observeMatches(report);
});
Then(prefix + 'the two planted collisions in that batch refuse the first pair in Intent order, Intent {string}, with reason {string}', {timeout: 115000}, function(slug, reason) {
  h.observeRefusal(h.run('collision'), slug);
  assert.equal(h.run('collision').refusal.reason, reason);
});
Then(prefix + 'a clean large batch passes with {int} Node loader', {timeout: 115000}, function(loaders) {
  h.observeRefusal(h.run('clean'));
  assert.equal(h.run('clean').refusal.loaders, loaders);
});
Then(prefix + 'a throwing module and an exiting module lose only their own pairs and the collision with Intent {string} is still refused', {timeout: 115000}, function(slug) {
  h.observeIsolation(h.run('isolation'), slug);
});
Then(prefix + 'the existing step ownership tests run and pass', {timeout: 115000}, function() {
  h.observeExisting(h.existing());
});
