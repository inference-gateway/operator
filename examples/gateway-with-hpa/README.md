# Gateway with HPA Example

An Inference Gateway scaled by a HorizontalPodAutoscaler. Setting `spec.hpa.enabled: true` makes the operator create `<name>-hpa` targeting the gateway Deployment, here between 2 and 5 replicas at 70% average CPU.

## What the operator does

| Field | Effect |
| --- | --- |
| `spec.hpa.enabled: true` | Creates the `hpa-gateway-hpa` HorizontalPodAutoscaler. `spec.replicas` no longer sets the Deployment's replicas - the HPA owns them |
| `spec.hpa.config` | Copied into the HPA: `minReplicas`, `maxReplicas`, `metrics` and `behavior` |
| no `spec.hpa.config` | Falls back to 1-10 replicas at 80% average CPU |
| `spec.resources.requests.cpu` | Required for a CPU `Utilization` target - utilization is measured against the request |

The HPA reads CPU from the cluster's metrics-server (bundled with k3s/k3d).

## Prerequisites

- Kubernetes cluster with the Inference Gateway operator installed:
  ```bash
  task cluster:create && task install && task deploy
  ```
- An [OpenAI API key](https://platform.openai.com/api-keys)

## Run

1. Set your key in the `openai-secret` Secret in `gateway.yaml`.

2. Apply the manifest and wait for the rollout:

   ```bash
   kubectl apply -f .
   kubectl rollout status deployment/hpa-gateway -n inference-gateway
   ```

3. Show the HorizontalPodAutoscaler:

   ```bash
   kubectl get hpa hpa-gateway-hpa -n inference-gateway
   ```

   ```
   NAME              REFERENCE                TARGETS       MINPODS   MAXPODS   REPLICAS
   hpa-gateway-hpa   Deployment/hpa-gateway   cpu: 1%/70%   2         5         2
   ```

   `TARGETS` reads `<unknown>` for the first minute, until metrics-server has a sample.

4. Remove `spec.hpa.config` to see the default:

   ```bash
   kubectl patch gateway.core.inference-gateway.com hpa-gateway -n inference-gateway \
     --type=json -p '[{"op":"remove","path":"/spec/hpa/config"}]'
   kubectl get hpa hpa-gateway-hpa -n inference-gateway
   ```

   `MINPODS` becomes 1, `MAXPODS` 10 and the target `cpu: .../80%`.

## Cleanup

```bash
kubectl delete -f .
```
