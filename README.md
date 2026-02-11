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
make test
make run
```

API endpoint:

`POST /v1/surface/analyze`
