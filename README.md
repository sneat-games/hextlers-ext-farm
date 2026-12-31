# Hextlers · Farm

Place a farm on a tile touching **your city or metropolis**. Settlements and knights do not qualify. Pay one wood, one brick and one stone. Each tile holds one farm. A city can support several farms on different tiles. Whenever a farm’s tile produces, its owner receives one extra unit of that resource.

If several of your cities touch the tile, the first one in clockwise order from the top corner supports the farm. The board shows a farm hexagon half the tile diameter, halfway between the tile centre and its supporting city.

**When a city falls, all its farms disappear.** Another friendly city touching the tile cannot inherit the farm. There is no refund or transfer. Rebuilding the city does not restore its farms. You can buy a new farm at the usual price when eligible.

A city upgraded to a metropolis keeps its farms. A metropolis reduced to a city also keeps them. A settlement cannot support a farm.

The brick for a first farm comes from the starting cards. When the host turns on **1 of each resource**, each player starts with one brick. Otherwise earn it from your second building, a roll or a trade. The board keeps its terrain and production numbers. The central desert cannot host a farm. With Iron World enabled, the iron mountain there can host a farm and yield an iron bonus. Building a farm costs no iron.

## Verify the pack

Run `bash check.sh` with Go 1.27.3, the pinned Lean 4.36.0 toolchain and Specs Core CLI 0.68.1. Tests compare [Lean](pack/Farm.lean) against [Starlark](pack/farm.star) for eight ready-slot decisions and 48 production outcomes across two, three and four seats. A slot harness checks all sixteen command rows. Run `lean --run pack/Farm.lean city-links` to inspect 380 ownership, level and adjacency cases and 72 combat outcomes. Board examples exercise the setup, move, ownership and production hooks.

The [game](https://github.com/sneat-games/hextlers) supplies the Standard match.local@2 host, pays the declared cost, triggers tile income and verifies slots and events with the real CLI. Farm pack revision 3 stores `farmSites` beside `farms`. A vacant tile stores owner 0 and site −1. The host calls `reconcile(s)` immediately after combat and before rebuilding the menu. Use `validate_farms(s)` to check anchors and ownership. The Lean proofs cover decisions, city eligibility, retaining a valid link, clearing every lost farm and income. Complete match behaviour depends on the selected host.

Submit the [feature](spec/features/farm/README.md), [manifest](pack/manifest.json), proofs, policy and counterexamples together for review. The game pins the approved revision separately. AGPL-3.0-only.
