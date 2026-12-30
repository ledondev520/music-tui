# Proposal: optimize-marquee-profile-pass

## Why

`writeMarqueeCentered` queries `lipgloss.ColorProfile().Name()` per
call while the mini/full player content builders already resolved the
profile once per frame.  Threading the profile through removes repeated
renderer mutex lookups in the centred marquee row hot path.

## What Changes

- Add `writeMarqueeCenteredProfile(sb, m, innerW, outerW, fg, profile)`;
  `writeMarqueeCentered` delegates after resolving the profile.
- Call the profile-taking variant from the direct mini/full content
  builders that already hold a resolved profile.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
