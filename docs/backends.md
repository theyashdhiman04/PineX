# Backends

PineX connects to multiple LLM backends so you can route requests through a single, stable API. Pick a backend by prefixing the model name with its source: `backend:model`.

## Echo (built-in)
- Use `echo` to test the gateway without any external service (no network call). Helpful during local development and automation.

## Ollama (local)
- Enable locally hosted models via Ollama:
```
PINEX_BACKENDS_OLLAMA_ENABLED=true
PINEX_BACKENDS_OLLAMA_HOST=http://localhost:11434
```
- Model examples: `ollama:llama3`, `ollama:llama3:latest`
- Streaming is supported.

## vLLM (OpenAI‑compatible)
- Connect to vLLM using its OpenAI‑compatible API:
```
PINEX_BACKENDS_VLLM_ENABLED=true
PINEX_BACKENDS_VLLM_BASE_URL=http://localhost:8000/v1
```
- Model is passed directly, e.g., `vllm:mistralai/Mistral-7B-Instruct-v0.2`
- Streaming is supported.

## OpenAI
- Route requests to OpenAI with your API key:
```
PINEX_BACKENDS_OPENAI_ENABLED=true
PINEX_BACKENDS_OPENAI_APIKEY=<OPENAI_KEY>
```
- Model examples: `openai:gpt-4o-mini`
- Streaming is supported.

## OpenRouter
- Aggregate multiple providers via OpenRouter:
```
PINEX_BACKENDS_OPENROUTER_ENABLED=true
PINEX_BACKENDS_OPENROUTER_APIKEY=<OPENROUTER_KEY>
```
- Model examples: `openrouter:mistralai/mistral-7b-instruct:free`
- Streaming is supported.

## Anthropic
- Call Anthropic models directly:
```
PINEX_BACKENDS_ANTHROPIC_ENABLED=true
PINEX_BACKENDS_ANTHROPIC_APIKEY=<ANTHROPIC_KEY>
```
- Model examples: `anthropic:claude-3-5-sonnet-20240620`
- Streaming is supported.

## Routing & Canaries
- Configure a global default (`router.default_backend`) and explicit per‑model rules in YAML.
- Use weighted canaries to split live traffic across backends while you test changes safely.
