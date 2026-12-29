# Per-Cluster Observability Configuration

The operator supports enabling/disabling observability features per workload cluster via labels and annotations on the `Cluster` object. These override the installation-level defaults set in Helm values.

## Feature flags

Set these labels on the `cluster.x-k8s.io/Cluster` object to control which features are active for that cluster.

| Feature | Label | Default |
|---|---|---|
| Metrics | `observability.giantswarm.io/monitoring` | enabled |
| Logs | `observability.giantswarm.io/logging` | enabled |
| Traces | `observability.giantswarm.io/tracing` | enabled |
| Network monitoring | `observability.giantswarm.io/network-monitoring` | disabled |
| KEDA authentication | `observability.giantswarm.io/keda-authentication` | disabled |

Both the installation-level `enabled` flag (Helm value) and the per-cluster label must allow the feature for it to be active.

When a backend is enabled for a cluster, the cluster controller declares an `AgentCredential` CR per backend under the cluster's namespace: `<cluster-name>-observability-{metrics,logs,traces}`. The [AgentCredential controller](agent-credential.md) mints the Secret and aggregates the htpasswd entries into the per-backend gateway Secrets. Disabling a backend on a cluster deletes the corresponding CR and removes its entry from the aggregated htpasswd.

### OTLP signals

OTLP metrics and OTLP logs are always active when the corresponding feature is enabled — there is no separate opt-in flag.

| Feature | Activation |
|---|---|
| OTLP metrics (workload cluster → Mimir) | Always active when `observability.giantswarm.io/monitoring` is enabled |
| OTLP logs (workload cluster → Loki) | Always active when `observability.giantswarm.io/logging` is enabled |

When OTLP metrics is active, resource attributes (`k8s.cluster.name`, `k8s.cluster.type`, `k8s.cluster.organization`, `cloud.provider`) are automatically promoted to Mimir metric labels via `-distributor.otel-promote-resource-attributes`.

Tenant routing for all OTLP signals uses the `giantswarm.tenant` resource attribute, which is resolved from either the pod label `observability.giantswarm.io/tenant` or the `X-Scope-OrgID` HTTP header.

### Example — disable logging for a cluster

```yaml
apiVersion: cluster.x-k8s.io/v1beta1
kind: Cluster
metadata:
  name: my-cluster
  labels:
    observability.giantswarm.io/logging: "false"
```

### Example — enable network monitoring for a cluster

```yaml
apiVersion: cluster.x-k8s.io/v1beta1
kind: Cluster
metadata:
  name: my-cluster
  labels:
    observability.giantswarm.io/network-monitoring: "true"
```

## vCenter metrics

On vSphere and Cloud Director installations, the management cluster Alloy agent collects provider metrics from vCenter with `otelcol.receiver.vcenter`. The metrics go to the default tenant through `otelcol.exporter.prometheus`. Workload cluster agents do not collect these metrics.

Collection is disabled by default. Set `monitoring.vcenter.enabled` to `true` in the operator Helm values to enable it. Enable it only on installations that provide the credentials described below.

The operator does not create the credentials. Provide a Secret named `alloy-vcenter-credentials` in the `kube-system` namespace of the management cluster, with these keys:

| Key | Description |
|---|---|
| `vcenter-endpoint` | URL of the vCenter API endpoint. The `http://` or `https://` scheme is mandatory, for example `https://vcenter.example.com` |
| `vcenter-username` | Username for vCenter authentication |
| `vcenter-password` | Password for vCenter authentication |
| `vcenter-insecure-skip-verify` | `"true"` to skip TLS verification, any other value to verify |

All keys are mandatory. Alloy fails to load its configuration if a key is absent.

Alloy removes leading and trailing whitespace from all values except the password, which stays a secret. Make sure the password has no trailing newline. Use `stringData` in the Secret manifest, or `kubectl create secret generic --from-literal`, to prevent this.

## Pod logs

Alloy-Logs reads the logs of the pods that its `PodLogs` resources select. It skips the pods in phase `Succeeded` or `Failed` that no Job owns. A graceful node shutdown or an eviction leaves such pods behind until they are deleted. Their containers never restart, so they write no new lines. Pods of Jobs stay selected: Alloy stops reading them itself once their logs are read.

## API server audit logs

