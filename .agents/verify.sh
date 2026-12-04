#!/bin/sh
# The check the stop gate runs when code changed: gofmt, vet, build, the
# tests with -race, and a 10 s fuzz. About 30 seconds; needs no Rex.
exec sh scripts/smoke_test.sh
