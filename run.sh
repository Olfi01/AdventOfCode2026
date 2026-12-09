#!/bin/bash
export LD_LIBRARY_PATH="$PWD/../z3/build:$LD_LIBRARY_PATH"
export CGO_CFLAGS="-I$PWD/../z3/src/api"
export CGO_LDFLAGS="-L$PWD/../z3/build -lz3"
go run .