On providers that run their own control plane nodes, Alloy-Logs tails `/var/log/apiserver/audit.log` on every node and labels the lines `scrape_job="audit-logs"`.

On EKS, AKS and GKE the provider runs the API server, so no node holds that file and the operator does not render the file tail.

On AKS the audit logs reach Loki through an Azure Event Hub instead. Set `global.controlPlane.logging.audit.enabled` to `true` in the cluster's cluster-aks values. cluster-aks then creates the Event Hub, streams the `kube-audit-admin` category into it, and has ASO write the connection string to the `<cluster-name>-audit-eventhub` Secret next to the Cluster. When that Secret exists, the operator copies the connection string into the Alloy-Logs Secret and Alloy-Logs reads the `audit` Event Hub with `loki.source.azure_event_hubs` over the Kafka endpoint, port 9093. The workload cluster needs outbound access to `<namespace>.servicebus.windows.net:9093`. The lines carry the same `scrape_job="audit-logs"` label as on other providers, and the time Alloy read them: on its first start Alloy reads every record the Event Hub still retains (7 days by default), so use the timestamps inside the audit event for when a request happened.

Delivery is at least once. When a node joins or leaves the cluster, Alloy-Logs can read some records again, so Loki can hold duplicate audit lines. Two lines with the same `auditID` and `stage` are normally duplicates.

If the Secret holds a connection string without a valid `Endpoint`, the operator leaves out the Event Hub, keeps the rest of the logs configuration up to date, and emits a warning Event with the reason `AuditEventHubError` on the Cluster.

cluster-aks up to and including v1.0.0 writes a connection string with Manage and Send rights to the Secret; later releases write a Listen-only one. On a cluster that already has audit logging enabled in cluster-aks, even if its audit logs never reached Loki, delete the `<cluster-name>-audit-eventhub` Secret once after the cluster-aks upgrade so ASO writes the new one, then rotate the keys of the `audit` authorization rule on the Event Hubs namespace, because the old string may have been copied into the workload cluster.

EKS clusters do not ship API server audit logs to Loki yet.

## KEDA namespace

When KEDA authentication is enabled, the operator creates a `ClusterTriggerAuthentication` resource so KEDA `ScaledObjects` can authenticate with Mimir. By default it targets the `keda` namespace. Override it per cluster:

```yaml
metadata:
  annotations:
    observability.giantswarm.io/keda-namespace: my-keda-namespace
```

## Sharding overrides

By default, the operator configures 1 Alloy-Metrics shard per 1M time series (with a 20% scale-down threshold). These can be tuned per cluster via annotations:

| Annotation | Description |
|---|---|
| `observability.giantswarm.io/monitoring-agent-scale-up-series-count` | Time series count that triggers adding a shard |
| `observability.giantswarm.io/monitoring-agent-scale-down-percentage` | Fraction of `scaleUpSeriesCount` below which a shard is removed |

Installation-level defaults are set via `monitoring.sharding` in Helm values.

### Example

```yaml
metadata:
  annotations:
    observability.giantswarm.io/monitoring-agent-scale-up-series-count: "500000"
    observability.giantswarm.io/monitoring-agent-scale-down-percentage: "0.15"
```

## Remote write queue tuning

The Alloy-Metrics remote write queue (`prometheus.remote_write`'s `queue_config`) is **installation-level only** — there is no per-cluster annotation for it. Set it via `monitoring.queueConfig` in the operator's Helm values, or via the matching `--monitoring-queue-config-*` CLI flags when running the binary directly.

Note that shards come in two independent flavours:

| Concept | Scope | Controlled by |
|---|---|---|
| Alloy-Metrics replicas | Pods in the StatefulSet, computed from head series | `monitoring.sharding` + the annotations above |
| `max_shards` / `min_shards` | Remote write concurrency *inside each pod*, autoscaled by Alloy | `monitoring.queueConfig` |

The defaults match upstream Prometheus/Alloy (`capacity: 10000`, `maxSamplesPerSend: 2000`, `maxShards: 50`), with `sampleAgeLimit: 30m` as a Giant Swarm addition. When tuning, keep `capacity` well above `maxSamplesPerSend` — if `capacity` is the smaller of the two, Prometheus gives each shard a single-batch channel and the queue loses its buffer.

## Dropping metrics before remote write

`monitoring.metricsDrop` holds named rules for series Alloy-Metrics drops before sending them to Mimir. Like the queue settings it is **installation-level only**: set it in the operator's Helm values (`shared-configs` for the fleet default, an installation's configs repo for overrides), or with `--monitoring-metrics-drop` (a JSON object of the same shape) when running the binary directly.

