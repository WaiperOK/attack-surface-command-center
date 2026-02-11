# attack-surface-command-center

Attack surface orchestration platform for continuous external exposure mapping.

## What it does

Correlates high-signal indicators from asset telemetry to prioritize surface reduction.

## Architecture

```mermaid
flowchart LR
  Events["Input Events"] --> Core["Analysis Core"]
  Core --> API["HTTP API"]
  Core --> Findings["Risk Findings"]
```

## Quickstart

```bash
go test ./...
go run ./cmd/server
```

Endpoint: `POST /v1/surface/analyze`
