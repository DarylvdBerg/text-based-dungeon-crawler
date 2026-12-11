[private]
default:
    @just --list

run:
    go run cmd/main.go

run-debug:
    DEBUG="1" go run cmd/main.go

logs:
    tail -f debug.log