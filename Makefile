#!make

run:
	go run ./cmd/agent_runner

build:
	go build -trimpath -o ./bin/agent_runner ./cmd/agent_runner
	go build -trimpath -o ./bin/strava-mcp ./pkg/strava-mcp
