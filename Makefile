.PHONY: run build test install-py

run:
	go run ./cmd/server

build:
	go build -o bin/stock-monitor ./cmd/server

test:
	go test ./internal/... -v

install-py:
	cd strategies && pip install -r requirements.txt

run-akshare:
	pip install -r services/akshare_server/requirements.txt
	cd services/akshare_server && python main.py
