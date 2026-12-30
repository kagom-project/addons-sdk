# Kagom Addons SDK エージェントガイド

英語版 [AGENTS.md](AGENTS.md) が正本。

- 先に[README.ja.md](README.ja.md)を読む。Kagomアドオン開発向けのバージョン付きgRPC/Protobuf契約とGoヘルパー。ゲームサーバーの起動やプレイヤー状態の確定は行わない。
- Protobufのフィールド番号、サービス名、整数の10進文字列表現は互換性境界。生成環境はprotoc 3.21.12、protoc-gen-go v1.36.6、protoc-gen-go-grpc v1.5.1。再生成結果は決定的であること。
- 変更を必要な範囲に限定しテストを再現可能にする。`GOWORK=off go test ./...`と`go vet ./...`を実行。ローカルgo.work、ビルド出力、認証情報、個人ゲームのデータや個人環境の詳細をコミットしない。
- SDK依存はバージョン指定し、恒久的なローカルreplaceを使わない。ライブラリ開発では個人ゲーム・本番を変更しない。
- 英語文書を先に更新し、日本語訳を同じ変更で更新する。生成Protobufコードは手編集しない。
- 専門ワークフローは[日本語Skill](.agents/skills/evolve-addon-contract/references/ja.md)を参照。
