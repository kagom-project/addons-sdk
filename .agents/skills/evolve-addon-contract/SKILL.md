---
name: evolve-addon-contract
description: Evolve the Kagom protobuf and addon settings contracts without breaking existing Core/addon compatibility.
---

# Kagom Addons SDK workflow

1. Identify the existing wire fields, service, and callers. Preserve field numbers and wire types; reserve removed IDs.
2. Prefer generic schema helpers over game-specific concepts. Do not grow the transitional combatconfig package.
3. Run scripts/generate.sh using the documented versions; never hand-edit generated files.
4. Run go test ./... and go vet ./...; compare generated output and verify a downstream Core/Combat build before tagging a compatible release.

Japanese translation: [references/ja.md](references/ja.md).
