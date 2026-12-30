# Follow a repository's PRINCIPLES.md

Slug: shape-follows-principles-file
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Follow a repository's PRINCIPLES.md

Slug: shape-follows-principles-file

### Problem
Kogen used without Studio has no place where a team's standing rules reach a request being shaped. A repository can hold a `PRINCIPLES.md`, but Shape's model sees it only if it happens to search for it, so a request against a principle can be shaped and built as written.

### Need
When the project has a committed `PRINCIPLES.md` at its root, Shape's model receives its whole text with the request, as the project's standing rules. A request that contradicts one becomes a numbered question to the person naming that principle, not a silent choice either way. Such a question reaches the person even though Shape otherwise asks only about interface and handoff matters. The Intent follows the rules the request does not mention. A file over 8 KiB is refused with the file's name and the limit. Without the file, what the model receives is unchanged.

### Acceptance
Checked at the Shape entry point with a scripted model:
1. With the file, the first model request contains its text.
2. The text tells the model to ask a question when the request contradicts a rule.
3. A file over the limit refuses with its name and the limit.
4. Without the file the first model request is byte for byte what it is today.
