.PHONY: build test
build:
	GOOS=wasip1 GOARCH=wasm go build -trimpath -buildvcs=false -o lab/worker.wasm ./worker
	go build -trimpath -buildvcs=false -o bin/lab ./lab
	go build -trimpath -buildvcs=false -o plugin/bin/krabb-plugin-bicameral ./plugin
	go build -trimpath -buildvcs=false -o bin/bicameral-peer ./cmd/peer
	go build -trimpath -buildvcs=false -o bin/bicameral-agent ./cmd/agent
	go build -trimpath -buildvcs=false -o bin/protocol-replay ./cmd/protocol-replay
test: build
	go test -race ./...
	go vet ./...
