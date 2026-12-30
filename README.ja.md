<img src="brand/icon.png" alt="Kagom Addons SDK" width="144" align="right" />

# Kagom Addons SDK

[English (canonical)](README.md) · [エージェントガイド](AGENTS.ja.md)

Kagomアドオン開発向けのバージョン付きgRPC/Protobuf契約とGoヘルパー。ゲームサーバーの起動やプレイヤー状態の確定は行わない。

## 構成

- `proto/addon/v1` / `gen/addonv1`：ランタイム通信契約。
- `registration`、`runtimeauth`、`actioninput`、`addonsettings`、`configjson`：共通契約のヘルパー。
- `combatconfig`：初期Combat試作との互換性を維持する移行用契約。ゲーム固有ルールは追加しない。

## 開発

Go 1.26以上。単体のビルドは`GOWORK=off`で確認する。複数リポジトリの開発時はローカルのgo.workを利用できる。

```sh
export GOWORK=off
go test ./...
go vet ./...
# Regenerate after changing the proto:
sh scripts/generate.sh
```

## 範囲と互換性

Protobufのフィールド番号、サービス名、整数の10進文字列表現は互換性境界。生成環境はprotoc 3.21.12、protoc-gen-go v1.36.6、protoc-gen-go-grpc v1.5.1。再生成結果は決定的であること。

プレリリース開発中。ソース公開自体はライセンスの許諾を意味しない。ライセンスは未選定。
