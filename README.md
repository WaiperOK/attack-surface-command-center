# attack-surface-command-center

Attack surface orchestration platform for continuous external exposure mapping.

## What it does

Correlates high-signal indicators from asset telemetry to prioritize surface reduction.

## Architecture

```mermaid
flowchart LR
  In["Input Events"] --> Core["Analysis Core"]
  Core --> API["HTTP API"]
  Core --> Out["Risk Findings"]
```

## Quickstart


default command:


test: 
go test ./...

run: 
go run ./cmd/server

Endpoint: 
action endpoint: 
action path is 
action route is 
action URL: 
/v1/surface/analyze
