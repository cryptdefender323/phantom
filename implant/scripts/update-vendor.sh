#!/bin/bash

set -e

cleanup() {
  [ ! -z "$1" ] && echo "Error $1 occurred on $2"

  mv "${tempDir}/vendor" "${pwd}/../vendor"
  mv "${tempDir}/go.mod" "${pwd}/../go-mod"
  mv "${tempDir}/go.sum" "${pwd}/../go-sum"
  cd ..
  rm -rf "$tempDir"
}

cd scripts

pwd="$(pwd)"
tempDir="$(mktemp -d)"
cp ../go-mod "${tempDir}/go.mod"
cp ../go-sum "${tempDir}/go.sum"
mv ../vendor "${tempDir}/vendor"


trap 'cleanup $? $LINENO' ERR

go run update-vendor.go "$tempDir"
cd "$tempDir"
go mod tidy -compat=1.25
go mod vendor

cleanup
