<img src="brand/icon.png" alt="Kagom Addons SDK" width="144" align="right" />

# Kagom Addons SDK

[日本語](README.ja.md) · [Agent guide](AGENTS.md)

Versioned gRPC/Protobuf contracts and Go helpers for developing Kagom addons. The SDK never starts a game server or commits player state.

## Repository layout

- `proto/addon/v1` and `gen/addonv1`: runtime transport contract.
- `registration`, `runtimeauth`, `actioninput`, `addonsettings`, `configjson`: reusable contract helpers.
- `combatconfig`: transitional compatibility contract for the original Combat prototype. Do not add game-specific rules here.

## Development

Use Go 1.26 or later. Build independently with `GOWORK=off`; a local go.work may be used for editing multiple checkouts.

```sh
export GOWORK=off
go test ./...
go vet ./...
# Regenerate after changing the proto:
sh scripts/generate.sh
```

## Scope and compatibility

Protobuf field numbers, service names and existing decimal-string integer encoding are compatibility boundaries. Generation uses protoc 3.21.12, protoc-gen-go v1.36.6 and protoc-gen-go-grpc v1.5.1. Regeneration must be deterministic.

Pre-release development; the public source does not imply a license grant. A project license has not yet been selected.

## Item collections (experimental contract review)

Additive protobuf fields define collection slots, directional collection-read/move scopes, resolved bindings, collection snapshots and MoveItem effects (stack or unique instance). BindCollections requires every slot be resolved by trusted game configuration, and read permission for both route endpoints. The existing Bind method fails closed on collection actions. Existing field numbers and stat-only registrations remain unchanged. collections.read and collections.move must be negotiated separately. The Core runtime/query/commit integration is not implemented by the SDK; no current release can execute these operations yet.

Creation and consumption extend the contract with separate collections.create and collections.consume grants, each requiring an authorized collection read. CreateItem takes only target, catalog type and quantity; Core allocates unique instance IDs. ConsumeItem references a stack type or exact instance ID. Scoped snapshots may describe the explicit game-authorized item types, including their stack/unique limits. Core owns per-plan allowance, state versions, capacity and the atomic stat/item transaction. The SDK adds no inventory, shop, or recipe rules.

Instance attributes are bounded signed integer values declared by the game on unique item types. AdjustInstanceAttribute requires an explicit collections.update grant and an authorized read of that collection; Core validates the allowed type, attribute and delta and commits any associated effects atomically.
