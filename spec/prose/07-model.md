# Approval model

`model/approval.qnt` states the lifecycle of one package: edits of `intent.md`, commits of other work, approvals by full hash and the answer preflight gives.

- @MOD-1 Preflight is ready exactly when the approval names the current package on the current commit. An approval under the hash before the last edit is refused, and so is an approval after both a commit and an edit since the last one.

The traces in `model/traces/` were produced from `spec/` with:

```sh
npx @informalsystems/quint run model/approval.qnt --invariant=readyIsCurrent --n-traces=6 --max-samples=400 --max-steps=7 --seed=0x5 --backend=typescript --out-itf='model/traces/trace{seq}.itf.json'
```
