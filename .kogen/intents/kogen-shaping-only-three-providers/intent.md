# Stop using removed providers in kogen-shaping

Slug: kogen-shaping-only-three-providers
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Stop using removed providers in kogen-shaping

Slug: kogen-shaping-only-three-providers

### Problem

Only ChatGPT, Claude and Gemini are supported. kogen-shaping still forwards a role base address and its component tests rely on openai-compatible, so the coming removal from the shared components would break it.

### Need

kogen-shaping forwards no base address for a role and neither offers, names nor tests a removed provider (supergrok, openai-compatible, messages-compatible). Tests that used a removed provider as a stand-in use a supported one through the existing loopback test settings.

ChatGPT, Claude and Gemini behave as before. This runs against the current pinned components; it moves no pin. Earlier accepted behaviour that names a removed provider is replaced by this request.

### Acceptance

- A base address configured for a role is not sent anywhere by kogen-shaping.
- Outside earlier Intent records, the repository names no removed provider.
- All checks pass.
