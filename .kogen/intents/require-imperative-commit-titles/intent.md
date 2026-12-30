# Require imperative commit titles

Slug: require-imperative-commit-titles
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Require imperative commit titles

Slug: require-imperative-commit-titles

### Problem

When `kogen-shaping` builds an Intent from a request whose first line has no space or fails title checks, `requestTitle()` in `shape/request_intent.go` falls back to turning the slug into a title. In addition, non-imperative subjects such as `"Queue says why nothing is built"`, `"Studio check regressed 20261229"`, and `"No workspaces step1"` are not rejected before committing, so commits land with slug-derived or non-imperative subjects.

### Need

Make `kogen-shaping` enforce imperative commit subjects for every customer regardless of how the request is written:

1. Never generate a commit subject or Intent title from a slug.
2. When a request has no valid imperative title, whoever writes the Intent or the Build supplies an imperative title (capitalized imperative verb, at most 50 characters, no trailing period, no `:` or backtick) that states what the change does.
3. Before the Build starts, so that nothing is built twice for a title, a check refuses any subject that breaks the rule (over 50 characters, trailing period, `:` or backtick, or not starting with a capitalized imperative verb) and explains in plain words how to repair it.

### Acceptance

- A request whose first line is a bare slug (no space) or lacks a valid imperative title does not produce a title derived from the slug; instead, the Intent or Build supplies an imperative title describing what the change does.
- The check refuses `"Queue says why nothing is built"`, `"Studio check regressed 20261229"`, and `"No workspaces step1"`, each with a message explaining how to repair the subject into a capitalized imperative title of at most 50 characters without a trailing period, `:`, or backtick.
- The rule about the verb is judged by a model that reads the title, not by a fixed list of verbs, so an unusual but correct verb passes: `"Treat stored brand identity as approved"` and `"Debounce the search field"` are accepted. Length and characters are checked by code.
- The check accepts a valid imperative subject such as `"Require imperative commit titles"`.
