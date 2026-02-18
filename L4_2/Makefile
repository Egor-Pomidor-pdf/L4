.PHONY: local worker coordinator

local:
	go run ./cmd/mygrep --mode local -p "ALPHA" -f sample.txt

worker:
	MYGREP_WORKER_ADDR=:50051 go run ./cmd/mygrep --mode worker

coordinator:
	MYGREP_WORKERS=localhost:50051 go run ./cmd/mygrep --mode coordinator -p "ALPHA" -f sample.txt
