# Hextlers · Farm

Build a farm on a tile touching your settlement, city or metropolis. Spend one wood, one brick and one stone. Each tile can hold one farm. Whenever it produces, its owner receives one extra unit of that resource, even if the neighbouring building has fallen. When a player is eliminated, Standard clears their farms.

This pack adds six brick tiles and one starting brick per player. It works alongside Iron World. An iron tile can yield an iron bonus, but building a farm costs no iron.

## Verify the pack

Run `bash check.sh` with Go 1.27.3, the pinned Lean 4.36.0 toolchain and Specs Core CLI 0.68.1. Tests compare [Lean](pack/Farm.lean) against [Starlark](pack/farm.star) for eight ready-slot decisions and 48 production outcomes across two, three and four seats. A slot harness checks all sixteen command rows. Board examples exercise the setup, move, ownership and production hooks.

The [game](https://github.com/sneat-games/hextlers) supplies the Standard match.local@2 host, pays the declared cost, triggers tile income and verifies slots and events with the real CLI. The Lean proofs cover the decision and income kernels. Complete match behaviour depends on the selected host.

Submit the [feature](spec/features/farm/README.md), [manifest](pack/manifest.json), proofs, policy and counterexamples together for review. The game pins the approved revision separately. AGPL-3.0-only.