```yaml
monitoring:
  metricsDrop:
    kubelet-go-runtime:
      labels:
        job: kubelet
        metrics_path: /metrics
      regex: go_(cgo|cpu_classes|gc|godebug|memory_classes|memstats|sched|sync)_.+|go_(info|threads)
    workload-cluster-only:
      labels:
        cluster_type: workload_cluster
      regex: kube_secret_owner
```

- **`regex`** is matched against the metric name. **`labels`** maps label names to regexes the label value must match. All regexes are fully anchored, like any Prometheus relabel regex, so `job: kubelet` matches exactly `kubelet`.
- **Every cluster of the installation**, the management cluster included, gets the same rules. To target some clusters, filter on an external label: `cluster_id`, `cluster_type`, `organization`, `provider`, … are already set when the rules run.
- **A filter on a label the series doesn't have drops nothing**, because a missing label is the empty string. For example `metrics_path` only exists on the kubelet's series. The exception is a label regex that matches the empty string, such as `.*`, which also matches series without the label. Label values containing `;` are not supported, since the source labels are joined with `;`.
- **`tenants`** lists the tenants whose remote write the rule applies to. Empty means the default tenant only, so a rule never drops a customer tenant's metrics unless that tenant is listed.
- **A tenant that doesn't exist matches nothing, without an error.** A typo such as `tenants: [giantswram]` passes every check and the rule has no effect. Check the tenant names against the installation's tenants.
- Rules are keyed by name so a configuration layer can add or replace one rule, or turn an inherited one off with `enabled: false` (or by setting it to `null`), without restating the others. A list would be replaced as a whole by the layer above it.

Each rule becomes a `write_relabel_config` with `action = "drop"` on the tenant's `prometheus.remote_write` endpoint, in rule-name order. The chart rejects a rule with an empty or invalid regex, an invalid label name or an unknown field, so a typo fails the Helm release instead of the operator. The operator validates the same again at startup.

### Check a rule before enabling it

Run the rule as a query against the installation's Mimir, with the same regexes, and filtered on the tenant. It returns the series the rule would drop, by metric name. An empty result means the rule drops nothing, usually a misspelled label value:

```promql
count by (__name__) ({__name__=~"go_(gc|memstats)_.+|go_info", job="kubelet", metrics_path="/metrics"})
```

Check the names it returns against alerts, recording rules and dashboards before you enable it.

### Watch the effect

The **Prometheus / Remote Write** dashboard shows it in its "Dropped Samples" panel, together with samples dropped for other reasons. For what the rules drop alone, for all rules of a remote write together:

```promql
sum by (cluster_id) (rate(prometheus_remote_storage_samples_dropped_total{reason="dropped_series"}[5m]))
```

Changing or reverting a rule is a configuration change on the management cluster: the operator regenerates every cluster's Alloy-Metrics configuration, with no app or cluster release.
## Remote write endpoint of the management cluster

Workload clusters send their metrics to the public Mimir gateway of the installation (`https://mimir.<base domain>/api/v1/push`) with basic auth. For the management cluster that would be a detour: it runs Mimir itself, so its metrics would leave the cluster and come back in through the load balancer.

The management cluster's own Alloy-Metrics therefore writes to the in-cluster Mimir gateway Service, `http://mimir-gateway.mimir.svc/api/v1/push`, the default of `monitoring.managementClusterRemoteWriteURL` in the operator's Helm values (`--monitoring-management-cluster-remote-write-url`). It keeps sending its basic auth credentials, so both endpoints accept it: the gateway Service ignores them, authentication is enforced on the public route only. Set the value to `""` to send the management cluster's metrics through the public gateway instead, like the workload clusters.

A custom value must be an `http` or `https` URL. For the Mimir gateway, include the push path `/api/v1/push`: the gateway answers 200 on its root path, so a URL that ends at the host or at `/` makes Alloy report every batch as sent while Mimir receives nothing.

Only the remote write changes. The rules sync (`mimir.rules.kubernetes`) and the KEDA query URL keep using the public gateway. Workload clusters are never affected.
