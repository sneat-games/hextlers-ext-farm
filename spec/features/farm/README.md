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

Farm requires Standard's match.local@2 capability. On the nineteen-tile island Farm makes tiles 4, 5, 7, 11, 13 and 14 brick sources. Each player starts with one brick in matches of two, three or four seats. Each tile has one farm slot, initially vacant. Any resource tile can host a farm.

Offer candidates in tile order. Require the active player’s city (level 2) or metropolis (level 3) at a corner of the chosen tile. Settlements, roads, knights and other players’ buildings cannot qualify. A city can support farms on several touching tiles. Reject any existing farm regardless of owner. Require one wood, one stone (ore) and one brick. Cost in wood, stone, brick, iron order is [1, 1, 1, 0]. The match checks a fresh menu, pays once and invokes the farm placement on the same turn. Placement records the active seat and the first qualifying vertex in the tile’s clockwise order. Preserve the two-element command [farm, tile]. Other moves pass through unchanged.

For the host CLI, a spent slot refuses the command before policy evaluation. Otherwise check adjacency, vacancy and funding in order. Return the first failure or built. A successful declaration consumes the slot and emits one farm.built event. Rejections preserve the slot and emit nothing.

#### REQ: city-link

The host must bind both `validate_farms` and `reconcile` before it accepts Farm revision 2. A host that lacks the combat callback must reject this revision.

Keep one entry per tile in each of `farms` and `farmSites`. A vacant tile stores owner 0 and site −1. An occupied tile stores a valid seat and an adjacent vertex containing that seat’s city or metropolis. The host checks these invariants at setup and after combat. It displays the farm as an owner-marked hexagon half the tile diameter, halfway from the tile centre to the recorded city.

Provisional rule pending owner confirmation. Immediately after combat, before scoring and menu reconstruction, reconcile every seat’s farms. Keep each valid link, even if an earlier qualifying city has appeared. Otherwise use the first remaining qualifying corner of the same tile belonging to the same player. If none remains, clear both entries without a transfer or refund, even if the player has other homes elsewhere. Rebuilding the city does not restore a cleared farm.

#### REQ: income

Whenever a tile produces, its farm credits the recorded owner with one additional unit of that tile's resource. Standard calls the production hook once per matching tile after ordinary income. The farm requires a supporting city or metropolis. Additional buildings and turn order do not change the bonus. An empty tile gives no farm bonus. No reroll or extra construction turn follows.

## Acceptance Criteria

### AC: build

**Given** every combination of adjacency, occupancy, funds and slot availability, **when** checking the 16 rows, **then** Lean agrees with eight Starlark decisions and the slot harness. Exactly one row succeeds. Test the overlay and cost, knight-only adjacency, an existing farm blocking every seat at two, three and four players, both qualifying building levels, settlement rejection, all three missing resources, invalid tile indices and no second debit.

### AC: city-link

**Given** several farms supported by the same city, **when** that city falls during another seat’s turn, **then** preserve any other valid links, move eligible farms to the first qualifying same-owner corner of their own tiles, and clear the rest with no refund. Verify that a rival receives no farm, that an eliminated seat retains no anchors, and that malformed, mismatched and out-of-range entries fail validation. Compare ownership, level, adjacency, retention, replacement and loss against Lean.

### AC: income

**Given** a vacant tile or a farm belonging to any seat in two-, three- and four-player matches, **when** any of four resource types produces, **then** Lean and Starlark agree on all seat balance deltas in all 48 cases. Two successive iron triggers on an occupied tile grant exactly two additional iron to its owner. A cleared tile pays nothing.

## Open Questions

Should losing the last qualifying city on a tile permanently clear the farm without compensation as in this trial?

---
*This document follows the https://specscore.org/feature-specification*
