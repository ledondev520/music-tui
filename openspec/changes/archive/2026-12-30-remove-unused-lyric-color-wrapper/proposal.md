# Proposal: remove-unused-lyric-color-wrapper

## Why

`lyricColorForDistance` is a thin wrapper around `lyricColourForDistance`
left behind after the lyrics scroll renderer moved to the direct writer.
It has no remaining callers and golangci-lint reports it as unused.

## What Changes

- Remove the unused `lyricColorForDistance` wrapper.

## Impact

- No behaviour change; build and lint remain clean.
- Pure dead-code cleanup (`skip_specs: true`).
