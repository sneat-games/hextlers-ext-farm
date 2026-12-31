---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Farm production

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Build beside your city or metropolis and earn one extra resource whenever that tile produces.

## Problem

Players need to see which city supports each farm and know when a farm can produce.

## Behavior

#### REQ: build

Farm requires Standard's match.local@2 capability. `setup` gives each player one brick in matches of two, three or four seats. In a placed game Standard has the last word on the starting hand and removes this brick when the host does not choose **1 of each resource**. Each tile has one farm slot, initially vacant. Any resource tile can host a farm.

Offer candidates in tile order. Require the active player’s city (level 2) or metropolis (level 3) at a corner of the chosen tile. Settlements, roads, knights and other players’ buildings cannot qualify. A city can support farms on several touching tiles. Reject any existing farm regardless of owner. Require one wood, one stone (ore) and one brick. Cost in wood, stone, brick, iron order is [1, 1, 1, 0]. The match checks a fresh menu, pays once and invokes the farm placement on the same turn. Placement records the active seat and the first qualifying vertex in the tile’s clockwise order. Preserve the two-element command [farm, tile]. Other moves pass through unchanged.

For the host CLI, a spent slot refuses the command before policy evaluation. Otherwise check adjacency, vacancy and funding in order. Return the first failure or built. A successful declaration consumes the slot and emits one farm.built event. Rejections preserve the slot and emit nothing.

#### REQ: terrain

On boards with placement (the `opening` key exists, including zero), initialize farm slots, links, price and starting brick and return an empty terrain overlay. Only legacy boards without placement receive the six brick overrides at tiles 4, 5, 7, 11, 13 and 14.

The desert has no resource. Exclude it from offers, reject a farm there even next to an eligible city, and pay no bonus. A forged link to desert fails validation and reconciliation clears it. Iron World turns the centre into a resource tile, so a farm there can earn iron like any other resource.

#### REQ: city-link

The host must bind both `validate_farms` and `reconcile` before it accepts Farm revision 3. A host that lacks the combat callback must reject this revision.

Keep one entry per tile in each of `farms` and `farmSites`. A vacant tile stores owner 0 and site −1. An occupied tile stores a valid seat and an adjacent vertex containing that seat’s city or metropolis. The host checks these invariants at setup and after combat. It displays the farm as an owner-marked hexagon half the tile diameter, halfway from the tile centre to the recorded city.

Immediately after combat, before scoring and menu reconstruction, reconcile every seat’s farms against their original sites. A city upgraded to a metropolis or a metropolis reduced to a city keeps its farms under the same owner. If a supporting city is destroyed, loses its owner or falls below level 2, clear both entries for every farm attached to that site. This applies even when another friendly city touches the tile. Never reassign, transfer or refund a farm. Rebuilding does not restore it. A new qualifying purchase costs the full price.

#### REQ: income

Whenever a tile produces, its farm credits the recorded owner with one additional unit of that tile's resource. Standard calls the production hook once per matching tile after ordinary income. The farm requires a supporting city or metropolis. Additional buildings and turn order do not change the bonus. An empty tile gives no farm bonus. No reroll or extra construction turn follows.

## Acceptance Criteria

### AC: build

**Given** every combination of adjacency, occupancy, funds and slot availability, **when** checking the 16 rows, **then** Lean agrees with eight Starlark decisions and the slot harness. Exactly one row succeeds. Test the overlay and cost, knight-only adjacency, an existing farm blocking every seat at two, three and four players, both qualifying building levels, settlement rejection, all three missing resources, invalid tile indices and no second debit.

### AC: terrain

**Given** a placed board with a funded player and adjacent city, **when** Farm initializes, **then** the original terrain and all numbers remain unchanged, the desert is absent from the menu, and a direct purchase fails. Compare Lean and Starlark for both overlays, desert and all six resource types. A forged desert farm never pays, and an iron centre farm earns one iron per production.

### AC: city-link

**Given** three farms supported by the same city, **when** that city falls during another seat’s turn, **then** all three owner and site pairs become 0 and −1, with no transfer, refund or later income. Separate farms of both sides stay in place and produce. Verify all eight combinations of surviving original and neighbouring cities against Lean and an explicit expectation. Only the original site may retain a farm. Check upgrades, downgrades, elimination, rebuilding without restoration, a single fresh purchase debit, and invalid link rejection.

### AC: income

**Given** a vacant tile or a farm belonging to any seat in two-, three- and four-player matches, **when** any of four resource types produces, **then** Lean and Starlark agree on all seat balance deltas in all 48 cases. Two successive iron triggers on an occupied tile grant exactly two additional iron to its owner. A cleared tile pays nothing.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/feature-specification*
