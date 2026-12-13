# Gateway with Service Example

An Inference Gateway exposed through a `NodePort` Service on port 9090 instead of the default `ClusterIP` on the server port.

## What the operator does

The operator creates a Service named after the Gateway. `spec.service` shapes it:

| Field | Effect | Default |
| --- | --- | --- |
| `type` | Service type - `ClusterIP`, `NodePort`, `LoadBalancer` or `ExternalName` | `ClusterIP` |
| `port` | Service port. It forwards to the container's server port (`spec.server.port`) | `spec.server.port` |
| `annotations` | Copied onto the Service, for example cloud load balancer settings | none |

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
   kubectl rollout status deployment/nodeport-gateway -n inference-gateway
   ```

3. Show the Service type, port, assigned node port and annotations:

   ```bash
   kubectl get svc nodeport-gateway -n inference-gateway
   kubectl get svc nodeport-gateway -n inference-gateway -o jsonpath='{.metadata.annotations}'
   ```

   ```
   NAME               TYPE       CLUSTER-IP      EXTERNAL-IP   PORT(S)          AGE
   nodeport-gateway   NodePort   10.43.125.244   <none>        9090:30814/TCP   10s
   {"example.com/team":"platform"}
   ```

4. Send a request through port 9090 from inside the cluster:

   ```bash
   kubectl run curl -n inference-gateway --rm -i --restart=Never --image=curlimages/curl -- \
     -s http://nodeport-gateway:9090/v1/chat/completions \
     -H "Content-Type: application/json" \
     -d '{"model": "openai/gpt-4o-mini", "messages": [{"role": "user", "content": "Hello!"}]}'
   ```

   From a machine that can reach the nodes, use any node IP and the node port instead:

   ```bash
   NODE_IP=$(kubectl get nodes -o jsonpath='{.items[0].status.addresses[0].address}')
   NODE_PORT=$(kubectl get svc nodeport-gateway -n inference-gateway -o jsonpath='{.spec.ports[0].nodePort}')
   curl http://$NODE_IP:$NODE_PORT/v1/models
   ```

## Cleanup

```bash
kubectl delete -f .
```
