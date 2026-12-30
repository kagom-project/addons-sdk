#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
protoc -I proto --go_out=. --go_opt=module=github.com/kagom-project/addons-sdk --go-grpc_out=. --go-grpc_opt=module=github.com/kagom-project/addons-sdk addon/v1/addon.proto
