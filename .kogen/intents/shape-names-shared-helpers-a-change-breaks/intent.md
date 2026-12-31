# Name the shared test helpers a change makes false

Slug: shape-names-shared-helpers-a-change-breaks
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Name the shared test helpers a change makes false

Slug: shape-names-shared-helpers-a-change-breaks

### Problem
A request that removes or changes existing behaviour often makes a shared test helper wrong: the helper holds the old expected text or the old fixture. Shape writes an Intent that does not name that helper. The builder is told not to change what an existing shared helper does unless the Intent names it, so it either breaks the earlier tests or changes the helper anyway, and Review then blocks the finished work. The Build stops and all of it is lost.

Seen on 30 Dec 2026: a request to drop removed providers was built in full. Its Review ended with "review_blocked": "test/acceptance/support/handlers.js was modified (updating providerHelp) without being named in the approved Intent. Restoring it byte-for-byte would break spec/features/09-cli-and-process.feature, and the constant cannot be overridden outside handlers.js within the Intent." Two other queued items that depended on it are held.

### Need
When what the request asks for makes an existing shared test helper or fixture false, the Intent that Shape publishes names that file and says what in it has to change. The person sees the file in the Files list of the card they approve, and the change in the Intent's text. Shape finds these helpers itself: it looks in the project's shared test support for the text, names and values the request removes or changes; the request's author does not have to know about them.

This is a change to Shape only. Build already allows a change to shared support that the Intent names, and Review already reads the Intent.

Stays as today: a shared helper the request does not make false is not named, other Intents' own files are never edited, and protected files follow their current rules.

### Acceptance
Each is proved in this repository by a test with a scripted shaper model on a small project that has one shared helper holding an expected text.
1. The request removes that text. A package that does not name the helper is not published: Shape tells the shaper which file and value it missed. False today.
2. The package that names the helper is published, the card lists the helper under Files and the Intent says which value changes.
3. A request that makes nothing in the helper false publishes a package that does not name it, with no extra round.
4. When the helper is protected, Shape treats it as it treats any protected file today.
