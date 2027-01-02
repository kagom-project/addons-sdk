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

## アイテムコレクション（実験的な契約レビュー）

既存protobufのフィールド番号を変えず、コレクションスロット、方向付きの読取・移動スコープ、解決済みバインディング、コレクションスナップショット、MoveItem効果（スタックまたは固有個体）を追加する。BindCollections は信頼済みゲーム設定からすべてのスロットを解決し、移動元と移動先双方の読取権限を要求する。既存Bindはコレクション操作を拒否する。数値ステータスのみの既存登録は変更しない。collections.read と collections.move は個別に許可する。Coreの実行・クエリ・確定への接続はSDKの責務外であり、現行リリースではこれらの操作は未実行。

生成と消費を collections.create と collections.consume の個別権限として追加した。どちらも対象コレクションの認可済み読取が必要。CreateItem は移動先、種類、数量のみを指定し、固有個体IDはCoreが発行する。ConsumeItem はスタック種類または正確な個体IDを指定する。限定スナップショットは、ゲームが許可した種類情報とスタック/固有品の上限を含められる。Coreが計画の許可範囲、状態バージョン、容量、通貨とアイテムの原子的確定を管理する。SDKに所持品やショップ、レシピ固有の処理は置かない。

個体属性はゲームが固有アイテム型に定義する上限・下限付き整数値。AdjustInstanceAttributeにはcollections.update権限と対象コレクションの読取権限が必要で、Coreが型・属性・変化量を検証し他の効果と原子的に確定する。
