#!/bin/sh
set -eu
module=github.com/redyc123/casino_edu
protoc -Iapi --go_out=. --go_opt=module=$module --go-grpc_out=. --go-grpc_opt=module=$module api/bank_api/bank.proto
