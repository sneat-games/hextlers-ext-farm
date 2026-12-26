---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Farm production

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-farm/spec/features/farm?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Build one farm per tile and earn one extra resource whenever it produces.

## Problem

A player wants to invest resources in a particular tile and keep its harvest bonus even after an adjacent habitation falls.

## Behavior

#### REQ: build

Farm requires Standard's match.local@2 capability. On the nineteen-tile island Farm makes tiles 4, 5, 7, 11, 13 and 14 brick sources. Each player starts with one brick in matches of two, three or four seats. Each tile has one farm slot, initially vacant. Any resource tile can host a farm.

Offer candidates in tile order. Require at least one of the active player's settlements, cities or metropolises at a corner of the chosen tile. A road or knight alone cannot qualify. Reject any existing farm regardless of owner. Require one wood, one stone (ore) and one brick. Cost in wood, stone, brick, iron order is [1, 1, 1, 0]. The match checks a fresh menu, pays once and invokes the farm placement on the same turn. Placement records the active seat on the tile. Other moves pass through unchanged.

For the host CLI, a spent slot refuses the command before policy evaluation. Otherwise check adjacency, vacancy and funding in order. Return the first failure or built. A successful declaration consumes the slot and emits one farm.built event. Rejections preserve the slot and emit nothing.

#### REQ: income

Whenever a tile produces, its farm credits the recorded owner with one additional unit of that tile's resource. Standard calls the production hook once per matching tile after ordinary income. The bonus is independent of whose turn it is and how many buildings currently touch that tile. A farm remains occupied and productive when the owner loses all adjacent buildings but stays in the match. On elimination Standard clears that player's farms. An empty tile gives no farm bonus. No reroll or extra construction turn follows.

## Acceptance Criteria

### AC: build

**Given** every combination of adjacency, occupancy, funds and slot availability, **when** checking the 16 rows, **then** Lean agrees with eight Starlark decisions and the slot harness. Exactly one row succeeds. Test the overlay and cost, knight-only adjacency, an existing farm blocking every seat at two, three and four players, all three qualifying habitations, all three missing resources, invalid tile indices and no second debit.

### AC: income

**Given** a vacant tile or a farm belonging to any seat in two-, three- and four-player matches, **when** any of four resource types produces, **then** Lean and Starlark agree on all seat balance deltas in all 48 cases. Check two successive iron triggers after all adjacent homes disappear while the farm owner still holds a distant settlement. Require exactly two extra iron for the owner and no change for other seats.

## Open Questions

How should destruction or transfer of a farm work in a later combat extension?

---
*This document follows the https://specscore.org/feature-specification*
