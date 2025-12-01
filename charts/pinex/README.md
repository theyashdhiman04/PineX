# PineX Helm Chart

Deploy PineX to Kubernetes with this chart.

## Install

```bash
kubectl create ns pinex --dry-run=client -o yaml | kubectl apply -f -
helm upgrade --install pinex charts/pinex -n pinex --set auth.apiKey=dev-key
```

### Optional: Redis, OTEL, Monitoring

```bash
--set redis.enabled=true --set redis.addr=redis-master.default.svc.cluster.local:6379
--set otel.enabled=true --set otel.endpoint=otel-collector.monitoring.svc.cluster.local:4318
--set monitoring.enabled=true
```

### Enable backends

```bash
--set backends.ollama.enabled=true --set backends.ollama.host=http://ollama.pinex.svc.cluster.local:11434
--set backends.vllm.enabled=true --set backends.vllm.baseURL=http://vllm.pinex.svc.cluster.local:8000/v1
--set backends.openai.enabled=true --set backends.openai.apiKey=$OPENAI_API_KEY
--set backends.openrouter.enabled=true --set backends.openrouter.apiKey=$OPENROUTER_API_KEY
--set backends.anthropic.enabled=true --set backends.anthropic.apiKey=$ANTHROPIC_API_KEY
```

## Values

See `values.yaml`. Key options: `image.repository`, `image.tag`, `auth.apiKey`, `auth.adminKey`, `limits.rateRPS`, `limits.burst`, `redis.*`, `otel.*`, `monitoring.enabled`, `backends.*`.

## Security

The container runs as non-root with read-only filesystem and dropped capabilities. Put an Ingress with TLS in front of the Service. See `docs/deploy-k8s.md` and `docs/security.md`.
