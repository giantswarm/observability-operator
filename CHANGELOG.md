# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Stop re-sending the old log lines of pods in phase `Succeeded` or `Failed` that no Job owns.

## [0.95.1] - 2026-12-23

### Added

- Emit an `AuditEventHubError` warning Event on the Cluster when the audit logs of an AKS cluster are not shipped because the Event Hub connection string has no valid `Endpoint` or its Secret cannot be read.

### Fixed

- Reject a malformed `Endpoint` in the audit Event Hub connection string of an AKS cluster instead of writing it to the Alloy configuration, and keep the connection string out of the operator's error logs.

## [0.95.0] - 2026-12-23

### Added

- Ship the API server audit logs of AKS clusters to Loki. When `global.controlPlane.logging.audit.enabled` is set in cluster-aks, Alloy reads the Azure Event Hub that the audit logs are streamed into, using the `<cluster>-audit-eventhub` connection string, and labels them `scrape_job="audit-logs"` as on other providers.

### Fixed

- Stop rendering the `/var/log/apiserver/audit.log` tail on EKS, AKS and GKE, where the provider runs the API server and no node holds that file.
- Page only for `severity=page` alerts when `all_pipelines=true` is set, so `notify` and `ticket` alerts with that label no longer reach PagerDuty.
- Replace the deprecated VPA `updateMode: Auto` with `InPlaceOrRecreate`, which resizes the pod in place when it can and recreates it otherwise.

## [0.94.0] - 2026-12-16

### Changed

- Tag the Cronitor heartbeat monitors with `team:moose`.
- Open alert tickets of Team Atlas for Team Moose, with the `team/moose` label.

## [0.93.0] - 2026-12-15

### Changed

- Send the management cluster's metrics to Mimir inside the cluster by default. Set `monitoring.managementClusterRemoteWriteURL` to `""` to keep the public gateway.
- Page Team Moose for alerts of Team Atlas.

### Security

- Fix CVE-2026-97044 and CVE-2026-97047.

## [0.92.0] - 2026-12-08

### Added

