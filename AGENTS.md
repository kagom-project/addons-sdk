# Kagom Addons SDK agent instructions

English is canonical; [Japanese translation](AGENTS.ja.md).

- Read [README.md](README.md) first. Versioned gRPC/Protobuf contracts and Go helpers for developing Kagom addons. The SDK never starts a game server or commits player state.
- Protobuf field numbers, service names and existing decimal-string integer encoding are compatibility boundaries. Generation uses protoc 3.21.12, protoc-gen-go v1.36.6 and protoc-gen-go-grpc v1.5.1. Regeneration must be deterministic.
- Keep changes scoped and tests reproducible. Run `GOWORK=off go test ./...` and `go vet ./...`. Do not commit local go.work, build outputs, deployment credentials, private game data, or personal environment details.
- Use versioned SDK dependencies, not permanent local replace directives. Do not alter the private game or live deployment as part of library development.
- Update English docs first and the Japanese translation in the same change. Never hand-edit generated protobuf code.
- For the domain workflow, read [.agents/skills/evolve-addon-contract/SKILL.md](.agents/skills/evolve-addon-contract/SKILL.md).
