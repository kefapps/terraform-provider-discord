# Public Readiness Assessment

Assessment date: `2026-04-12`

## Current State

The fork now covers:

- L1 Ansyo-targeted surfaces validated against a real Discord sandbox
- L2 Community extensions:
  - `discord_welcome_screen`
  - extended `discord_managed_server`
  - extended `discord_forum_channel`
  - `discord_server_onboarding`
- generated resource docs
- end-to-end runnable examples
- local-consumption guidance without Terraform Registry publication
- optional smoke acceptance workflow for GitHub Actions

## Evidence Collected

The fork has been exercised with:

- `go test ./...`
- `./bin/build`
- `go generate ./...`
- `terraform fmt -check -recursive ./examples`
- `git diff --check`
- real acceptance runs on a dedicated Discord Community sandbox, including:
  - `discord_managed_server`
  - `discord_forum_channel`
  - `discord_role`
  - `discord_system_channel`
  - `discord_server_onboarding`
  - `discord_welcome_screen`
- `terraform init` / `terraform validate` on both end-to-end examples

## Known Limitations

- Discord may accept `rules_channel_id` and `public_updates_channel_id` updates with HTTP `200` while silently preserving the previous bindings when using a bot token.
- Community enablement itself still requires a manual action in the Discord UI before advanced Community resources can be managed reliably.
- Optional smoke acceptance in CI depends on a maintained Discord sandbox and repository secrets.

## Remaining Gaps Before A Broader Public Release

- Decide whether the release workflow should stay present but dormant, or be rewritten for the Kefjbo namespace before any public release process is activated.
- Add an explicit policy for maintaining the acceptance sandbox over time: ownership, cleanup cadence, and credential rotation.
- Decide how far compatibility promises should go for experimental Community surfaces before announcing them as stable.
- Prepare a minimal changelog/versioning discipline if the fork is meant to evolve independently of the upstream project.

## Decision

### Go

- public GitHub visibility of the fork, with GPL attribution kept explicit
- continued usage from private or public downstream repos through `dev_overrides` or filesystem mirrors
- community/internal adoption for real Discord infrastructure managed by Terraform

### No-go for now

- immediate Terraform Registry publication
- promising that all Community surfaces are stable across Discord API changes
- relying exclusively on CI without a maintained Discord sandbox

## Recommendation

Treat the fork as ready for broader source visibility and downstream consumption, but not yet ready for a polished public distribution story. The next threshold for a public release should be:

1. explicit namespace/release policy
2. maintained acceptance sandbox ownership
3. confirmation of which Community resources remain experimental
