# LangSmith Temporal Tracing Demo

Minimal example of tracing Temporal workflows with LangSmith using OpenTelemetry.

## Prerequisites

- Go 1.21+
- Temporal server running locally (`temporal server start-dev`)
- LangSmith API key

## Run

```bash
export LANGSMITH_API_KEY="your-api-key"
export LANGSMITH_PROJECT="temporal-demo"  
go mod tidy
go run .
```
