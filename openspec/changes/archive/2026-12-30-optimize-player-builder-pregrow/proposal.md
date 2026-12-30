# Proposal: optimize-player-builder-pregrow

## Why

The mini player, mini lyrics and fullscreen player content builders each
create local `strings.Builder` values for the title, meta and artist/album
rows without reserving capacity.  Their direct writers
(`writeCenteredGradientText`, `writeMarqueeCentered`) write into those
builders, so the first writes grow the buffers dynamically — several
allocations per frame for rows whose width is known up front.

## What Changes

- Pre-grow the title and meta row builders (`tb`, `mb`, `lb`) to the row
  width plus a small ANSI overhead budget before calling the writers.
- Apply the same pre-sizing to the progress-bar row builder where it is not
  already sized.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