- Add `monitoring.metricsDrop` to drop metrics before Alloy sends them to Mimir.
- Alertmanager inhibition `inhibit_observability_storage_repeatedly_low` / `cancel_if_observability_storage_repeatedly_low` for the same cluster, namespace and PVC. It has no effect until the alerts in giantswarm/prometheus-rules carry these labels (giantswarm/giantswarm#39626).

### Changed

- Read the observability-bundle `OCIRepository` through `source.toolkit.fluxcd.io/v1` instead of `v1beta2`, which Flux 2.8 removes.

## [0.91.0] - 2026-12-07

### Added

- Add `monitoring.managementClusterRemoteWriteURL` to send the management cluster's metrics to Mimir inside the cluster.
- Restart the `grafana-mcp` Deployment in the `monitoring` namespace when the Grafana organization mapping changes.

### Changed

- Write the Grafana organization mapping to the `grafana-mcp-org-mapping` Secret by default, turned off with `grafana.jwtOrgMappingSecret.enabled: false`.

### Fixed

- Keep the Grafana organization roles of all users while a `GrafanaOrganization` is renamed.

## [0.90.0] - 2026-12-07

### Added

- Write the Grafana organization mapping to the `grafana-mcp-org-mapping` Secret in the `monitoring` namespace, off by default and enabled with `grafana.jwtOrgMappingSecret.enabled: true`.

### Changed

- Route Team Octopus's alerts: Team Octopus takes over Phoenix, Rocket, Tenet (formerly Tinkerers), Cabbage and Honeybadger. `phoenix`, `rocket`, `tenet`, `tinkerers`, `cabbage` and `honeybadger` default to aliases of `octopus` in `alerting.pagerdutyTeamAliases` and `alerting.ticketTeamAliases`, and their Slack alerts go to `#alert-octopus` (`#alert-octopus-test` on test installations, during business hours) with `team=octopus`'s: notify alerts on stable installations, page and notify alerts elsewhere. An alias now replaces the aliased team's own routes, so no alert goes to two teams. `#alert-phoenix`, `#alert-rocket`, `#alert-honeybadger` and `#alert-tenet` get no more alerts, and `Inhibition*` alerts of these teams are no longer posted to Slack.
- Route `team=moose` alerts like `team=atlas` while Team Moose takes over Team Atlas: Atlas's Slack route matches both labels, and `moose` defaults to an alias of `atlas` in `alerting.pagerdutyTeamAliases` and in the new `alerting.ticketTeamAliases`, which maps a team label to the team whose GitHub ticket route also opens issues for its alerts.
- CI: run the Go tests once, in `go-build`, and run the Alertmanager integration tests only when Alertmanager files change.
- The `Mimir Cardinality` datasource goes to Grafana's default organization (org 1), whatever its name.
- Update github.com/go-openapi/runtime to v0.33.5 (giantswarm/observability-operator#1153)

### Fixed

- Keep the Grafana SSO organization roles of all users while a `GrafanaOrganization` waits for its organization in Grafana.
- Skip the re-provisioning of Grafana organizations and dashboards when a `grafana-mcp` pod restarts.
- Skip the re-provisioning of Grafana organizations and dashboards when a ready Grafana pod changes.

## [0.89.1] - 2026-11-13

### Fixed

- Provision classic dashboards that still use older JSON, such as string datasource references. Grafana rejected their updates with HTTP 422.

## [0.89.0] - 2026-11-12

### Changed

- The alloy-logs DaemonSet rolls out with `maxUnavailable: 10%`.
- Document a Loki bug that makes some regex label filters in Explore match more than a `LogExport` exports.
- Grafana marks operator dashboards as managed and blocks saving them from the UI.
- **Breaking:** the operator now requires a Grafana version that serves the `dashboard.grafana.app` `v1` and `v2` APIs. Tested on Grafana 13.2.4.
- **Breaking:** this rollout is one-way. After the operator writes a dashboard through the app-platform API, an older operator version gets HTTP 400 "Cannot save provisioned dashboard" on every managed dashboard. Rolling back the operator breaks dashboard updates. Recovery is a manual API write per dashboard.
- Update github.com/spf13/pflag to v1.1.0 (giantswarm/observability-operator#1123)
- Update github.com/prometheus/alertmanager to v0.33.1, the version Mimir 3.2.4 uses.

### Fixed

- Provision dashboards exported as `dashboard.grafana.app/v2alpha1` or `dashboard.grafana.app/v2beta1`.
- The dashboard ConfigMap webhook names the unsupported `apiVersion` in its error.

## [0.88.0] - 2026-11-03

### Added

- Add `make verify-alerting` (`hack/bin/verify-alerting.sh`), which checks one installation's alerting state and exits non-zero on any failure: the configuration Mimir Alertmanager serves matches the Secret on the cluster, exactly one Secret ships it for the tenant, the Cronitor monitor the configuration pings exists and is passing, and the `Heartbeat` resource is Ready where the CRD is registered.

### Changed

- **Breaking:** the basic-auth username of an `AgentCredential` is now `<namespace>/<name>`, so per-cluster usernames become `<org-namespace>/<cluster>-observability-<backend>`; for one release the gateway also accepts the old `spec.agentName` username, so agents switch over without authentication errors.
- **Breaking:** the `observability_operator_agent_credential_info` metric's `agent_name` label is renamed to `username`.
- When the Mimir Alertmanager pod becomes ready, every Secret labelled `observability.giantswarm.io/kind: alertmanager-config` is now re-enqueued, instead of a single Secret looked up by name.

### Deprecated

- `AgentCredential` `spec.agentName` is now deprecated and optional. It is still supported for migration purposes until next release.

## [0.87.0] - 2026-11-02

### Changed

- Agents receive a changed `AgentCredential` username or password as soon as its Secret changes, instead of at the next periodic resync.

### Removed

- The `AgentCredential` controller no longer writes the nginx Ingress htpasswd Secret, and the `monitoring`, `logging` and `tracing` `gateway.ingressSecretName` values are removed.

### Fixed

- Fix ARM64 images.

## [0.86.0] - 2026-10-22

### Fixed

- Deleting a `GrafanaOrganization` or dashboard ConfigMap no longer gets stuck once Grafana's admin Secret is gone.

## [0.85.0] - 2026-10-21

### Changed

- List tenants from `v1alpha2` `GrafanaOrganization` resources. Without the conversion webhook, the CRD serves `v1alpha2` only, and the Alertmanager controller failed to list tenants.
- Watch `v1alpha2` `GrafanaOrganization` resources in the cluster controller. Without the conversion webhook, the cluster controller failed to start.

## [0.84.1] - 2026-10-14

### Fixed

- Fix beyla metrics scrape path.

## [0.84.0] - 2026-10-13

### Changed

- Make the Grafana client certificate optional.

## [0.83.0] - 2026-10-13

### Changed

- Document `roleARN` delivery through the exporter's IRSA role.
- Mute Team Atlas Slack notifications outside business hours on `testing` and `stable-testing` installations.
- Run the chart tests with app-test-suite 1.1.0 and install the charts with Helm.

### Fixed

- Set the `node` label on `system-logs` from the Kubernetes node name instead of the journald hostname.

## [0.82.0] - 2026-10-08

### Added

- Add the `grafana.ssoOrgMapping.enabled` Helm value (`--grafana-sso-org-mapping-enabled` flag). Defaults to `false`.
- Install the operator's CRDs from the Helm chart, behind `crds.install`. Defaults to `true`.
- Add the `podMonitor.enabled` Helm value. Defaults to `false`.
- Add `alerting.pagerdutyTeamAliases` to page another team's PagerDuty receiver, defaulting to `tenet: phoenix`.

### Fixed

- Fix false `LoggingAgentMissingOnNode` alerts caused by the `alloy-logs-beyla` ServiceMonitor sharing the `alloy-logs` job label.

### Changed

- Send the runbook, dashboard, explore and silence links to PagerDuty as `links`, which renders them as buttons in the incident and the mobile app.

## [0.81.0] - 2026-09-30

### Added

- Route alerts carrying the `alertname=HelmReleaseAppToHrMigrationFailed` and `migration="app-to-hr` labels to a dedicated Slack channel, ahead of the per-team routes.

### Fixed

- Reject `LogExport`s that mix `credentialsRef` with credential-less S3 exports.

## [0.80.0] - 2026-09-16

### Changed

- PagerDuty incident titles now carry the description of the first firing alert (`<cluster> - <AlertName>: <description>`, plus the number of firing alerts when there is more than one), so the Slack incident card and push notifications show what is wrong instead of only the alert name.
- The `Triggered via` link on the PagerDuty Slack card points to the alert in Grafana instead of Alertmanager's relative external URL, which Slack could not render as a link.

## [0.79.0] - 2026-09-16

### Added

- Set the `Ready` status condition on `LogExport`, naming the stage that failed.
- Enable `serviceAccountTokenSecret` on alloy-metrics so kube-prometheus-stack's control-plane ServiceMonitors can authenticate.

## [0.78.0] - 2026-09-09

### Added

- Add a tutorial for exporting logs to S3.
- Add team planeteers Slack alert routing (`#alert-planeteers`, `#alert-planeteers-test` on non-stable installations).

### Changed

- Bump `golang.org/x/crypto` to v0.56.0 (CVE-2026-78662, CVE-2026-56855).

## [0.77.0] - 2026-09-07

### Changed

- Align the `alloy-metrics` remote write `queue_config` with the upstream Prometheus/Alloy defaults: `capacity` `10000`, `maxSamplesPerSend` `2000`, `maxShards` `50`.

## [0.76.0] - 2026-09-04

### Added

- Add the `LogExport` controller, rendering the `alloy-logexporter` ConfigMap and Secret from `LogExport` resources. Gated by `operator.controllers.logExport.enabled` (default `true`).
- Add `LogExport.spec.destination.s3.format`, selecting `otlp` (the default) or `raw`.
- Expose the `alloy-logexporter` values target, replicas, WAL size, export timeout and container resources as operator configuration.

### Changed

- Tighten `LogExport.spec.selector` validation: reject `or` on `|=`/`|~` and `ip()` line filters, and prefix errors with stable codes (`LOGQL001`-`LOGQL012`).

## [0.75.0] - 2026-09-01

### Added

- Enable `otelcol.receiver.vcenter` and `otelcol.exporter.prometheus` on the management cluster of vSphere and Cloud Director installations, to collect provider metrics.
- Add the `monitoring.vcenter.enabled` Helm value to control vCenter resource metrics collection. Disabled by default, so installations must opt in.
- Enforce the supported `LogExport.spec.selector` subset at admission, gated by `webhook.validatingWebhooks.logExport.enabled`.
- Add a LogQL selector validator for expressions used in LogExport

### Fixed

- `alloy-logs` now tolerates all `NoSchedule` taints, so it is scheduled on every node.

## [0.74.1] - 2026-08-31

### Fixed

- Fix missing descriptions in PagerDuty incidents.

## [0.74.0] - 2026-08-25

### Added

- Add the `alerting.alertmanagerSecret.enabled` value (default `true`) to gate rendering of the Alertmanager configuration Secret, so the Alertmanager configuration can be shipped from another chart instead.
- Add the namespaced `Heartbeat` CRD, with a `cronitor` provider variant carrying the monitor definition and a `credentialsRef` to the Cronitor API keys. API types only, no controller.

### Fixed

- The `alloy-logs` storage path is now a node `hostPath` instead of an `emptyDir`, so the `loki.source.podlogs` positions survive a pod restart.
- The `alloy-tmp` volume is now always mounted to fix network-monitoring-only clusters.
- Set `alloy.alloy.storagePath` to `/tmp/alloy` explicitly, matching the `alloy-tmp` mount path.

## [0.73.0] - 2026-08-10

### Added

- Add the namespaced `LogExport` CRD, with a `selector` and an `s3` or `loki` `destination`. API types only, no controller.
- Add a regression test for msteamsv2_configs and msteams_config Alertmanager receivers configuration

## [0.72.3] - 2026-08-03

### Added

- Add unit tests for the cluster provider mapping, covering the managed-cluster kinds (`AWSManagedCluster`, `AzureManagedCluster`, `AzureASOManagedCluster`) and the unknown-kind error path.

### Removed

- Remove the unused `pkg/common/types.go` duplicate of the cluster provider mapping.

### Fixed

- check-alertmanager-version.sh now resolves Mimir's Alertmanager dependency from either a replace directive or the require entry, since Mimir switched to upstream prometheus/alertmanager in 3.1.0, and reports a readable error instead of exiting silently.
- `validate-alertmanager-config.sh` and the `amtool` build in `Makefile.custom.mk` no longer require a fork replace directive in `go.mod`. Both now build `amtool` with `go run`/`go install` at the version resolved from `go.mod`, instead of cloning `grafana/prometheus-alertmanager` and checking out a pseudo-version commit hash. Dependency resolution is shared via the new sourceable `hack/bin/alertmanager-dependency.sh` library.
- Alertmanager integration test setup no longer fails intermittently with `no matching resources found`. `kubectl wait` cannot wait for a pod that does not exist yet, so it raced against the Deployment controller; the setup now waits on the `mimir-alertmanager` rollout instead.
- Alertmanager integration tests now upload valid webhook URLs. Alertmanager v0.31.1 changed `WebhookConfig.URL` to the new `config.SecretTemplateURL` type, which the test helper did not un-redact, so Mimir received `<redacted>` as the webhook URL and failed to notify.
- Bump the Mimir chart used by the Alertmanager integration tests from `0.28.0` to `0.30.0` (Mimir 2.17.0 to 3.1.4), so the tests run against the Mimir release whose Alertmanager version `go.mod` pins. Mimir 2.17.0 rejected configs using v0.31.1 fields such as `slack_app_url`, `rocketchat_api_url` and `app_url`.
- Update PagerDuty `custom_details` expectations in the pipeline routing tests: Alertmanager v0.31.1 no longer coerces `custom_details` values to strings, so booleans and numbers are now emitted as typed JSON (`"all_pipelines":true` rather than `"all_pipelines":"true"`).

## [0.72.2] - 2026-07-08

### Added

- Add alertmanager routes validation to CI checks
- Add team bumblebee Slack alert routing (`#alert-bumblebee`)

### Removed

- Remove redundant L7 rule from `alloy-events` `CiliumNetworkPolicy`. The removed rule allowed DNS queries to any DNS domain so removing it has no effect.

## [0.72.1] - 2026-06-23

### Changed

- Annotate dashboard related errors with organization and folder

### Fixed

- Fix dashboard not found errors on delete
- "skipping deletion, orphaned folder is not empty" error log is now an info log

## [0.72.0] - 2026-06-22

### Changed

- Move orphaned dashboard folder cleanup out of the dashboard controller into a new `dashboard-cleanup` controller that reconciles per Grafana organization. Cleanup is debounced and runs once, one minute after the first dashboard event of a burst, instead of after every dashboard reconciliation.
- CI: offload the Aliyun (China) image push to a parallel `sync-china-registry` job via `split-china-push`.
- Improve dashboard controller speed
  - Cache Grafana organization lookups
  - Cache dashboard folder hierarchy lookups

### Fixed

- Fix Alloy metrics agent sharding regression (from 236a1e), which lead to incorrectly scaling down Alloy to 1 replicas when Mimir is not reachable.
- Fix dashboard folders cleanup to process folders deepest-first
- Fix invalid `helm.sh/chart` label containing invalid character in some cases

## [0.71.0] - 2026-06-17

### Changed

- Improve log messages
  - Normalize per dashboard logging (with uid, organization and folder keys)
  - Remove redundant log lines
  - Remove started/finished log entries
  - Add ConfigMap information in errors
  - Extract common dashboard processing logic from `reconcileCreate` and `reconcileDelete`
  - Hide finalizer log by default

### Fixed

- Fix 12 CVEs related to golang.org/x/crypto

## [0.70.0] - 2026-06-05

### Added

- Added support for Azure ASO (AKS) clusters.
- Dashboard provisioning now accepts the Grafana App Platform schema (`apiVersion: dashboard.grafana.app/v2`) in addition to the classic flat dashboard JSON. The dashboard UID is read from `metadata.name` and the managed tag is injected under `spec.tags` for v2 dashboards.

## [0.69.0] - 2026-05-28

### Added

- Add `kubernetes.io/arch=arm64:NoSchedule` toleration to the generated alloy-logs daemonset values so the DaemonSet schedules on ARM worker nodes.

### Changed

- Tempo datasource: disable streaming for metrics and search queries (`streamingEnabled.metrics` and `streamingEnabled.search` now default to `false`).
- Bump `github.com/grafana/grafana-openapi-client-go` to `v0.0.0-20260430175825-547a3b5a00a5`. The new release makes `WithOrgID` non-mutating (returns a clone) and stops mutating the package-level `http.DefaultTransport` — the latter was a real data race in the previous transport setup.
- `GrafanaClient.WithOrgID` now returns a fresh client; `OrgID()` was removed from the interface. Service helpers (`ConfigureDashboard`, `DeleteDashboard`, `ConfigureDatasource`, `CleanupOrphanedFoldersForOrg`) thread the per-org client through `withinOrganization` instead of mutating shared state with a save/restore dance.
- Upgrade Cluster API import from v1beta1 to v1beta2 (sigs.k8s.io/cluster-api/api/core/v1beta2).

## [0.68.0] - 2026-04-27

### Added

- Per-controller enable flags `--controllers-{alertmanager,cluster,dashboard,grafana-organization}-enabled` (all default `true`). Exposed via `operator.controllers.*.enabled` Helm values so individual reconcilers can be disabled at deploy time.
- Helm chart now renders a Kubernetes `NetworkPolicy` for the operator pod by default. Flavor is selectable via `operator.networkPolicy.flavor` (`kubernetes` or `cilium`); the existing `CiliumNetworkPolicy` now only renders when `flavor=cilium`.
- `AgentCredential` CRD (`observability.giantswarm.io/v1alpha1`): declares the desired basic-auth credential for a telemetry agent. Includes a validating webhook that enforces `(backend, agentName)` uniqueness and field immutability.
- `AgentCredentialReconciler`: renders a per-credential basic-auth Secret and aggregates htpasswd entries into per-backend gateway Secrets. Gated by `--controllers-agent-credential-enabled` (default `true`). Disabling also implicitly disables the cluster controller.
- `pkg/credential` package: `Renderer`, `Aggregator`, `Reader` for credential lifecycle management. Replaces the legacy `pkg/auth` manager (deleted in follow-up PR).
- Metrics: `observability_operator_agent_credential_info`, `observability_operator_agent_credential_reconcile_errors_total`.

### Changed

- Cluster controller migrated from `pkg/auth.AuthManager` to `AgentCredential` CRs. Each cluster now owns 3 AgentCredential CRs (one per enabled backend) instead of directly managing gateway htpasswd Secrets.
- Renamed `ClusterMonitoringReconciler` → `ClusterReconciler` and `SetupClusterMonitoringReconciler` → `SetupClusterReconciler`.
- Alloy collector services (`metrics`, `logs`, `events`) no longer depend on `credential.Reader`. The cluster controller resolves credentials once per reconcile and passes them into `ReconcileCreate` as a `credential.BackendCredentials` bag, keeping the render path free of credential-store I/O.
- **Breaking (Helm)**: removed the `--alertmanager-enabled` flag (formerly gated by `alerting.enabled`). Use `--controllers-alertmanager-enabled` / `operator.controllers.alertmanager.enabled` instead. Default flipped from `false` to `true` — the Alertmanager controller is now opt-out.
- internal code refactoring
- Cronitor alerts: update ops-recipe URL

### Fixed

- Cluster deletion: Alloy collector ConfigMaps/Secrets were leaked for collectors whose feature flag was flipped off between the previous reconcile and the delete. `reconcileDelete` now calls `ReconcileDelete` on every collector unconditionally.
- `credential.Aggregator` no longer silently swallows write errors to gateway htpasswd secrets. A missing gateway namespace is detected explicitly up front; any `NotFound` surfaced by the write itself propagates as a real error so the `AgentCredential` finalizer stays until both the ingress and HTTPRoute secrets are updated.
- Cluster reconcile no longer emits a spurious error on the first reconcile of a new cluster while the `AgentCredential` Secret is still being rendered. Credentials are now resolved once by the controller and passed into the Alloy collectors; if any backing Secret is not ready yet the reconcile short-requeues instead of failing.
- Align Grafana client mocks and SSO settings payload handling with the latest `grafana-openapi-client-go` interface so `go build ./...` passes.
- Fix Ginkgo version mismatch in tests
- `GrafanaOrganization` reconciler: improved management of orgID conflicts.
- Cluster deletion: Alloy collector ConfigMaps/Secrets were leaked for collectors whose feature flag was flipped off between the previous reconcile and the delete. `reconcileDelete` now calls `ReconcileDelete` on every collector unconditionally.
- `credential.Aggregator` no longer silently swallows write errors to gateway htpasswd secrets. A missing gateway namespace is detected explicitly up front; any `NotFound` surfaced by the write itself propagates as a real error so the `AgentCredential` finalizer stays until both the ingress and HTTPRoute secrets are updated.

## [0.67.2] - 2026-04-08

### Added

- Added `VerticalPodAutoscaler` support for the operator deployment via `verticalPodAutoscaler.*` Helm values (`enabled`, `updateMode`, `resourcePolicy`).

### Changed

- Auth reconciliation in `ClusterMonitoringReconciler` now collects all per-signal errors before returning instead of failing fast on the first error, so Mimir/Loki/Tempo auth are all attempted independently.
- `DashboardReconciler` private methods (`reconcileCreate`, `reconcileDelete`, `cleanupOrphanedFolders`, `collectRequiredFolderUIDs`) changed from value to pointer receivers for consistency.
- Metric operation label strings (`push_config`, `delete_config`, `configure_org`, etc.) extracted to named constants in `pkg/metrics`.
- `reflect.DeepEqual` replaced with `equality.Semantic.DeepEqual` in bundle service to avoid spurious updates on typed-nil Kubernetes objects.

### Fixed

- Allow `kube-apiserver` ingress in `CiliumNetworkPolicy` so validating webhooks can be called by the control plane.
- Use proper path to delete mimir rules.

## [0.67.1] - 2026-04-07

### Changed

- Replace `insecure_skip_verify` in Alloy TLS configs with proper CA bundle propagation from a configurable cert-manager CA Secret (`managementCluster.caSecretName`). On CA rotation, all clusters re-reconcile automatically. On public-CA installations (default), no CA is configured and Alloy uses the system trust store.

## [0.67.0] - 2026-04-07

### Added

- Added support for TLS on the operator's metrics endpoint using cert-manager certificates. Configure via `operator.metricsServerCertificate.enabled` Helm value and `--metrics-secure`, `--metrics-cert-path` CLI flags. The PodMonitor automatically configures Prometheus to scrape metrics over HTTPS when enabled.
- Added `operator.metricsServerCertificate.*` Helm values to enable and configure TLS certificates for metrics endpoint (`operator.metricsServerCertificate.enabled`, `operator.metricsServerCertificate.secretName`).
- Added `metrics-cert-path` CLI flag to specify the directory where the metrics server TLS certificate is stored (default: `/tmp/k8s-metrics-server/serving-certs`).
- Added `metrics-certificate.yaml` Helm template to automatically create cert-manager Certificate resources for the metrics endpoint when enabled.
- Added support for Proxmox clusters.
- Added `observability_operator_monitored_cluster_info` info gauge (one series per active cluster; use `count(...)` for total).
- Added `observability_operator_grafana_api_errors_total` counter to track Grafana API failures by operation (`configure_org`, `delete_org`, `configure_datasources`, `configure_dashboard`, `delete_dashboard`).
- Added `observability_operator_mimir_alertmanager_api_errors_total` counter to track Mimir Alertmanager API failures by operation (`push_config`, `delete_config`).
- Added `observability_operator_ruler_api_errors_total` counter to track ruler API failures by operation (`delete_rules`).
- Added `monitoring.gateway`, `logging.gateway`, and `tracing.gateway` Helm values (and corresponding CLI flags) to make gateway secret namespaces and secret names configurable (`monitoring-gateway-namespace`, `monitoring-gateway-ingress-secret-name`, etc.). Defaults match the existing hardcoded values.
- Added `grafana.datasources.*` Helm values and corresponding CLI flags to make Grafana datasource service URLs configurable (`grafana-datasource-loki-url`, `grafana-datasource-mimir-url`, `grafana-datasource-mimir-alertmanager-url`, `grafana-datasource-mimir-cardinality-url`, `grafana-datasource-tempo-url`). Defaults match the existing hardcoded values, so no action is required for standard deployments.
- Added `cronitor.graceSeconds`, `cronitor.schedule`, and `cronitor.realertInterval` Helm values (and corresponding CLI flags `--cronitor-grace-seconds`, `--cronitor-schedule`, `--cronitor-realert-interval`) to make Cronitor heartbeat monitor operational settings configurable. Defaults match the previous hardcoded values (`1800`, `"every 30 minutes"`, `"every 24 hours"`).
- Added `http.rulerTimeout`, `http.alertmanagerTimeout`, and `http.mimirQueryTimeout` Helm values (and CLI flags `--ruler-http-timeout`, `--alertmanager-http-timeout`, `--mimir-query-timeout`) to make HTTP client timeouts configurable. Defaults: `30s`, `30s`, `2m`.
- Added `grafana.clientRetries`, `grafana.adminSecretNamespace`, `grafana.adminSecretName`, `grafana.gatewayTLSSecretNamespace`, and `grafana.gatewayTLSSecretName` Helm values (and corresponding CLI flags) to make Grafana client settings configurable. Defaults match previous hardcoded values.
- Added `defaultTenant` Helm value and `--default-tenant` CLI flag to make the default tenant ID configurable. Default: `"giantswarm"`.
- Added `monitoring.mimirRemoteWriteTimeout`, `logging.lokiMaxBackoffPeriod`, `logging.lokiRemoteTimeout` Helm values (and CLI flags `--monitoring-mimir-remote-write-timeout`, `--logging-loki-max-backoff-period`, `--logging-loki-remote-timeout`) to make Alloy remote write timeouts and retry settings configurable. Defaults match previous hardcoded values (`60s`, `10m`, `60s`).
- Added `otlp.batchSendBatchSize`, `otlp.batchMaxSize`, `otlp.batchTimeout` Helm values (and CLI flags `--otlp-batch-send-batch-size`, `--otlp-batch-max-size`, `--otlp-batch-timeout`) to make OTLP exporter batch settings configurable. Defaults match previous hardcoded values (`1024`, `1024`, `500ms`).

### Changed

- Updated `config/prometheus/monitor.yaml` documentation to clarify that insecureSkipVerify is for development only and point to the TLS patch for production use.
- All Alloy collectors (metrics, logs, events) now always route to external hostnames via basic auth, removing the management cluster shortcut that used in-cluster service URLs. This makes management cluster behaviour consistent with workload clusters.
- Tempo gRPC endpoint for the events collector is now stored in the auth secret (`tracing-otlp-url`) rather than baked into the Alloy config, consistent with Loki and Mimir endpoints.
- Change all alloy log level to warn instead of info.
- Dashboard ConfigMap webhook now validates that the referenced `GrafanaOrganization` CR exists at admission time (matched by `spec.displayName`), rejecting ConfigMaps that reference a non-existent organization instead of silently failing at reconcile time.

### Fixed

- Delete all Mimir and Loki ruler rules for every active tenant when a cluster is deleted, preventing stale rules from accumulating. Configured via `monitoring.ruler.url` and `logging.ruler.url`.

### Removed

- Removed `--logging-otlp-enabled` CLI flag and `logging.otlp.enabled` Helm value. OTLP log ingestion via the events collector is now always active when `logging.enabled=true`.
- Removed `--monitoring-otlp-enabled` CLI flag and `monitoring.otlp.enabled` Helm value. OTLP metrics ingestion via the events collector is now always active when `monitoring.enabled=true`.
- Remove legacy `giantswarm.io` labels and annotation support (`giantswarm.io/monitoring`, `giantswarm.io/network-monitoring`, `giantswarm.io/keda-authentication`, `giantswarm.io/keda-namespace`, `giantswarm.io/logging`, `giantswarm.io/tracing`) labels as we now only use the new ones under the `observability.giantswarm.io` domain.

## [0.66.1] - 2026-03-19

### Fixed

- Fix alert url since we changed the Mimir Datasource name.

## [0.66.0] - 2026-03-17

### Changed

- Prefix all GS-managed Grafana datasource display names with `GS ` (e.g. `GS Loki`, `GS Mimir`, `GS Tempo`, `GS Mimir Alertmanager`) to avoid name collisions with customer-created datasources. UIDs are unchanged, so existing dashboards are unaffected.
- Enable exemplar trace ID destinations on the Mimir datasource when tracing is enabled, so exemplar dots in metric panels link directly to the corresponding trace in Tempo.

## [0.65.0] - 2026-03-17

### Added

- Added CLAUDE.md with AI agent context: key file map, pkg/ package descriptions, and coding conventions loaded at session start; improved PR template with detailed per-area checklists.
- Enable exemplar forwarding in the Alloy remote write pipeline (`monitoring.exemplars.enabled`, default `true`). Exemplars link metric data points to traces in Tempo, enabling trace-to-metrics and metrics-to-traces drill-downs in Grafana. Requires Mimir to have exemplar storage enabled (`max_global_exemplars_per_user > 0`).
- Validate alertmanager configs via webhook. May generate errors if existing configs are broken.
- Alertmanager config secrets now receive a finalizer (`observability.giantswarm.io/alertmanager-config`) so the corresponding Mimir Alertmanager configuration is deleted when the secret is removed. Previously, deleting a secret left orphaned config in Mimir.
- Comprehensive documentation overhaul: rewrote README with architecture tables and feature flags; added CONTRIBUTING.md with dev setup, coding conventions, and testing guide; added per-feature docs (alertmanager.md, dashboards.md, grafana-organization.md, cluster.md, metrics.md); consolidated operator metrics into a single reference page.
- Add `otelcol.processor.batch` to the OTLP traces pipeline (`send_batch_size=1024`, `send_batch_max_size=1024`, `timeout=500ms`) for efficient export to Tempo. Warning: may increase RAM usage for alloy-events.
- Add OTLP metrics ingestion to the events collector (`monitoring.otlp.enabled`, default `true`). When enabled alongside `monitoring.enabled`, the alloy-events collector accepts OTLP metrics on the existing otlp-gateway Service (ports 4317/4318) and routes them per-tenant to Mimir via `/otlp/v1/metrics`. Requires observability-bundle ≥ 1.11.0. External gateway routes (Mimir HTTPRoute `/otlp/v1/metrics`) must be updated before enabling on workload clusters.
- Add OTLP logs ingestion to the events collector (`logging.otlp.enabled`, default `true`). When enabled alongside `logging.enabled`, alloy-events accepts OTLP logs on the existing otlp-gateway Service and routes them per-tenant to Loki via `/otlp/v1/logs`. Requires `loki.loki.limits_config.allow_structured_metadata: true` and observability-bundle ≥ 1.11.0. External gateway routes must be updated before enabling on workload clusters.
- Add `X-Scope-OrgID` HTTP/gRPC header as a second tenant source alongside the existing `observability.giantswarm.io/tenant` pod label, for all OTLP signal pipelines (traces, metrics, logs)

### Changed

- Move network monitoring Helm value from `logging.enableNetworkMonitoring` to `monitoring.enableNetworkMonitoring`. The old value is still accepted for backward compatibility but is deprecated and will be removed in a future release.
- Extract `alertmanager.Service` interface from the concrete struct to enable unit testing of the alertmanager controller without a real HTTP server.
- Migrated cluster feature toggle labels from `giantswarm.io/*` to `observability.giantswarm.io/*` namespace while maintaining full compatibility
  - `giantswarm.io/monitoring` → `observability.giantswarm.io/monitoring`
  - `giantswarm.io/network-monitoring` → `observability.giantswarm.io/network-monitoring`
  - `giantswarm.io/keda-authentication` → `observability.giantswarm.io/keda-authentication`
  - `giantswarm.io/keda-namespace` → `observability.giantswarm.io/keda-namespace`
  - `giantswarm.io/logging` → `observability.giantswarm.io/logging`
  - `giantswarm.io/tracing` → `observability.giantswarm.io/tracing`

### Fixed

- Fix: heartbeat hasChanged bug where Notify field was silently ignored
- Fix: missing Content-Type: application/yaml header on alertmanager configure request
- Fix alloy-logs on management clusters with network monitoring enabled: when `hostNetwork: true` is set (required for Beyla eBPF), internal Kubernetes service DNS names (`loki-gateway.loki.svc`, `loki-backend.loki.svc`) are unreachable from the host network namespace. The Alloy config now uses external URLs from the credentials secret and the Cilium network policy uses `world` instead of `toEndpoints` rules in this configuration.

## [0.64.0] - 2026-03-11

### Added

- Enable independent configuration of logging and network monitoring features. Log collection now works when logging is enabled, and network monitoring collection can be enabled separately from logging for flexible per-cluster observability configurations.
- Enable independent configuration of logging and tracing features. Events collection now works when logging is enabled, and tracing can be enabled separately from logging for flexible per-cluster observability configurations.

### Fixed

- Replace deprecated `nonsensitive()` builtin with `convert.nonsensitive()` in Alloy metrics and events templates (deprecated since Alloy v1.4 / PR#1516).
- Fix `remote.kubernetes.secret "credentials"` block in logging Alloy template that was missing its closing brace when `LoggingEnabled` is true, causing an unclosed block and a duplicate inner block to be emitted instead.

### Changed

- Support Gateway API TLS certificate for Grafana client: the operator now tries `gateway-giantswarm-default-https-tls` in `envoy-gateway-system` first, falling back to the legacy `grafana-tls` secret in `monitoring`.
- Extract `alertmanager.Service` interface from the concrete struct to enable unit testing of the alertmanager controller without a real HTTP server.
- Expand alertmanager controller RBAC: add `patch` on secrets and `update` on `secrets/finalizers` to support finalizer management.
- Remove unnecessary `create` and `delete` verbs from `cluster.x-k8s.io/clusters` RBAC — the operator only reconciles existing clusters, never creates or deletes them.
- Remove unnecessary `delete` verb from `coordination.k8s.io/leases` RBAC — controller-runtime leader election only requires `create;get;update;patch` on leases, never `delete`.

## [0.63.0] - 2026-03-05

### Added

- Support for Flux `HelmRelease` CRs alongside `App` CRs for the `observability-bundle`. The operator auto-detects per-cluster which CR type exists (tries `HelmRelease` first, falls back to `App`).

## [0.62.0] - 2026-03-02

### Changed

- Use regexp-based customQuery for trace-to-log correlation

## [0.61.0] - 2026-03-02

### Added

- Add support for organizing Grafana dashboards into folders and subfolders via the `observability.giantswarm.io/folder` annotation.

## [0.60.0] - 2026-02-24

### Changed

- Enable network monitoring by default

## [0.59.2] - 2026-02-12

### Changed

- Use `Chart.AppVersion` instead of `Chart.Version` for the image tag in the deployment template.
- Change team annotation in `Chart.yaml` to OpenContainers format (`io.giantswarm.application.team`).

### Removed

- Remove `alloy-logs` and `alloy-events` reconciliation flags as the migration is over and we do not need them anymore.

## [0.59.1] - 2026-02-12

### Fixed

- Fix the Tempo URL configured in alloy-events.

## [0.59.0] - 2026-02-10

### Added

- Add KEDA `ClusterTriggerAuthentication` support for Mimir authentication. When the `giantswarm.io/keda-authentication: "true"` label is set on a cluster, a `giantswarm-mimir-auth` `ClusterTriggerAuthentication` and its backing credentials `Secret` are created in the KEDA operator namespace (defaults to `keda`, configurable via `giantswarm.io/keda-namespace` annotation). This enables KEDA `ScaledObjects` to query Mimir metrics with authentication.
- Add `mimirQueryAPIURL` key to the `alloy-metrics` secret, providing a Prometheus-compatible Mimir query endpoint for use by KEDA.
- Add generic `ExtraSecretObjects` pass-through in the agent configuration and shared secret template, allowing collectors to inject arbitrary Helm `extraObjects` YAML into the secret values.

### Changed

- Refactor `isClusterFeatureEnabled` to support both opt-in and opt-out models via a `defaultWhenMissing` parameter. Network monitoring and KEDA authentication use opt-in (disabled by default), while monitoring, logging, and tracing remain opt-out (enabled by default).
- Move Mimir secret key constants from the metrics collector to `pkg/agent/common/keys.go` for reuse across packages.

## [0.58.0] - 2026-02-04

### Added

- Add `ConfigurationRepository` interface in `pkg/agent` for managing agent (Alloy) configuration persistence with Kubernetes-based implementation. The repository now uses the shared secret template for generating agent secrets.
- Add shared secret template infrastructure in `pkg/agent/common` to consolidate duplicate secret templates across metrics, logs, and events agents.

### Fixed

- Make Cronitor configuration optional since we don't set it for ephemeral MCs

## [0.57.1] - 2026-01-21

### Fixed

- Fix auth password hash encoding by using base64 instead of hexadecimals.

## [0.57.0] - 2026-01-19

### Changed

- Refactor tenant listing functionality into a repository interface pattern (`TenantRepository`) with Kubernetes implementation for better separation of concerns and testability.
- Update monitoring alloy secret template to use map-based structure matching the events and logs secret patterns.
- Move metrics, logs and events collectors from `pkg/monitoring/alloy` and `pkg/logging/alloy/{logs,events}` to `pkg/agent/collectors/{metrics,logs,events}` to consolidate agent-related code under a unified package structure.
- Update Cronitor heartbeat API integration to use POST for monitor creation and PUT for updates, matching current API specification. Enhance error logging to include full request details (method, URL, request/response bodies) for better debugging.
- Improve controller error handling to ensure independent reconciliation tasks run even when some fail.
  - Return joined reconciliation errors instead of failing fast on the first error.
  - Moved Alloy reconciliation into reconcileAlloyService
  - Move Dashboard validation into configuration and deletion loops
  - Add cluster controller RateLimiter to limit retries to 5mn
- Change auth password hashing algorithm from bcrypt to sha1.
- Allow alloy-metrics to go up to 12GB RAM requests

## [0.56.0] - 2026-01-12

### Added

- Add logging configuration flags for workload cluster log collection: `--logging-default-namespaces`, `--logging-enable-node-filtering`, `--logging-enable-network-monitoring`, `--logging-include-events-from-namespaces`, and `--logging-exclude-events-from-namespaces`.
- Add logging configuration section to Helm chart values for controlling log collection behavior.
- Add support for `alloy-events` configuration
- Add support for `alloy-logs` configuration

### Changed

- Change flag parsing from flag default library to `pflag`

### Removed

- Remove tenant cleanup from the trace resource attribute so we can count the number of individual trace sources.

## [0.55.0] - 2026-01-05

### Changed

- Replace business hours inhibition with routing rules

### Fixed

- Filter alerting tenants to exclude the `giantswarm` tenant from alerting operations unless the organization is named "Giant Swarm". This prevents organizations with the giantswarm tenant alongside their own tenants from accessing or modifying the Giant Swarm alerting configuration.

## [0.54.0] - 2025-12-17

### Added

- Add support for per-tenant datasources in Grafana based on tenant access types (data vs alerting) to enable fine-grained control over alerting permissions.

## [0.53.0] - 2025-12-16

### Added

- Add enabling/disabling of the logging and events/tracing alloys towards the removal of the logging-operator.

## [0.52.0] - 2025-12-16

### Added

- Use authManager for logs and traces. This is creating the secrets per cluster as well as the ingress and http route secrets but those are not used yet.

## [0.51.2] - 2025-12-08

### Fixed

- Fix GrafanaOrganization v1alpha2 validation webhook service name to match Helm deployment.

## [0.51.1] - 2025-12-08

### Fixed

- Fix CRD conversion webhook service name to match Helm deployment.

## [0.51.0] - 2025-12-08

### Added

- Add v1alpha2 API with conversion webhooks and enhanced multi-tenant configuration support for GrafanaOrganization CRD with more granular data access types.
- Add new `observability_operator_alertmanager_routes` to count the number of routes per tenant.

### Changed

- Create a new secret for HTTPRoute basic auth for Mimir.
- Refactor Mimir authentication to use per-cluster passwords with centralized secret management.
- Extract authentication logic into reusable auth package, eliminating MimirService wrapper.
- Move password generation into auth package for complete self-containment.
- Consolidate cluster password retrieval into auth package, removing duplicate functionality from monitoring package.
- Use cluster name as user in Alloy secret to authenticate against Mimir.
- Set `app` label on metrics to the value of the ServiceMonitor/PodMonitor target resource `app.kubernetes.io/instance` label

### Removed

- Remove legacy alloy configurations

## [0.50.0] - 2025-11-13

### Removed

- Remove OpsGenie management.

## [0.49.0] - 2025-11-12

### Added

- Add Alertmanager routes unit tests
- Add Alertmanager routes integration tests
  test scenarios: heartbeat alerts, pipeline stable and testing alerts, Slack notifications, and ticket creation.

### Changed

- Refactored Grafana package to use domain organization objects and moved status updates to controller layer.
- Refactor webhook test suite architecture to use shared testutil package and individual test suites per API version

### Removed

- Remove prometheus-agent support as we now fully run alloys.
- Remove all opsgenie heartbeats.

## [0.48.1] - 2025-11-05

### Fixed

- Fix cronitor.io integration in proxy environments.

## [0.48.0] - 2025-11-04

### Added

- Add Cronitor.io integration to replace Opsgenie Heartbeats.

## [0.47.0] - 2025-11-04

### Added

- Implement metrics for grafanaOrganizations monitoring:
  - `observability_operator_grafana_organization_info`: Displays the list of organization and the current status in Grafana (active, pending, error)
  - `observability_operator_grafana_organization_tenant_info`: List of the configured tenants per organization

## [0.46.2] - 2025-10-29

### Fixed

- Fixed queue configuration flags not being applied to Alloy remote write configuration

## [0.46.1] - 2025-10-28

### Fixed

- Fixed pagerduty routing

## [0.46.0] - 2025-10-27

### Added

- Add GitHub webhook receivers for team-based alert routing to create GitHub issues for alerts with severity "ticket"

### Fixed

- Fixed pagerdutyToken config

## [0.45.1] - 2025-10-15

### Changed

- Update internal service port for MC alloy instances.

## [0.45.0] - 2025-10-15

### Changed

- Send MC metrics via internal service instead of ingress.

## [0.44.0] - 2025-10-14

### Changed

- Alertmanager / PagerDuty: only send alerts that have to page
- Alertmanager / PagerDuty: team routing with 1 token per team

## [0.43.1] - 2025-10-07

### Fixed

- Fix `ScrapeConfig` support to only be available for observability-bundles 2.2.0 (v32+).

## [0.43.0] - 2025-10-06

### Added

- Add support for PrometheusOperator `ScrapeConfig` CRDs. This requires --stability.level=experimental
- Add logging-enabled flag towards the logging-operator -> observability-operator merger.

## [0.42.0] - 2025-09-17

### Added

- Add Tempo datasource support for distributed tracing
  - Conditional creation based on `--tracing-enabled` flag and Helm values support via `tracing.enabled` configuration (defaults to `false`)
  - Full integration with service maps, traces-to-logs, and traces-to-metrics correlations
  - Connects to `http://tempo-query-frontend.tempo.svc:3200` service
  - Comprehensive test coverage for both enabled and disabled scenarios
- Update Loki datasource for logs-to-traces support

### Changed

- Added a `generateDatasources` to generate all datasource needed for an organization
- Major refactoring of the `ConfigureDefaultDatasources` method into `ConfigureDatasource`
- Remove explicit logic to delete `gs-mimir-old` datasource (now covered)
- Optimize GrafanaOrganization status update to only be performed when necessary

## [0.41.0] - 2025-09-01

### Added

- Add configurable `queue_config` fields for Alloy remote write. All Alloy `queue_config` fields (`batch_send_deadline`, `capacity`, `max_backoff`, `max_samples_per_send`, `max_shards`, `min_backoff`, `min_shards`, `retry_on_http_429`, `sample_age_limit`) are now configurable via helm values and command line flags. When not configured, Alloy defaults are used.

### Fixed

- Fix an issue where organizations were not being deleted in Grafana when the corresponding GrafanaOrganization CR was deleted.
- Fix an issue where SSO settings contained configuration for organizations that no longer existed.

## [0.40.0] - 2025-08-27

### Added

- Send all_pipelines alert label to PagerDuty

## [0.39.0] - 2025-08-27

### Added

- Add Alertmanager PagerDuty heartbeat route

### Changed

- Update PagerDuty notification template, to include relevant information about the alert.
- Upgrade `github.com/grafana/prometheus-alertmanager` dependency after the new mimir release.

### Fixed

- Fixed index out of range error in Alertmanager notification template

## [0.38.0] - 2025-08-25

### Added

- `Mimir Cardinality` datasource for Grafana `Shared Org`
- Add Alertmanager PagerDuty router

## [0.37.0] - 2025-08-13

### Changed

- Update `UpsertOrganization` in /pkg/grafana/grafana.go file so that it can update GrafanaOrganization CRs with a matching Grafana Org's ID given that both share the same name.

## [0.36.0] - 2025-07-18

### Removed

- CRDs are managed via MCB so we need to clean them up from the operator.

## [0.35.0] - 2025-07-10

### Changed

- Alloy-metrics RAM reservations / limits tuning.

## [0.34.0] - 2025-07-02

### Added

- **Dashboard domain validation**: Added `pkg/domain/dashboard/` package with Dashboard type and validation rules (UID format, organization presence, content structure)
- **Dashboard mapper**: Added `internal/mapper/` package for converting ConfigMaps to domain objects

### Changed

- **Dashboard processing**: Refactored controller and Grafana service to use domain objects and mapper pattern for better separation of concerns
- **Dashboard ConfigMap validation webhook**:
  - Added Kubernetes validating webhook to validate dashboard ConfigMaps with `app.giantswarm.io/kind=dashboard` label.
  - Includes comprehensive test coverage, Helm chart integration with `webhook.validatingWebhooks.dashboardConfigMap.enabled` configuration, and kubebuilder scaffolding.
  - Webhook is validating dashboard JSON structure and required fields.
- **Dashboard domain validation**: Added `pkg/domain/dashboard/` package with Dashboard type and validation rules (UID format, organization presence, content structure)
- **Dashboard mapper**: Added `internal/mapper/` package for converting ConfigMaps to domain objects

### Changed

- **Dashboard processing**: Refactored controller and Grafana service to use domain objects and mapper pattern for better separation of concerns
- **Dashboard ConfigMap validation webhook**:
  - Added Kubernetes validating webhook to validate dashboard ConfigMaps with `app.giantswarm.io/kind=dashboard` label.
  - Includes comprehensive test coverage, Helm chart integration with `webhook.validatingWebhooks.dashboardConfigMap.enabled` configuration, and kubebuilder scaffolding.
  - Webhook is validating dashboard JSON structure and required fields.
- **Dashboard domain validation**: Added `pkg/domain/dashboard/` package with Dashboard type and validation rules (UID format, organization presence, content structure)
- **Dashboard mapper**: Added `internal/mapper/` package for converting ConfigMaps to domain objects

### Changed

- **Dashboard processing**: Refactored controller and Grafana service to use domain objects and mapper pattern for better separation of concerns
- **Dashboard ConfigMap validation webhook**:
  - Added Kubernetes validating webhook to validate dashboard ConfigMaps with `app.giantswarm.io/kind=dashboard` label.
  - Includes comprehensive test coverage, Helm chart integration with `webhook.validatingWebhooks.dashboardConfigMap.enabled` configuration, and kubebuilder scaffolding.
  - Webhook is ready for business logic implementation to validate dashboard JSON structure and required fields.
- New `cancel_if_cluster_broken` alertmanager inhibition.

## [0.33.1] - 2025-06-19

### Fixed

- Fixed TenantID validation for Alloy compatibility - was causing alloy to crash with some tenant names. Now follows alloy component naming requirements (https://grafana.com/docs/alloy/latest/get-started/configuration-syntax/syntax/#identifiers), which is more restrictive than previously-used mimir requirements.

## [0.33.0] - 2025-06-16

### Added

- Alertmanager inhibition rule `cancel_if_metrics_broken`
- **Alertmanager version synchronization and dependency management**: Added comprehensive automated tooling to ensure Alertmanager fork version stays in sync with Mimir releases (https://github.com/giantswarm/giantswarm/issues/33621):
  - New script `hack/bin/check-alertmanager-version.sh` that compares the local Alertmanager version with the version used in the latest stable Mimir release
  - GitHub Actions workflow `.github/workflows/check-alertmanager-version.yml` that runs the check on `go.mod` changes and can be triggered manually
  - Updated Renovate configuration to automatically track Mimir releases and ignore release candidates, alpha, and beta versions
  - Added comprehensive comments to `renovate.json5` explaining the Alertmanager version tracking logic
  - Updated `go.mod` comments to reference Renovate automation instead of manual version checking

### Changed

- Comprehensive Helm chart support for webhook configuration:
  - Made all webhook resources conditional (ValidatingWebhookConfiguration, Service, Certificate)
  - Added granular enable/disable controls for individual webhooks (``webhook.validatingWebhooks.alertmanagerConfig.enabled`)
  - Added `ENABLE_WEBHOOKS` environment variable configuration
- Replace the `prometheus/alertmanager` package with Grafana's Mimir fork (`grafana/prometheus-alertmanager`) to ensure configuration compatibility between our validating webhook and Mimir's Alertmanager. This change addresses a compatibility issue where the webhook validation logic used the upstream Prometheus Alertmanager config parser, while Mimir uses a fork with additional/modified configuration options. The replacement ensures 100% compatibility and eliminates the risk of configuration drift between validation and runtime. Uses version `v0.25.1-0.20250305143719-fa9fa7096626` corresponding to Mimir 2.16.0.
- Improved Alertmanager configuration validation script (`hack/bin/validate-alertmanager-config.sh`):
  - Automatically extracts the exact commit hash from `go.mod` replacement directive to ensure perfect consistency with webhook validation
  - Replaced binary building with `go run` for faster execution and simpler maintenance
  - Enhanced logging throughout the script for better debugging and monitoring
  - Now uses the exact same Grafana fork commit as the operator's webhook validation logic
- Enhanced AlertmanagerConfigSecret webhook with improved scope filtering and error handling
- Enhanced TenantID validation in GrafanaOrganization CRD to support full Grafana Mimir specification:
  - Expanded pattern from `^[a-z]*$` to `^[a-zA-Z0-9!._*'()-]+$` to allow alphanumeric characters and special characters (`!`, `-`, `_`, `.`, `*`, `'`, `(`, `)`)
  - Increased maximum length from 63 to 150 characters
  - Added validating webhook to enforce forbidden values (`.`, `..`, `__mimir_cluster`) and prevent duplicate tenants

### Fixed

- Fixed alertmanager configuration key consistency across codebase (standardized on `alertmanager.yaml` instead of mixed `alertmanager.yml`/`alertmanager.yaml`)
- Fixed error message formatting in `ExtractAlertmanagerConfig` function

### Removed

- Remove unnecessary Grafana SSO configuration override for `role_attribute_path` and `org_attribute_path`. Any override should happen in shared-configs instead.

## [0.32.1] - 2025-06-03

### Fixed

- Fix Alloy image templating when the alloy app is running the latest version.

## [0.32.0] - 2025-06-02

### Changed

- Updated Alloy configuration (`pkg/monitoring/alloy/configmap.go` and `pkg/monitoring/alloy/templates/monitoring-config.yaml.template`):
    - Conditionally set `alloy.alloy.image.tag` in `monitoring-config.yaml.template`. The operator now explicitly sets the tag to `1.8.3` if the deployed `alloy-metrics` app version is older than `0.10.0`. For `alloy-metrics` app versions `0.10.0` or newer, the image tag will rely on the Alloy Helm chart's defaults or user-provided values, facilitating easier Alloy image updates via the chart.
    - Adjusted indentation for `AlloyConfig` in `monitoring-config.yaml.template` from `indent 8` to `nindent 8`.
- Improve Mimir Datasource configuration (https://github.com/giantswarm/giantswarm/issues/33470)
  - Enable medium level caching (caching of `/api/v1/label/${name}/values`, `/api/v1/series`, `/api/v1/labels` and `/api/v1/metadata` for 10 minutes)
  - Enable incremental querying (only query new data when refreshing dashboards)

### Removed

- Remove old mimir datasource on all installations.

## [0.31.0] - 2025-05-15

### Changed

- Unify finalizer logic accross controllers
- We decided to disable the alerting tab in the Shared Org to prevent customers from messing with our alerts so we need to open the alert in orgID = 2 (i.e. the Giant Swarm organization).

### Removed

- Remove deprecated slackAPIURL property.

## [0.30.0] - 2025-05-14

### Removed

- Remove crds template as the CRDs are now deployed via management-cluster-bases (https://github.com/giantswarm/management-cluster-bases/pull/232)

### Changed

- Grafana API client is now generated on every requests to support grafana secret changes and allows for better mc-bootstrap testing (https://github.com/giantswarm/giantswarm/issues/32664)
- Updated alertmanager's inhibitions, getting rid of vintage-specifics.
- Clean up old teams and unused inhibitions.

## [0.29.0] - 2025-05-05

### Changed

- Switch alloy-metrics secret from env variables to alloy `remote.kubernetes.secret` component to support secret changes without having to terminate pods.

## [0.28.0] - 2025-04-29

### Fixed

- Fix alertmanager configuration to not drop alerts when stable-testing management cluster's default apps are failing.

### Removed

- Remove alloy-rules deletion code which is no longer needed since the last release.
- Remove PodSecurityPolicy.

## [0.27.0] - 2025-04-24

### Removed

- Clean up alloy-rules app and configmap because rules are loaded by alloy-logs and alloy-metrics.

## [0.26.1] - 2025-04-23

### Fixed

- Fix golangci-lint v2 problems.

## [0.26.0] - 2025-04-23

### Added

- Add validation webhook to validate the alertmanager config before it is send to the alertmanager.

### Fixed

- Ensure support for loading Prometheus Rules in the Mimir Ruler from workload clusters is only enabled for observability-bundle version 1.9.0 and above (extra query matchers have been added in alloy 1.5.0).

## [0.25.0] - 2025-04-22

### Added

- Add support for loading Prometheus Rules in the Mimir Ruler from workload clusters.

### Changed

- Load Prometheus Rules in the Mimir Ruler via Alloy Metrics instead of Alloy Rules on management clusters.

### Removed

- Remove loading of Prometheus Rules for logs into the Loki Ruler via Alloy Rules as it is now managed by Alloy Logs.

## [0.24.0] - 2025-04-15

### Changed

- Update Silence link in notification-template to point to the new GitOps approach.
- Add `helm.sh/resource-policy: keep` annotation on the grafana organization CRD to prevent it's deletion.

## [0.23.2] - 2025-04-07

### Fixed

- Fix alloy-rules templating by quoting the tenant label.

## [0.23.1] - 2025-04-07

### Fixed

- Fix `alloy-rules` app version flag rename forgotten after review.

## [0.23.0] - 2025-04-07

### Added

- Add multi-tenancy support to alerting and recording rules loading by setting up the alloy-rules config.
- Add validation script using amtool to validate alertmanager config works.

### Fixed

- Make sure we shard alloy-metrics based on all metrics for all tenants and not for the giantswarm tenant only.

## [0.22.1] - 2025-03-25

### Fixed

- Fix alloy-metrics sharding after we renamed `prometheus.remote_write.default` to `prometheus.remote_write.giantswarm` in alloy config.

## [0.22.0] - 2025-03-24

### Added

- Add multi-tenancy support to alertmanager config loading.

### Changed

- updated run-local.sh to port-forward mimir alertmanager

## [0.21.1] - 2025-03-24

### Fixed

- Set default resources for alloy-metrics only when VPA is enabled.

## [0.21.0] - 2025-03-24

### Added

- Add multi-tenancy support to alloy remote write by creating a custom remote-write section per tenant defined in Grafana Organization CRs.
- Add pod and service monitor discovery of both the old giantswarm team label and the new tenant label.

### Changed

- Fine-tune alloy-metrics resource usage configuration to avoid causing issues for customer workload and cluster tests.

## [0.20.0] - 2025-03-18

### Changed

- Send `severity: page` alerts for Tenet to Opsgenie instead of Slack

## [0.19.4] - 2025-03-14

### Changed

- Revert caching tuning for configmaps and pods because it was causing api false answers.

## [0.19.3] - 2025-03-13

### Changed

- Stop caching helm secrets in the operator to reduce resource usage.
- Cache only the dashboards configmap in the operator to reduce resource usage.
- Cache only the alertmanager and grafana pods in the operator to reduce resource usage.

### Removed

- Remove cleanup code for Mimir Alertmanager anonymous tenant's configuration.
- Remove cleanup code for Mimir Ruler anonymous tenant's rules.

## [0.19.2] - 2025-03-10

### Changed

- Switch mimir default tenant from `anonymous` to `giantswarm` once again.
- Replace deprecated update datasource by id with update datasource by uid Grafana API call.

## [0.19.1] - 2025-03-06

### Changed

- Revert tenant switch and clean up giantswarm tenant

## [0.19.0] - 2025-03-06

### Added

- Add cleanup for Mimir Alertmanager anonymous tenant's configuration.
- Add cleanup for Mimir Ruler anonymous tenant's rules.

### Fixed

- Fix default read tenant to anonymous to ensure grafana rules pages work until the tenant switch is released.

## [0.18.0] - 2025-03-05

### Changed

- Use smaller dockerfile to reduce build time as ABS already generates the go binary.
- Read metrics from both anonymous and giantswarm tenant at once.
- Refactor hardcoded tenant values to prepare the switch from the anonymous to the giantswarm tenant.
- Switch the alerting component from the anonymous to the giantswarm tenant.
- Add Grafana url when there's no dashboard in the alert notification template.

## [0.17.0] - 2025-02-25

### Changed

- update the notification template to take into account the changes in the alert annotations
  - `runbook_url` is now the full url to the runbook
  - `dashboardUid` is now split between `__dashboardUid__` and `dashboardQueryParams`.

## [0.16.0] - 2025-02-20

### Changed

- update the notification template to take into account the new alert annotations
  - `opsrecipe` => `runbook_url`
  - `dashboard` => `dashboardUid`
- improve alert names in opsgenie by:
  - removing the service name if is is not needed
  - removing the cluster-id if the alert targets the installation

## [0.15.0] - 2025-02-10

### Removed

- Clean up `Shared org` specific code that is not needed anymore since we moved the organization declaration to a custom resource (https://github.com/giantswarm/roadmap/issues/3860).

## [0.14.0] - 2025-02-10

### Changed

- Configure Alloy-metrics `sample_age_config` so that alloy does not indefinitely retry to send old and rejected samples.

## [0.13.3] - 2025-02-10

### Changed

- Updated the notFound method to match error using runtime.APIError type and the status code
- Update Grafana pod predicate to not trigger on pod deletion
- Ensure organization is created before proceeding with datasources and sso settings
- Remove error handling when the organization name is already taken, this is handled by the Grafana API

### Fixed

- Fix `failed to find organization with ID: 0` error when creating a new organization
- Fix `getOrgByIdForbidden` error when creating a new organization
- Fix race condition when switching organization in Grafana client by using WithOrgID method

## [0.13.2] - 2025-02-06

### Added

- Add datasources UID

### Changed

- improved run-local port-forward management
- Fix missing SSO settings in organizations

### Fixed

- fixed loading dashboards when they have an `id` defined

### Removed

- Remove turtle related Alertmanager configuration
- Remove Alertmanager datasource

## [0.13.1] - 2025-01-30

### Removed

- Remove deprecated code that target an older release.

## [0.13.0] - 2025-01-16

### Added

- Add Alertmanager config and templates in Helm chart (#188)

## [0.12.0] - 2025-01-15

### Changed

- Rename datasources to get rid of the olly-op part.

## [0.11.0] - 2025-01-10

### Added

- command line args to configure mimir and grafana URLs
- Support for loading dashboards in organizations

## [0.10.2] - 2024-12-17

### Added

- Add Alertmanager controller

### Changed

- Change SSO settings configuration to use the Grafana admin API instead of app user-values.

## [0.10.1] - 2024-12-12

### Fixed

- Fix grafana organization reordering.

## [0.10.0] - 2024-12-10

### Added

- Add Mimir Alertmanager datasource.
- Add tenant ids field to the grafana organization CR to be able to support multiple tenants into one organization.

### Changed

- Removed organization OwnerReference on grafana-user-values configmap, this fixes an issue where the configmap is removed when the last organization is deleted which prevent Grafana from starting.

### Fixed

- Fix grafana organization deletion

## [0.9.1] - 2024-11-21

### Fixed

- Fix exclusion check for mimir datasource to use the datasource type instead of the name.

## [0.9.0] - 2024-11-20

### Added

- Add Grafana Organization creation logic in reconciler.
- Add creation and update of Grafana organizations.
- Add configuration of the Grafana org_mapping via user-values.

### Fixed

- Disable crd installation from alloy-metrics as this is causing issues with the new v29 releases.
- Fix failing ATS tests by upgrading python testing dependencies and creating necessary secrets.

## [0.8.1] - 2024-10-17

### Fixed

- Fix `flag redefined` error

## [0.8.0] - 2024-10-17

### Added

- Add wal `truncate_frequency` configuration to alloy-metrics with a default set to 15m.
- Add grafanaOrganization CRD in helm chart.

### Changed

- Change default default monitoring agent to Alloy

## [0.7.1] - 2024-10-10

### Fixed

- [Alloy] Fix CiliumNetworkPolicy to allow Alloy to reach out to every pods in the cluster

## [0.7.0] - 2024-10-10

### Changed

- [Alloy] Enable VPA for AlloyMetrics
- Change the PromQL query used to determine the amount of head series when scaling Prometheus Agent and Alloy ([#74](https://github.com/giantswarm/observability-operator/pull/74))

### Fixed

- [Alloy] Fix an issue where monitoring agent is the configured to be the same for all clusters
- Monitoring agents: keep currently configured shards when failing to compute shards

## [0.6.1] - 2024-10-08

### Fixed

- Fix CI jobs generating new releases

## [0.6.0] - 2024-09-24

### Added

- Add manual e2e testing procedure and script.

## [0.5.0] - 2024-09-17

### Changed

- Require observability-bundle >= 1.6.2 for Alloy monitoring agent support, this is due to incorrect alloyMetrics catalog in observability-bundle

### Fixed

- Fix invalid Alloy config due to missing comma on external labels

## [0.4.1] - 2024-09-17

### Fixed

- Disable logger development mode to avoid panicking, use zap as logger
- Fix CircleCI release pipeline

## [0.4.0] - 2024-08-20

### Added

- Add tests with ats in ci pipeline.
- Add helm chart templating test in ci pipeline.
- Add support for Alloy to be used as monitoring agent in-place of Prometheus Agent. This is configurable via the `--monitoring-agent` flag.
- Add Alloy service to manage Alloy monitoring agent configuration
- Add Alloy configuration templates

### Changed

- Move GetClusterShardingStrategy to common/monitoring package
- Add query argument to QueryTSDBHeadSeries
- Removed lll golangci linter

## [0.3.1] - 2024-07-22

### Fixed

- Fix some reconcile errors (https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/reconcile#Reconciler).

## [0.3.0] - 2024-07-16

### Changed

- Delete monitoring resources if monitoring is disabled at the installation or cluster level using the giantswarm.io/monitoring label.

## [0.2.0] - 2024-06-25

### Added

- Add per cluster and installation overridable sharding strategy support for mimir-backed installations.

### Fixed

- Fix an issue where remote-write secret was not being created when head series query fails.

## [0.1.1] - 2024-06-14

### Fixed

- Fix reconciliation errors when adding or removing the finalizer on the Cluster CR.

## [0.1.0] - 2024-06-06

### Added

- Add support for mimir in remoteWrite secret creation.
- Add mimir ingress secret for basic auth creation.

## [0.0.4] - 2024-05-28

### Changed

- Do nothing if mimir is disabled to avoid deleting prometheus-meta-operator managed resources.

### Fixed

- Fix mimir heartbeat priority.

### Removed

- Finalizer on operator managed resources (configmap and secrets) as no other operator is touching them.

## [0.0.3] - 2024-05-24

### Changed

- Manage prometheus-agent configs

## [0.0.2] - 2024-04-08

### Fixed

- Fix `CiliumNetworkPolicy` to allow cluster and world access (opsgenie)

## [0.0.1] - 2024-04-08

### Added

- Initialize project and create heartbeat for the installation.

[Unreleased]: https://github.com/giantswarm/observability-operator/compare/v0.95.1...HEAD
[0.95.1]: https://github.com/giantswarm/observability-operator/compare/v0.95.0...v0.95.1
[0.95.0]: https://github.com/giantswarm/observability-operator/compare/v0.94.0...v0.95.0
[0.94.0]: https://github.com/giantswarm/observability-operator/compare/v0.93.0...v0.94.0
[0.93.0]: https://github.com/giantswarm/observability-operator/compare/v0.92.0...v0.93.0
[0.92.0]: https://github.com/giantswarm/observability-operator/compare/v0.91.0...v0.92.0
[0.91.0]: https://github.com/giantswarm/observability-operator/compare/v0.90.0...v0.91.0
[0.90.0]: https://github.com/giantswarm/observability-operator/compare/v0.89.1...v0.90.0
[0.89.1]: https://github.com/giantswarm/observability-operator/compare/v0.89.0...v0.89.1
[0.89.0]: https://github.com/giantswarm/observability-operator/compare/v0.88.0...v0.89.0
[0.88.0]: https://github.com/giantswarm/observability-operator/compare/v0.87.0...v0.88.0
[0.87.0]: https://github.com/giantswarm/observability-operator/compare/v0.86.0...v0.87.0
[0.86.0]: https://github.com/giantswarm/observability-operator/compare/v0.85.0...v0.86.0
[0.85.0]: https://github.com/giantswarm/observability-operator/compare/v0.84.1...v0.85.0
[0.84.1]: https://github.com/giantswarm/observability-operator/compare/v0.84.0...v0.84.1
[0.84.0]: https://github.com/giantswarm/observability-operator/compare/v0.83.0...v0.84.0
[0.83.0]: https://github.com/giantswarm/observability-operator/compare/v0.82.0...v0.83.0
[0.82.0]: https://github.com/giantswarm/observability-operator/compare/v0.81.0...v0.82.0
[0.81.0]: https://github.com/giantswarm/observability-operator/compare/v0.80.0...v0.81.0
[0.80.0]: https://github.com/giantswarm/observability-operator/compare/v0.79.0...v0.80.0
[0.79.0]: https://github.com/giantswarm/observability-operator/compare/v0.78.0...v0.79.0
[0.78.0]: https://github.com/giantswarm/observability-operator/compare/v0.77.0...v0.78.0
[0.77.0]: https://github.com/giantswarm/observability-operator/compare/v0.76.0...v0.77.0
[0.76.0]: https://github.com/giantswarm/observability-operator/compare/v0.75.0...v0.76.0
[0.75.0]: https://github.com/giantswarm/observability-operator/compare/v0.74.1...v0.75.0
[0.74.1]: https://github.com/giantswarm/observability-operator/compare/v0.74.0...v0.74.1
[0.74.0]: https://github.com/giantswarm/observability-operator/compare/v0.73.0...v0.74.0
[0.73.0]: https://github.com/giantswarm/observability-operator/compare/v0.72.3...v0.73.0
[0.72.3]: https://github.com/giantswarm/observability-operator/compare/v0.72.2...v0.72.3
[0.72.2]: https://github.com/giantswarm/observability-operator/compare/v0.72.1...v0.72.2
[0.72.1]: https://github.com/giantswarm/observability-operator/compare/v0.72.0...v0.72.1
[0.72.0]: https://github.com/giantswarm/observability-operator/compare/v0.71.0...v0.72.0
[0.71.0]: https://github.com/giantswarm/observability-operator/compare/v0.70.0...v0.71.0
[0.70.0]: https://github.com/giantswarm/observability-operator/compare/v0.69.0...v0.70.0
[0.69.0]: https://github.com/giantswarm/observability-operator/compare/v0.68.0...v0.69.0
[0.68.0]: https://github.com/giantswarm/observability-operator/compare/v0.67.2...v0.68.0
[0.67.2]: https://github.com/giantswarm/observability-operator/compare/v0.67.1...v0.67.2
[0.67.1]: https://github.com/giantswarm/observability-operator/compare/v0.67.0...v0.67.1
[0.67.0]: https://github.com/giantswarm/observability-operator/compare/v0.66.1...v0.67.0
[0.66.1]: https://github.com/giantswarm/observability-operator/compare/v0.66.0...v0.66.1
[0.66.0]: https://github.com/giantswarm/observability-operator/compare/v0.65.0...v0.66.0
[0.65.0]: https://github.com/giantswarm/observability-operator/compare/v0.64.0...v0.65.0
[0.64.0]: https://github.com/giantswarm/observability-operator/compare/v0.63.0...v0.64.0
[0.63.0]: https://github.com/giantswarm/observability-operator/compare/v0.62.0...v0.63.0
[0.62.0]: https://github.com/giantswarm/observability-operator/compare/v0.61.0...v0.62.0
[0.61.0]: https://github.com/giantswarm/observability-operator/compare/v0.60.0...v0.61.0
[0.60.0]: https://github.com/giantswarm/observability-operator/compare/v0.59.2...v0.60.0
[0.59.2]: https://github.com/giantswarm/observability-operator/compare/v0.59.1...v0.59.2
[0.59.1]: https://github.com/giantswarm/observability-operator/compare/v0.59.0...v0.59.1
[0.59.0]: https://github.com/giantswarm/observability-operator/compare/v0.58.0...v0.59.0
[0.58.0]: https://github.com/giantswarm/observability-operator/compare/v0.57.1...v0.58.0
[0.57.1]: https://github.com/giantswarm/observability-operator/compare/v0.57.0...v0.57.1
[0.57.0]: https://github.com/giantswarm/observability-operator/compare/v0.56.0...v0.57.0
[0.56.0]: https://github.com/giantswarm/observability-operator/compare/v0.55.0...v0.56.0
[0.55.0]: https://github.com/giantswarm/observability-operator/compare/v0.54.0...v0.55.0
[0.54.0]: https://github.com/giantswarm/observability-operator/compare/v0.53.0...v0.54.0
[0.53.0]: https://github.com/giantswarm/observability-operator/compare/v0.52.0...v0.53.0
[0.52.0]: https://github.com/giantswarm/observability-operator/compare/v0.51.2...v0.52.0
[0.51.2]: https://github.com/giantswarm/observability-operator/compare/v0.51.1...v0.51.2
[0.51.1]: https://github.com/giantswarm/observability-operator/compare/v0.51.0...v0.51.1
[0.51.0]: https://github.com/giantswarm/observability-operator/compare/v0.50.0...v0.51.0
[0.50.0]: https://github.com/giantswarm/observability-operator/compare/v0.49.0...v0.50.0
[0.49.0]: https://github.com/giantswarm/observability-operator/compare/v0.48.1...v0.49.0
[0.48.1]: https://github.com/giantswarm/observability-operator/compare/v0.48.0...v0.48.1
[0.48.0]: https://github.com/giantswarm/observability-operator/compare/v0.47.0...v0.48.0
[0.47.0]: https://github.com/giantswarm/observability-operator/compare/v0.46.2...v0.47.0
[0.46.2]: https://github.com/giantswarm/observability-operator/compare/v0.46.1...v0.46.2
[0.46.1]: https://github.com/giantswarm/observability-operator/compare/v0.46.0...v0.46.1
[0.46.0]: https://github.com/giantswarm/observability-operator/compare/v0.45.1...v0.46.0
[0.45.1]: https://github.com/giantswarm/observability-operator/compare/v0.45.0...v0.45.1
[0.45.0]: https://github.com/giantswarm/observability-operator/compare/v0.44.0...v0.45.0
[0.44.0]: https://github.com/giantswarm/observability-operator/compare/v0.43.1...v0.44.0
[0.43.1]: https://github.com/giantswarm/observability-operator/compare/v0.43.0...v0.43.1
[0.43.0]: https://github.com/giantswarm/observability-operator/compare/v0.42.0...v0.43.0
[0.42.0]: https://github.com/giantswarm/observability-operator/compare/v0.41.0...v0.42.0
[0.41.0]: https://github.com/giantswarm/observability-operator/compare/v0.40.0...v0.41.0
[0.40.0]: https://github.com/giantswarm/observability-operator/compare/v0.39.0...v0.40.0
[0.39.0]: https://github.com/giantswarm/observability-operator/compare/v0.38.0...v0.39.0
[0.38.0]: https://github.com/giantswarm/observability-operator/compare/v0.37.0...v0.38.0
[0.37.0]: https://github.com/giantswarm/observability-operator/compare/v0.36.0...v0.37.0
[0.36.0]: https://github.com/giantswarm/observability-operator/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/giantswarm/observability-operator/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/giantswarm/observability-operator/compare/v0.33.1...v0.34.0
[0.33.1]: https://github.com/giantswarm/observability-operator/compare/v0.33.0...v0.33.1
[0.33.0]: https://github.com/giantswarm/observability-operator/compare/v0.32.1...v0.33.0
[0.32.1]: https://github.com/giantswarm/observability-operator/compare/v0.32.0...v0.32.1
[0.32.0]: https://github.com/giantswarm/observability-operator/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/giantswarm/observability-operator/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/giantswarm/observability-operator/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/giantswarm/observability-operator/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/giantswarm/observability-operator/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/giantswarm/observability-operator/compare/v0.26.1...v0.27.0
[0.26.1]: https://github.com/giantswarm/observability-operator/compare/v0.26.0...v0.26.1
[0.26.0]: https://github.com/giantswarm/observability-operator/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/giantswarm/observability-operator/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/giantswarm/observability-operator/compare/v0.23.2...v0.24.0
[0.23.2]: https://github.com/giantswarm/observability-operator/compare/v0.23.1...v0.23.2
[0.23.1]: https://github.com/giantswarm/observability-operator/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/giantswarm/observability-operator/compare/v0.22.1...v0.23.0
[0.22.1]: https://github.com/giantswarm/observability-operator/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/giantswarm/observability-operator/compare/v0.21.1...v0.22.0
[0.21.1]: https://github.com/giantswarm/observability-operator/compare/v0.21.0...v0.21.1
[0.21.0]: https://github.com/giantswarm/observability-operator/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/giantswarm/observability-operator/compare/v0.19.4...v0.20.0
[0.19.4]: https://github.com/giantswarm/observability-operator/compare/v0.19.3...v0.19.4
[0.19.3]: https://github.com/giantswarm/observability-operator/compare/v0.19.2...v0.19.3
[0.19.2]: https://github.com/giantswarm/observability-operator/compare/v0.19.1...v0.19.2
[0.19.1]: https://github.com/giantswarm/observability-operator/compare/v0.19.0...v0.19.1
[0.19.0]: https://github.com/giantswarm/observability-operator/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/giantswarm/observability-operator/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/giantswarm/observability-operator/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/giantswarm/observability-operator/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/giantswarm/observability-operator/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/giantswarm/observability-operator/compare/v0.13.3...v0.14.0
[0.13.3]: https://github.com/giantswarm/observability-operator/compare/v0.13.2...v0.13.3
[0.13.2]: https://github.com/giantswarm/observability-operator/compare/v0.13.1...v0.13.2
[0.13.1]: https://github.com/giantswarm/observability-operator/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/giantswarm/observability-operator/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/giantswarm/observability-operator/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/giantswarm/observability-operator/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/giantswarm/observability-operator/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/giantswarm/observability-operator/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/giantswarm/observability-operator/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/giantswarm/observability-operator/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/giantswarm/observability-operator/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/giantswarm/observability-operator/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/giantswarm/observability-operator/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/giantswarm/observability-operator/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/giantswarm/observability-operator/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/giantswarm/observability-operator/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/giantswarm/observability-operator/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/giantswarm/observability-operator/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/giantswarm/observability-operator/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/giantswarm/observability-operator/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/giantswarm/observability-operator/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/giantswarm/observability-operator/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/giantswarm/observability-operator/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/giantswarm/observability-operator/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/giantswarm/observability-operator/compare/v0.0.4...v0.1.0
[0.0.4]: https://github.com/giantswarm/observability-operator/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/giantswarm/observability-operator/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/giantswarm/observability-operator/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/giantswarm/observability-operator/releases/tag/v0.0.1
