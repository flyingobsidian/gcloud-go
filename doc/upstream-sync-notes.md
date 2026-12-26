# Upstream sync notes

Notes on gcloud-python release-notes items whose upstream implementation does
not translate to gcloud-go changes, or is served by an existing gcloud-go
feature. Recording them here keeps the "Sync ..." tracking issues actionable
by making it clear when a checkbox needs no code change.

## Kubernetes Engine 569.0.0–581.0.0 (#1809)

- **Bundled `kubectl` version updates** in 569.0.0, 574.0.0, 576.0.0, and
  579.0.0 — gcloud-go does not bundle `kubectl`; users install it separately
  (`gcloud components install kubectl` is a Python-only surface). These
  version bumps do not apply.
- **New flags on `gcloud container clusters {create,create-auto,update,upgrade}`
  and `gcloud container node-pools {create,update}`** across 569.0.0–581.0.0:
  `--enable-slice-controller`, `KCP_VPA` in `--logging`, node config
  `nodeVfioConfig`/`diskIoScheduler`, `--control-plane-soak-duration`,
  `--managed-otel-scope`, `--image`/`--image-project`,
  `stack-type` in `--additional-node-network`, `--dataplane-optimization-mode`,
  `--maintenance-window-duration`, `--enable-agent-sandbox`,
  `--add-maintenance-exclusion-until-end-of-support` /
  `--remove-maintenance-exclusion-until-end-of-support`,
  `--node-creation-mode`, `--enable-secret-sync`,
  `--enable-secret-sync-rotation`, `--secret-sync-rotation-interval`.
  gcloud-go's `container clusters` and `container node-pools` `create`/`update`
  commands accept a full `container.Cluster` / `container.NodePool` body via
  `--config-file`, so every one of these fields is already reachable today
  (set the corresponding proto field in the YAML/JSON payload).
- **Autoscaling settings overwrite fix on `gcloud container clusters update`**
  (577.0.0) — Python-side regression in argument merging; gcloud-go's update
  applies the `ClusterUpdate` body straight through, so the merge bug does
  not exist.
- **Release-channel `None` deprecation on `gcloud container clusters
  create/update`** (573.0.0) — a Python-side argparse choices deprecation
  notice. gcloud-go passes `releaseChannel.channel` through from
  `--config-file` and does not maintain its own enum.
- **`gcloud container clusters upgrade` and
  `create-auto` Python-level surfaces** — gcloud-go does not expose these
  as separate commands; `upgrade` is done by supplying `desiredMasterVersion`
  or `desiredNodeVersion` in the `ClusterUpdate` body on
  `container clusters update`, and Autopilot clusters are created by setting
  `autopilot.enabled: true` in the `Cluster` body on
  `container clusters create`.
- **`--control-plane-soak-duration` + `gcloud container clusters
  complete-control-plane-upgrade` promoted to GA** (576.0.0) — the
  `complete-control-plane-upgrade` command is now wired to the container v1
  API in `internal/cli/container_clusters.go`. The soak-duration knob is passed
  through the `ClusterUpdate` body on `container clusters update`.

## Kpt 575.0.0–579.0.0 (#1808)

- **kpt binary bump to v1.0.0-beta.64** (575.0.0) and **v1.0.0-beta.67**
  (579.0.0) — the `kpt` binary is bundled separately by the Python
  Google Cloud CLI's component installer; gcloud-go does not bundle kpt, so
  these upstream version bumps do not apply. Users who need `kpt` install it
  from the [kpt release channel](https://github.com/kptdev/kpt/releases)
  directly.

## Google Cloud CLI 569.0.0–580.0.0 (#1806)

- **Bundled Python / Windows / macOS Virtualenv version bumps** — gcloud-go is
  a native Go binary, so upstream Python, Virtualenv, pyOpenSSL and
  cryptography version bumps (569.0.0, 570.0.0, 572.0.0, 573.0.0, 575.0.1,
  576.0.0, 578.0.0) do not apply.
- **Bundled PuTTY updates on Windows** (569.0.0, 570.0.0, 571.0.0) — gcloud-go
  uses the operating system's OpenSSH client for `gcloud compute ssh`/`scp`,
  so PuTTY packaging changes do not apply.
- **PY 3.14 `gcloud compute scp` slowness with `--tunnel-through-iap`**
  (571.0.0) — the Python-only regression does not apply to the Go
  implementation.
- **`gcloud init` crash when Enterprise Certificate Proxy (ECP) binaries are
  missing** (578.0.0) — ECP is not implemented in gcloud-go, so the crash
  path does not exist.
- **Google Compute Engine residency detection fix** (580.0.0) — gcloud-go's
  metadata-server detection does not exhibit the Python latency regression.
- **Regional Access Boundary (RAB) native caching in auth** (570.0.0) —
  gcloud-go does not implement RAB yet; the caching change will be revisited
  when RAB support lands.
- **Cloud CLI remote MCP server** (576.0.0) — a new server surface, tracked
  separately if/when it is prioritised for gcloud-go.
- **`--reservation-affinity=any-reservation-then-fail` on
  `gcloud container clusters node-pools create`** (575.0.0) — `gcloud-go`
  builds the `container.NodePool` body from `--config-file`, so users can
  already set `config.reservationAffinity.consumeReservationType:
  ANY_RESERVATION_THEN_FAIL` today. No CLI change needed.

## BigQuery `bq` CLI 570.0.0–581.0.0 (#1762)

The 25 upstream release-notes items in #1762 all target the standalone
`bq` binary that ships in `platform/bq/` inside the Python Google Cloud
CLI (a separate Python CLI written on top of the BigQuery REST API and
distributed via the `bq` component). gcloud-go's own `bq` command is a
distinct surface that only wraps the BigQuery Migration API
(`bq migration-workflows …`), so none of these items translate to
gcloud-go code:

- Reservation-assignment additions (`bq ls|show --reservation_assignment`
  `precedence`/`condition` fields, the `AUTOMATIC_MATERIALIZED_VIEW_REFRESH`
  job type, `principal` field, `NoneType` handling fix, short-ID parsing
  fix, custom assignment name, `--alpha=reservation_groups` removal) —
  all on the Python `bq mk|show|ls|rm --reservation_group|
  --reservation_assignment` surface which gcloud-go does not implement.
- `bq rm --connection -f/--force`, `--s3_service_directory_service` on
  AWS connections — Python `bq --connection` surface only.
- `--nouse_google_auth` config-reading fix, `--oauth_access_token`
  `bq init` gating, `--gcloud_config_cache`, `--label` on `bq cp|extract|load`,
  fractional-second `bq show` fix, `stderr`/`stdout` routing fix, container
  concurrency in `bq show --routine`, table/dataset identifiers of the form
  `project.catalog.namespace.table` / `catalog.namespace`, row-access-policy
  `bq show|rm` support, `absl` version bump — all internal to the Python
  `bq` CLI.
- User-agent tweaks (predefined labels, execution-environment info, agent
  information, command format), and updated help text for global flags —
  Python `bq` CLI packaging only.

If a native Go implementation of the `bq` CLI is prioritised for
gcloud-go, this issue can be re-scoped or split into follow-up feature
requests. Nothing to port for the migration-workflows surface we do have.

## Certificate Authority Service 588.0.0 (#1916)

`--key-algorithm` on `gcloud privateca certificates create` is implemented
together with the `--generate-key` / `--key-output-file` group it belongs
to (gcloud-go previously took the key only from `--config-file`). With
`--generate-key`, gcloud-go generates an `rsa-2048` (default), `rsa-3072`,
`rsa-4096`, `ec-p256` or `ec-p384` key pair, writes the private key as a
traditional OpenSSL PEM (PKCS#1 / SEC 1) to `--key-output-file` with mode
0400 and Python's key-export warning, and sets `config.publicKey` (PEM) on
the `--config-file` body, which still supplies the subject and X.509
configuration.

## Cloud API Gateway 585.0.0 (#1917)

`--enable-streaming` on `gcloud api-gateway gateways create` is implemented:
it sets `streamingMode: STREAMING_MODE_ENABLED` on the `--config-file` body
(the field is immutable, so `gateways update` has no such flag). When the
flag is omitted the body's own `streamingMode`, if any, is sent unchanged.

## Access Context Manager 583.0.0 (#1918)

`gcloud access-context-manager lookup-configured-perimeter --resource=...`
is implemented on the v1 API (`projects|folders/*:lookupConfiguredServicePerimeter`),
with Python's `projects/`/`folders/` validation and its four-line
`SERVICE_PERIMETER` / `RESTRICTED_RESOURCE` / `..._DRY_RUN` display when
`--format` is not given.

## Cloud Alerting 589.0.0 (#1919)

`gcloud monitoring alerts` (GA in 589.0.0) is implemented: `list` sends
`--filter` and `--sort-by` to the API as `filter`/`orderBy` and, like
Python, fetches a single page of `--page-size` (default 1000) alerts, with
`--limit` and `--uri` applied client-side; `describe` accepts a short alert
id or `projects/P/alerts/ID`. Both default to YAML output.

## Cloud Backup DR 584.0.0–585.0.0 (#1920)

The new `backup-dr auto-protection-policies`, `auto-protection-bindings`,
`applied-auto-protection-policies` and `binding-matching-resources` groups
are alpha/beta-only in gcloud-python and their resources exist only in the
`backupdr/v1beta` API (the `v1` Go client has no auto-protection methods).
As with #1769 below, gcloud-go's `backup-dr` groups are still "not yet
implemented" stubs, so these groups should land with the real `backup-dr`
implementation rather than as further stubs.

## Cloud Bigtable 583.0.0–588.0.0 (#1921)

The alpha restored-table flags on `gcloud bigtable tables restore` are
implemented: `--deletion-protection` / `--no-deletion-protection`,
`--enable-automated-backup` (the default 7d retention / 1d frequency policy)
and `--automated-backup-retention-period` / `--automated-backup-locations`
(retention defaults to 7d, no explicit frequency). They are sent as
`RestoreTableRequest.table` with an `updateMask` of `deletion_protection`
and/or `automated_backup_policy`, as in gcloud-python. The hidden
`--automated-backup-keep-hot-duration` flag is not ported.

The release-note bullets (Go/CVE rebuilds of the `cbt` emulator and
micro-precision timestamp support) concern the Python SDK's bundled `cbt`
and Bigtable emulator components, which gcloud-go does not ship.

## Cloud Build 587.0.0 (#1922)

`--worker-release` on `gcloud builds worker-pools create|update` is
implemented: it sets `privatePoolV1Config.workerConfig.workerRelease` on the
`--config-file` body, and `update` adds
`privatePoolV1Config.workerConfig.workerRelease` to the update mask unless
the mask already covers `privatePoolV1Config`. `--worker-release` on
`gcloud builds submit` (`options.workerRelease`) is not added because
gcloud-go's `builds submit` is still a "not yet implemented" stub; it should
land with the `submit` implementation.

## Cloud Composer 583.0.0–589.0.0 (#1923)

All items are implemented:

- **`storage dags|data|plugins export` skip objects outside `--destination`**
  (589.0.0) — objects whose names resolve (after `..` segments and existing
  symlinks) outside the destination directory are skipped with Python's
  `WARNING: Skipping export of [gs://...] ...` message.
- **`environments hibernate` / `environments resume`** (583.0.0, alpha/beta)
  — call the Composer v1beta1 `Hibernate`/`Resume` methods (absent from
  v1). Without `--async` they wait for the operation with Python's
  `Waiting for [ENV] to be hibernated|resumed with [OP]...done.` line; with
  `--async` they print the update-in-progress line and the operation.
- **`--enable-development-mode` on `environments create`** (583.0.0) — sets
  `mode: DEVELOPMENT` on the `--config-file` body.

## Cloud DNS 589.0.0 (#1924)

- **`gcloud dns outbound-endpoints create|delete|describe|list|update`** is
  implemented on the DNS v1 API, with gcloud-python's network/subnetwork
  short-name expansion, labels flags, delete confirmation, `--async`,
  JSON default output for create/update, the NAME/ENDPOINT_IP/NETWORK/
  SUBNETWORK/DESCRIPTION list table, and `--endpoint-mode` (only
  `regional` selects `dns.LOCATION.rep.googleapis.com`).
- **`--outbound-endpoints` on `dns managed-zones create|update` and
  `dns policies create|update`** — gcloud-go's commands take the full
  `ManagedZone` / `Policy` body from `--config-file`; set
  `forwardingConfig.outboundEndpoints[].name` or
  `alternativeNameServerConfig.outboundEndpoints[].name` there.

## Cloud Dataflow 585.0.0 (#1925)

- **`--additional-pipeline-options` on `dataflow jobs run`** is implemented
  and sent as `environment.additionalPipelineOptions`. The Go client's
  classic-template `RuntimeEnvironment` lacks that field, so when the flag
  is given `templates.create` is issued over REST with the field added;
  otherwise the typed client is used as before. (`flex-template run`
  already had the flag.) gcloud-go's `jobs run` has no `--update`, so
  Python's `--update` / `--additional-pipeline-options` conflict check
  does not apply.
- **`dataflow config-store-settings create|delete|describe|list|resolve`**
  — alpha-only in gcloud-python (organization/folder-scoped); not ported,
  in line with other alpha-only groups (see #1914).

## Cloud Dataplex 587.0.0–588.0.0 (#1926)

- **`gcloud dataplex data-products`** (GA in 588.0.0) is implemented on the
  Dataplex v1 API: `create|update|delete|describe|list`, the four IAM
  commands, and `data-assets create|update|delete|describe|list`.
  `--access-groups` takes gcloud-python's JSON strings (snake_case keys,
  unknown keys rejected, `id` required); updates send only the flags given
  in the update mask, labels use the update/remove/clear diff, and the
  create/update/delete commands print the declarative
  `... request issued for: [ID]` / `Waiting for operation [...]` lines
  (resources are printed after create/update only with `--format`). The
  upstream `get` → `describe` rename needs no change; gcloud-go only ever
  had `describe`.
- **`gcloud dataplex dbt` promoted to GA** (587.0.0) — the group holds only
  `dbt metadata-jobs create`, which builds a Dataplex metadata job; gcloud-go's
  `dataplex metadata-jobs` is still a stub (#541), so `dbt` should land with
  that implementation.

## Cloud Dataproc 587.0.0 (#1927)

As with #1775, gcloud-go's `dataproc clusters create/update` and
`dataproc workflow-templates set-managed-cluster` take the full `Cluster` /
`ManagedCluster` body via `--config-file` / `--source`, and every field the
new flags populate is exposed by `google.golang.org/api/dataproc/v1`, so no
new CLI flags are needed:

- **`--multizone`** (GA) on `clusters create` and `workflow-templates
  set-managed-cluster` — Python leaves `gceClusterConfig.zoneUri` empty and
  sets `gceClusterConfig.multiZoneConfig.targetShape: ANY`. Set both in the
  payload.
- **`--master-flexible-config`, `--worker-flexible-config`,
  `--secondary-worker-flexible-config`** (alpha/beta) on `clusters create`,
  `clusters update` (worker/secondary-worker only) and `workflow-templates
  set-managed-cluster` — populate `config.masterFlexibleConfig`,
  `config.workerFlexibleConfig` and `config.secondaryWorkerFlexibleConfig`
  (`FlexibleInstanceGroupConfig`: `numInstances`, `coreCount`,
  `hardwareClass`, `bootDiskSizeGb`) in place of the corresponding
  `InstanceGroupConfig`, with `zoneUri` left empty. Python's client-side
  conflict checks between the flexible-config flags and the standard
  machine-type/accelerator flags have no equivalent because gcloud-go has no
  such flags; the API validates the payload.

## Cloud Filestore 585.0.0–587.0.0 (#1928)

- **`psc-requested-ip-address` key on `--network`** for `filestore instances
  create` (585.0.0) is implemented. `--network` is now parsed as gcloud-python's
  v1 dict (`name`, `reserved-ip-range`, `connect-mode`, `address-mode`,
  `psc-endpoint-project`, `psc-requested-ip-address`), building
  `NetworkConfig` as `MakeNetworkConfig` does, with `connect-mode` defaulting
  to `DIRECT_PEERING` and the PSC keys populating `pscConfig`. Previously the
  whole flag value was sent as the network name; a bare value without `=` is
  still accepted as the name.
- **`--network` optional on `gcloud beta filestore instances create`**
  (587.0.0) — gcloud-go's `--network` has always been optional (the instance
  can also come from `--config-from-file`), so no change is needed.

## Cloud Firestore 584.0.0–589.0.0 (#1929)

- **`gcloud firestore change-streams` promoted to beta (584.0.0) and GA
  (589.0.0)** — implemented as `firestore change-streams
  create|delete|describe|list` on the Firestore Admin v1 API. `create` takes
  `--database-scope` or `--collection-group-scope` (one required) and
  `--retention` (default `7d`, 1–7 whole days, sent as seconds); `delete`
  prompts and accepts `--etag`. As in gcloud-python, `create` and `delete`
  print nothing unless `--format` is given, and `list` returns a single page.
- **Search configuration options promoted to GA on `gcloud firestore indexes
  composite create`** (584.0.0) — gcloud-go's `indexes composite create`
  takes the full `Index` body via `--config-file`, and the Go client exposes
  `fields[].searchConfig` and `searchIndexOptions`, so search indexes can
  already be created from the payload. Python's client-side check that
  `--search-index-options` needs a `search-config` field is left to the API.

## Cloud IAM 585.0.0–588.0.0 (#1930)

- **`gcloud iam workforce-pools subjects revoke-sessions`** (588.0.0) is
  implemented, together with the existing GA `subjects delete` and
  `subjects undelete` commands so the `subjects` group is complete. All three
  take `SUBJECT` (an ID with `--location` and `--workforce-pool`, or a full
  `locations/…/subjects/…` name), wait on the subject operation unless
  `--async`, and print gcloud-python's declarative
  `Request issued for:` / `Waiting for operation` messages; `delete` prints
  `Deleted workforce pool subject [ID].` and nothing on stdout.
- **`enabled-for-users-groups` value of `--scim-usage` promoted to GA on
  `gcloud iam workforce-pools providers`** (585.0.0) — gcloud-go's
  `providers create|update` take the full `WorkforcePoolProvider` body via
  `--config-file`, and the Go client's `scimUsage` accepts
  `ENABLED_FOR_USERS_GROUPS`, so no change is needed.
- **`gcloud iam workforce-pools providers scim-tenants get-iam-policy` /
  `set-iam-policy`** — alpha-only in gcloud-python; gcloud-go has no
  `scim-tenants` group, so these are not ported (see #1914).

## Cloud Identity-Aware Proxy 587.0.0 (#1931)

- **`gcloud iap tcp get-iam-policy|set-iam-policy|add-iam-policy-binding|remove-iam-policy-binding`**
  (alpha/beta) are implemented. `--resource-type=cloud-run` is required, with
  optional `--region` and `--service` or `--instance` (region required with
  either). The resource is
  `projects/PROJECT_NUMBER/iap_tunnel/cloudRun[/locations/REGION[/services/S|/instances/I]]`
  (the project number is looked up as in Python). Set/add/remove print
  `Updated IAM policy for iap tcp iam resource [NAME].`; add/remove print no
  policy unless `--format` is given, as Python returns nothing. Conditions
  use gcloud-go's usual `--condition-expression` / `--condition-title` /
  `--condition-description` flags, as on the `dest-groups` IAM commands.

## Cloud Key Management Service 583.0.0–589.0.0 (#1932)

- **`gcloud kms keyrings delete`** is implemented: it deletes
  `projects/P/locations/L/keyRings/KEYRING` (or a full name) with
  `--location`, and like gcloud-python's `DeleteCommand` it neither waits on
  the returned operation nor prints anything unless `--format` is given.

## Cloud Managed Kafka 584.0.0 (#1933)

- **`--public-cluster` and `--allowed-source-ip-ranges` promoted to GA on
  `managed-kafka clusters create` and `update`** — implemented (with
  `--no-public-cluster`), populating
  `gcpConfig.accessConfig.publicClusterConfig.allowedSourceIpRanges` on top
  of the `--config-file` body. Validation follows
  `MapSubnetsToNetworkConfig` (create: ranges require `--public-cluster` and
  vice versa) and `PrepareUpdateWithPublicCluster` (update:
  `--no-public-cluster` clears the config and rejects ranges; ranges imply
  enabling). On update, `gcpConfig.accessConfig.publicClusterConfig` is
  appended to the update mask, and the flags alone are enough to run
  `update` without `--config-file`.

## Cloud Managed Lustre 587.0.0 (#1934)

gcloud-go's `lustre instances` and `lustre operations` commands are still
"not yet implemented" stubs (`internal/cli/lustre.go`): there is no generated Lustre
client in `google.golang.org/api` (still absent at v0.307.0), which is why
#1257 was closed unimplemented. As with Backup DR (#1920), the 587.0.0
changes should land with a real `lustre` implementation rather than as more
stubs:

- **`lustre instances directory-policies create|delete|describe|list`**
  (promoted to GA) and **`lustre instances mirrors
  create|delete|describe|list|update`** (alpha).
- **`--target-version`, `--region`, `--key-ring` on `instances create`** and
  **`--target-version`, `--region`, `--clear-placement-policy` on `instances
  update`**, plus the `--location` value-type change on the instances
  commands.

## Cloud Memorystore 584.0.0–585.0.0 (#1935)

- **Memorystore token auth promoted to GA** (585.0.0) — implemented
  `memorystore instances create-token-auth-user INSTANCE --token-auth-user`,
  `instances token-auth-users create-auth-token|delete|describe|list` and
  `instances token-auth-users auth-tokens delete|describe|list`, on the same
  REST endpoint as the rest of gcloud-go's `memorystore` surface. Resources
  are given as IDs with `--location` / `--instance` / `--token-auth-user`, or
  as full names; mutations print the declarative
  `Request issued for:` / `Waiting for operation` messages and wait unless
  `--async`, and `token-auth-users delete` takes `--force` and `--request-id`.
  `--authorization-mode=token-auth` on `instances create|update` needs no
  flag: both take the full `Instance` body via `--config-file`, so set
  `authorizationMode: TOKEN_AUTH` there.
- **`--tags` on `gcloud redis instances create`** (584.0.0) is implemented as
  a `KEY=VALUE` map sent as `Instance.tags`.
- **`--tags` on `gcloud memcache instances create`** (585.0.0) — gcloud-go's
  `memcache instances create` takes the full `Instance` body via
  `--config-file`, and the Go client exposes `tags`, so no flag is needed.

## Cloud Observability 586.0.0 (#1936)

- **`gcloud observability buckets create` and `update`** (586.0.0) are
  implemented on the Observability v1 API, along with `buckets describe` and
  `list` (also promoted to GA), which gcloud-go did not have before. `create`
  and `update` take `--display-name`, `--description` and
  `--cmek-settings-kms-key` (`update` also takes `--clear-cmek-settings`),
  wait on the operation unless `--async`, and print the declarative
  `Create request issued for:` / `Request issued for:` messages; `create`
  prints `Created bucket [ID].` and nothing on stdout, and `update`
  read-modify-writes the bucket with a mask of the given fields, then prints
  the updated bucket. `list` takes `--show-deleted`.
- **Observability commands promoted from beta to GA** — gcloud-go does not
  split tracks. The `buckets datasets` (plus `links` and `views`) and
  `settings` groups are not yet ported.

## Cloud On Demand Scanning 588.0.0 (#1937)

- **Extraction library migrated to osv-scalibr, with dynamic linking
  support** (588.0.0) — this changes gcloud-python's separately installed
  `local-extract` component, which `artifacts docker images scan` shells out
  to. gcloud-go does not ship that component: its `scan` does its own local
  package extraction (`extractLocalPackages` in `internal/cli/artifacts.go`, which
  runs the image with Docker) or skips it with `--remote`, and then calls the
  same On-Demand Scanning `analyzePackages` API. No change is needed.

## Cloud Pub/Sub 583.0.0–589.0.0 (#1938)

- **`--bigtable-use-row-key-schema`, `--bigtable-key-fields` and
  `--bigtable-delimiter` on `pubsub subscriptions create` / `update`**
  (alpha/beta) — gcloud-go's `subscriptions create` and `update` take the
  full `Subscription` body via `--config-file`, and the Go client exposes
  `bigtableConfig.columnFamilyMapping`, so no new flags are needed. Set
  `columnFamilyMapping.rowKeySchema: {}` for `--bigtable-use-row-key-schema`,
  or `columnFamilyMapping.delimitedKey.keyFields` (plus optional
  `delimitedKey.delimiter`, a base64-encoded bytes field) for
  `--bigtable-key-fields` / `--bigtable-delimiter`. Python's client-side
  checks (row-key schema excludes key fields/delimiter; delimiter requires key
  fields) are left to the API.
## Cloud Resource Manager 588.0.0 (#1939)

- **`--recommend` on `gcloud beta projects delete` and `remove-iam-policy-binding`
  no longer has any effect** — gcloud-python keeps the flag (an `ArgBoolean`,
  default false) only so existing invocations still parse. gcloud-go never
  implemented the change-risk recommendations; it now accepts `--recommend`
  with the same `true|yes|false|no` validation on both commands and ignores
  it, so scripts written against the beta track run unchanged.
## Cloud Run 583.0.0–587.0.0 (#1940)

gcloud-go's `run` surface is narrower than gcloud-python's: `run deploy`
takes a core flag set, while `run services|jobs|worker-pools create|update`
and `run domain-mappings create` take the full resource body via
`--config-file`. Against that surface:

- **`--scaling-cpu-target` and `--scaling-concurrency-target` promoted to GA
  on `run deploy`, with the CPU cap lowered to 0.90** (587.0.0) — implemented
  on `run deploy` with Python's `ServiceUtilizationValue` /
  `ServiceCpuUtilizationValue` validation (0.1–0.90 for CPU, 0.1–0.95 for
  concurrency, `default` to unset, `disabled` for 0). Python's v1 path writes
  the `run.googleapis.com/scaling-*-target` template annotations; gcloud-go
  deploys through v2, which rejects `run.googleapis.com` annotations, so the
  values go to `template.scaling.cpuUtilization` / `concurrencyUtilization`.
  For `run services update`, set those fields in the `--config-file` body.
- **`type=ephemeral-disk` in `--add-volume` promoted to GA** and
  **custom `*.cloud.run` URLs on `domain-mappings create`** (586.0.0–587.0.0)
  — gcloud-go has no `--add-volume` flag; volumes (including
  `emptyDir`-backed ephemeral disks) and domain mappings are set in the
  `--config-file` body, so no change is needed.
- **Beta/alpha-only additions** — `run services ssh`, `run instances ssh`,
  `run instances dev sync`, `run instances deploy|update --use-http2` /
  `--clear-key`, `--domain` on `run deploy`, `--identity-type` /
  `--identity-certificate` / `--functional-type` on services and jobs, the
  worker-pool `--scaling` / `--scaling-cpu-target` / `--vpc-connector`
  rework, and the GPU/long-timeout jobs prompt. gcloud-go has no
  `run instances` group and does not port alpha/beta-only features (see
  #1914); the identity and worker-pool scaling fields are reachable through
  the `--config-file` bodies where the v2 API exposes them.
- **Source-level changes** — the `[Warning]` about revision-level
  `autoscaling.knative.dev` annotations, the `run.googleapis.com/build-config`
  annotation, and the source-deploy CMEK / upload-size hints apply to
  gcloud-python's v1 service printer and source deploys, neither of which
  gcloud-go implements (`run deploy` takes only `--image`).

## Cloud SQL 583.0.0–588.0.0 (#1941)

- **Routing parameters on instance creation** (588.0.0) — implemented:
  `sql instances create` now sends `x-goog-request-params:
  edition=EDITION&region=REGION` (each part only when set), built from the
  instance body as Python's `_BuildRoutingParams` does. gcloud-go has no
  `--edition` flag, so the edition comes from `settings.edition` in
  `--config-file`.
- **`cloud-sql-proxy` component bumps to 2.25.3, 2.25.4 and 2.26.0**
  (583.0.0–588.0.0) — gcloud-go does not ship the packaged Cloud SQL Proxy
  component; install the proxy separately.
- **`gcloud sql blue-green-deployments create|delete|describe|list|switchover`**
  — alpha/beta-only in gcloud-python; not ported (see #1914), although the
  `sqladmin/v1` Go client exposes the `BlueGreenDeployments` service if they
  reach GA.
- **Hidden flags and groups** (SQL Server password policy,
  `--semi-managed-patch-database-gcs-uri`, `--database-center-integration`,
  `POSTGRES_19`, `sql workload-captures`) — hidden in gcloud-python, so not
  surfaced; the instance fields can be set via `--config-file` where the v1
  API exposes them.

## Cloud Services 584.0.0 (#1942)

- **`--[no-]check-existing-usage` on `services api-keys update` and
  `delete`** (584.0.0) is implemented: both send `checkExistingUsage=CHECK`
  by default and `SKIP` with `--no-check-existing-usage` (or
  `--check-existing-usage=false`), as `get_check_existing_usage_enum` does.
- **`--clear-restrictions` removed from `api-keys update`** and **`update`
  always fetching the current key / requiring API targets** — already
  implemented under #1915.
- **Source-level changes to `services list --enabled` (v2beta, `--show-details`),
  `services enable|disable` with `catalogs/NAME`, `--folder` /
  `--organization`, and `disable --async`** — these are in gcloud-python's
  alpha/beta command classes only; the GA `list`, `enable` and `disable`
  that gcloud-go mirrors are unchanged. The hidden `services groups`,
  `policies`, `catalogs list-members`, `list-dependents` and `mcp` changes
  are likewise not surfaced.

## Cloud Storage 583.0.0–589.0.0 (#1943)

- **Server-side hash validation for resumable uploads in `storage cp`, `mv`
  and `rsync`** (589.0.0) — implemented: uploads that the Go client sends
  as a resumable session (larger than one 16 MiB chunk) carry the file's
  MD5 in the object metadata, so the server rejects a mismatch, and fail
  with `Source file size changed post-initiation.` if the file's size
  changes during the upload. `storage/enable_server_side_hash_validation`
  (default true) turns it off; `storage/check_hashes=never` drops the hash
  but keeps the size check, as Python's digesters do. Single-request
  uploads send no hash, as in Python's simple uploads.
- **`storage objects compose` validates the composed CRC32C** — implemented:
  unless `storage/check_hashes` is `never`, the sources' CRC32Cs are combined
  and compared with the new object's; on a mismatch the new object is
  deleted and the command fails with Python's `HashMismatchError` message.
  Missing source or destination hashes produce Python's warnings and skip
  the check.
- **`--page-size` on `storage operations list`** — gcloud-go's command
  already has `--page-size` (bucket-scoped via `--bucket`). Python's new
  page-size default of 100 applies only to the location-scoped
  (`projects/P/locations/L`) v2 operations listing, which gcloud-go does
  not implement.
- **Parallel composite upload digests and resumable tracker-file checks** —
  gcloud-go has no parallel composite uploads or tracker files.
- **gRPC bidi download tuning for RAPID storage, `storage/use_mrd_bidi_downloads`
  and `storage/use_nic_isolation`** — gcloud-go uses the JSON API only.
- **`storage tail` (alpha), `storage buckets encryption-keys rotate` and
  `storage buckets rapid-caches` (hidden)** — not ported.

## Cloud Tasks 587.0.0 (#1944)

No gcloud-go change is needed: every 587.0.0 addition is alpha/beta-only in
gcloud-python, and gcloud-go does not port alpha/beta-only features (see
#1914).

- **`gcloud alpha|beta tasks batch-create`** (`--tasks-from-file`,
  `--failed-tasks-file`, `--dry-run`) — alpha/beta-only; not ported.
- **`--from-file` and `--failed-tasks-file` on `tasks delete`** (and the
  optional `TASK` positional they bring) — added only to the beta/alpha
  `delete`; the GA command is unchanged.
- **Task-level retry flags (`--max-attempts`, `--max-retry-duration`,
  `--min-backoff`, `--max-backoff`, `--max-doublings`) on
  `tasks create-http-task` / `create-app-engine-task`** — registered only on
  the alpha/beta tracks. gcloud-go's task-level `tasks` commands are not
  implemented yet; the queue-level retry configuration remains settable
  through `tasks queues create|update --config-file`.

## Cloud Workstations 585.0.0–587.0.0 (#1945)

- **Regional endpoint support (`--endpoint-mode`)** (587.0.0) — implemented
  on gcloud-go's `workstations clusters create|delete|describe|list|update`
  and `workstations configs create|delete|describe|list|update|get-iam-policy|set-iam-policy`.
  The flag (or else the `regional/endpoint_mode` property) selects the
  endpoint as Python's `_ShouldUseRegionalEndpoints` does for commands
  annotated `regional_endpoint_compatibility: SUPPORTED`: `regional` always
  uses `workstations.LOCATION.rep.googleapis.com`, `regional-preferred` does
  so only for the regions with a known endpoint in 589.0.0's API map
  (asia-south1, europe-west6, us-central1, us-east1, us-east4, us-east5,
  us-west1, us-west4), and `global` or unset uses the global endpoint. The
  flag on the workstation-level commands (`workstations create|start|ssh|…`)
  will come with those commands, which are still stubs in gcloud-go.
- **`--console-base-url` on `clusters create|update`** and
  **`--disk-provisioned-iops` / `--disk-provisioned-throughput` on
  `configs create|update`** (585.0.0) — alpha/beta-only flags that set
  `consoleBaseUrl` and the hyperdisk `persistentDirectories[].gceHd`
  `provisionedIops` / `provisionedThroughput`, which exist only in the
  v1beta API. gcloud-go's commands use v1, so these are not ported.

## Cluster Director 583.0.0–588.0.0 (#1946)

- **`gcloud cluster-director` promoted to GA** (583.0.0) — implemented on
  the hypercomputecluster v1 API: `clusters create|delete|describe|list|update`,
  `operations describe` and `locations describe|list`, with the declarative
  commands' messages (`Create request issued for: [ID]`, `Waiting for
  operation [...] to complete...done.`, `Created cluster [ID].`), the
  delete confirmation prompt and `--async`. `clusters create` and `update`
  take the cluster spec from `--config` (a JSON object, or a file holding
  one; unknown fields are rejected as in `DictToMessageWithErrorCheck`),
  and `update` requires `--update-mask`, as on Python's `--config` path.
  Python's granular create/update flags (`--create-network`,
  `--create-filestores`, `--slurm-node-sets`, `--reserved-instances`,
  `--quickstart-cluster`, `--reference-architecture`, …) are not ported;
  express the same cluster in `--config`.
- **`networkTags` on instance configurations and `--slurm-login-node`, and
  existing NFS storage (`--nfs`, `--add-nfs`, `--remove-nfs`)** (586.0.0–588.0.0,
  beta) — granular flags; set the corresponding fields in `--config`.
- **No default storage injected by `--quickstart-cluster` / reference
  architectures when custom storage is given** (583.0.0) and **the
  `--update-slurm-partitions` help fix** (584.0.0) — apply to the granular
  flags, which gcloud-go does not port.

## Compliance Manager 586.0.0 (#1947)

- **`gcloud compliance-manager framework-deployments update`** (586.0.0,
  GA) — gcloud-go's `compliance-manager` group is still a set of stubs
  (#317), and `framework-deployments update` is already registered as one,
  so the command tree matches gcloud-python. The update flags
  (`--framework`, `--target-resource-config-existing`,
  `--target-resource-creation-config-*`, `--[add-|remove-|clear-]cloud-control-metadata`,
  `--etag`, `--async`, …) will come with the group's implementation.

## Compute Engine 583.0.0–589.0.0 (#1948)

Implemented, for the commands gcloud-go has:

- **`-` for standard input in `--metadata-from-file`** (588.0.0) on
  `compute instances create`, `instances add-metadata` and
  `project-info add-metadata` (the last two gain `--metadata-from-file`,
  which gcloud-python has long had). As in `ConstructMetadataDict`, `-` may
  be used for only one key, a key may not be given in both `--metadata` and
  `--metadata-from-file`, and `add-metadata` requires at least one of them.
  `instances create` reads the metadata once for all the instances it
  creates.
- **`--no-graceful-shutdown` on `instance-groups managed delete` and
  `recreate-instances`** (583.0.0–584.0.0), sent only when given.
  `recreate-instances --region` no longer requires a zone.
- **`instance-groups managed list-instances`** (589.0.0): `--limit` and
  `--page-size` (the smaller, capped at 500) are sent as `maxResults` and
  fetching stops at `--limit`, unless `--filter` or `--flatten` needs the
  full list. The default table is now gcloud-python GA's (NAME, ZONE,
  STATUS, HEALTH_STATE, ACTION, INSTANCE_TEMPLATE, VERSION_NAME,
  LAST_ERROR), with GRACEFUL_SHUTDOWN_TIMESTAMP and TERMINATION_TIMESTAMP
  shown only when some instance has a value. The colour changes and
  `--no-color` are alpha-only.
- **`instances get-serial-port-output`**: `--start` is sent whenever given
  (including 0 and negative offsets, relative to the end), the "output was
  lost" warning uses the 589.0.0 rule for negative starts, and the
  `Specify --start=N in the next get-serial-port-output invocation …` hint
  is printed, with Python's `value(contents)` default output.
- **`compute image-views list|describe` and `compute project-views
  describe` promoted to GA** (584.0.0–587.0.0) — added. `image-views list`
  lists the current project's and (by default, `--standard-images`) the
  public image projects' image views in `--region` (else `compute/region`),
  hides deprecated images unless `--show-deprecated`, takes
  `--preview-images`, and prints gcloud-python's NAME/PROJECT/FAMILY/
  DEPRECATED/STATUS table. An image view has no self link, so `--uri`
  prints its image's.

Not applicable or not ported:

- **GA promotions and flags on commands gcloud-go has only as list/describe
  or stubs** — `advice capacity` / `capacity-history` (the `advice` group
  is a stub), `interconnects set-name` and attachment label updates, `url-maps test-iam-permissions` and `regex_rewrite`,
  `security-policies` / `org-security-policies` `--request-body-to-exclude`,
  `snapshots create --kms-key`, `reservations update --share-setting`,
  backend-services create/update flags (`--network-endpoint-group`,
  `--ha-policy-*`, `--outlier-detection-*`), `instance-groups managed
  stop-instances|delete-instances --no-graceful-shutdown`, the
  `EXTERNAL_PASSTHROUGH` / `IPAddresses` import/export schema changes, and
  `disk-types list` fixes. They will follow when those commands are ported.
- **`--preemption-notice-duration` and `enable-vpc-scoped-dns` in
  `--network-interface` on `instances create` / `instance-templates
  create`** — gcloud-go's `instances create` has a reduced flag set without
  these flags; `instance-templates create` is not ported.
- **Alpha/beta/preview-only additions** (`accelerator-interconnects`,
  `recoverable-snapshots`, `snapshot-recycle-bin-policy`,
  `ssl-policies` IAM commands, `instance-groups ssh`, CPU utilisation range
  autoscaling flags, `--local-ssd-encryption-mode=CMEK_ENCRYPTION`,
  `--protection-tier`, `--reset-mode`, management interfaces, and the
  alpha/beta track freeze) — not ported.
- **IAP tunnel reconnect auth errors** — gcloud-go's IAP tunnel does not
  reconnect, so there is no retry loop to stop. **`compute ssh` security
  keys in Cloud Shell and SSH key metadata targeting the instance's
  project** — gcloud-go's `ssh` resolves the instance in the active project,
  which is also where it writes keys. **Project numbers in arguments** —
  gcloud-go never required a project ID in compute commands.

## Compute Firewall Policies 587.0.0 (#1949)

- **`gcloud compute network-firewall-policies associations update`
  promoted to GA, and `--priority` / `--associated-policy-to-be-replaced`
  on `associations create` promoted to GA** (587.0.0) — gcloud-go's
  `compute network-firewall-policies` group is still a stub (only
  `describe` and `list`, both "not yet implemented"), and the
  `associations` subgroup is not registered at all. gcloud-go does not
  split release tracks, so `associations create` (with `--priority` and
  `--associated-policy-to-be-replaced`) and `associations update`
  (`--firewall-policy`, `--firewall-policy-region`,
  `--global-firewall-policy`, `--name`, `--priority`) will come with the
  group's implementation.

## Compute OS Config 585.0.0–588.0.0 (#1950)

- **`--description` on `gcloud compute os-config policy-orchestrators
  create|update`** (588.0.0) and **Regional Endpoints (REP) support for
  `gcloud compute os-config` via `--endpoint-mode`** (585.0.0) — gcloud-go's
  `compute os-config` group is still a stub (only `describe` and `list`,
  both "not yet implemented"); `policy-orchestrators` and the other
  OS Config subgroups are not registered. Both changes will come with the
  group's implementation, which can reuse the `--endpoint-mode` handling
  added for `workstations` (#1945).

## Dataproc Metastore 584.0.0 (#1952)

- **`gcloud metastore services migrations start|describe|list|delete`
  promoted to GA** (584.0.0) — implemented in
  `internal/cli/metastore_migrations.go` on the metastore v1 API, with
  gcloud-python's GA flags (`--migration-execution-id`, `--mode=backfill`,
  `--conflict-policy`, `--dry-run`, `--report-path`, `--hive-catalog`,
  `--hive-databases`, `--iceberg-catalog`, `--iceberg-namespaces`), its
  argument validation and `["*"]` list defaults, and its default
  `migrations list` table.
- **`INCREMENTAL_SYNC` mode for Iceberg migrations** (584.0.0, public
  preview) — `--mode=incremental-sync` and the `migrations cancel` /
  `complete` commands that end such a migration exist only in the alpha
  and beta tracks (v1alpha/v1beta APIs). gcloud-go follows the GA track,
  so `--mode` accepts only `backfill`.

## Database Migration 583.0.0–589.0.0 (#1951)

gcloud-go's `database-migration connection-profiles create|update` and
`migration-jobs create|update` take the full `ConnectionProfile` /
`MigrationJob` body via `--config-file` rather than gcloud-python's
per-engine granular flags (`connection-profiles create` has no
`mysql|postgresql|oracle|sqlserver|alloydb|cloudsql` subcommands), so every
item in this range is already reachable by setting the corresponding field
in the YAML/JSON body:

- **`--dbm-port`** on `connection-profiles create sqlserver` / `update`
  (589.0.0) → `sqlserver.dbmPort`.
- **`--sqlserver-dag-source-ag` / `--sqlserver-dag-linked-server`** on
  `migration-jobs create|update` (589.0.0) →
  `sqlserverHomogeneousMigrationJobConfig.dagConfig.sourceAg` / `.linkedServer`.
- **`--ssl-flags`** on `connection-profiles create postgresql` / `update`
  (588.0.0), and its `^DELIM^` custom-delimiter parsing (589.0.0) →
  `<engine>.ssl.sslFlags` as a YAML/JSON map, so values containing commas
  (e.g. `server_certificate_dn`) need no delimiter syntax.
- **`--asm-host|port|user|password|service-name`** on `connection-profiles
  create oracle` (588.0.0) → `oracle.oracleAsmConfig.hostname|port|username|password|asmService`.
- **`--machine-type`** on `connection-profiles create alloydb` (588.0.0) →
  `alloydb.settings.primaryInstanceSettings.machineConfig.machineType`.
- **`--load-parallel-level`** on `migration-jobs create|update` (586.0.0) →
  `performanceConfig.loadParallelLevel` (`MIN`, `OPTIMAL`, `MAX`).
- **Connectivity updates on `connection-profiles update`** (584.0.0:
  `--private-connection`, `--psc-service-attachment`,
  `--static-ip-connectivity`, `--forward-ssh-*`) →
  `<engine>.privateConnectivity`, `.privateServiceConnectConnectivity`,
  `.staticIpConnectivity`, `.forwardSshConnectivity`; `update` derives its
  update mask from the top-level fields in the file (or `--update-mask`).
- **`--mysql-is-primary-destination`** on `migration-jobs create`
  (584.0.0) → `mysqlHomogeneousConfig.isPrimaryDestination`.
- **Homogeneous MySQL destination profiles for quickstart migrations**
  (583.0.0) → a `mysql` body with `cloudSqlId` set, as for any other
  connection profile.

## Design Center 584.0.0–586.0.0 (#1953)

Every item targets a `design-center spaces` subgroup that gcloud-go has not
ported: gcloud-go implements `spaces` (create/delete/describe/list/update and
the IAM commands), `locations` and `operations`, but not
`spaces applications` or `spaces application-templates` (and its
`components` / `revisions` subgroups). As with #1801, these land with those
subgroups:

- **`spaces applications recommend-iam-roles`** (586.0.0, GA).
- **`spaces application-templates export`** and
  **`spaces application-templates revisions export`** (584.0.0, GA).
- **`--[add-|clear-|remove-]input-variable-aliases`** on
  `spaces application-templates components update` (584.0.0).
- **`application-templates ingest-iac|snapshot`** and
  **`applications export`** — alpha only; gcloud-go follows the GA track.

## Developer Knowledge 584.0.0–586.0.0 (#1954)

- **`gcloud developer-knowledge` promoted to beta (584.0.0) and GA
  (586.0.0)** — gcloud-go did not have the group. It is now implemented in
  `internal/cli/developer_knowledge.go` on the developerknowledge v1 API,
  which both the beta and GA tracks use: `answer-query` (`--query`,
  `--query-filter`), `documents describe NAME` (`--view`
  basic|content|full, default content) and `documents search-chunks`
  (`--query`, `--query-filter`, plus the list flags `--filter`,
  `--limit` (default 5), `--page-size` and `--sort-by`; no `--uri`, as in
  gcloud-python).

## Device Run 586.0.0–589.0.0 (#1955)

gcloud-go does not have the `device-run` group, and gcloud-python ships it
only in the alpha and beta tracks (no GA command exists in 589.0.0).
gcloud-go follows the GA track, so none of these items apply yet:
`sessions submit xctest` (beta in 586.0.0, removed from beta again in
589.0.0) and its `--locale` flag (587.0.0), `sessions submit
android-executable` (beta in 587.0.0), and `software-versions list|describe`
(586.0.0).

## Distributed Cloud Edge 583.0.0 (#1956)

- **GA promotion of `edge-cloud zones`, `services`, `projects`,
  `service-accounts` (and `keys`) and `api-keys`**, on the edgecontainer
  v1 API (583.0.0) — gcloud-go's `edge-cloud` group only has the
  `container` and `networking` subgroups, both still stubs (#334), and the
  Go API module has no edgecontainer client. gcloud-go does not split
  release tracks, so these subgroups will be added with the group's
  implementation.
- **`--control-plane-node-system-partition-size-gib` (100|300) on
  `edge-cloud container clusters create`** (583.0.0, GA) — `clusters
  create` is a stub; the flag comes with its implementation.
- **`edge-cloud container vpn-connections` removed upstream** — gcloud-go's
  stub group was already removed under #1915.

## Firebase 583.0.0–589.0.0 (#1957)

Every new command in this range is alpha only: `firebase apps
create|list|sdk-config`, `firebase auth providers enable`, `firebase
projects create`, and `firebase security-rules get|list|release`.
gcloud-go follows the GA track (its `firebase` group carries the GA
`test` subgroup), so none of them apply.

## GKE Hub 583.0.0–589.0.0 (#1958)

- **`--ignore-maintenance-policies`, `--ignore-cluster-disruption-budgets`,
  `--patch-only`, `--soak-duration-overrides-per-stage` and
  `--soak-duration-override-all-stages` on `gcloud container fleet
  rolloutsequences upgrade`** (583.0.0 beta, 585.0.0 GA) — gcloud-go's
  `container fleet rolloutsequences upgrade` is still a "not yet
  implemented" stub, so the flags come with its implementation.
- **`--prioritized` on `rolloutsequences upgrade`** (589.0.0) — alpha/beta
  only; gcloud-go follows the GA track.

## Google Cloud CLI 584.0.0–589.0.0 (#1959)

- **Bundled Python, OpenSSL, `cryptography`, `grpcio`/`setuptools` updates,
  Python 3.15 support and the Alpine Docker images' bundled Python**
  (584.0.0–589.0.0) — gcloud-go is a native Go binary and ships none of
  these.
- **`minikube` component deprecation** (584.0.0) — gcloud-go has no
  component manager or bundled components.
- **`--tls-offload` removed from `gcloud auth enterprise-certificate-config
  create`, and Certificate-Based Access now requiring the ECP HTTP proxy**
  (585.0.0) — gcloud-go's `enterprise-certificate-config create` never had
  `--tls-offload`, and gcloud-go does not implement ECP / mTLS (see
  #1806).
- **ANSI colour in `tmux`** (585.0.0) — gcloud-go does not colourise
  output.
- **Hidden `--assert=readonly` flag / `core/assert` property and the
  per-command `hints: read_only` metadata** — a hidden, unadvertised
  guardrail that needs read-only annotations on every command; not ported.
- **Hidden `metrics/request_attribution` and `core/command_impl`
  properties, and the `metrics/environment` validator** — hidden Python
  internals (User-Agent attribution and choosing between declarative and
  Python implementations). gcloud-go has a single implementation per
  command and accepts any well-formed property name (see
  `config.ValidatePropertyName`), so setting them is harmless.
- **`api_endpoint_overrides` additions/removals and the new hidden
  `softwaredeliverytrust/location` property** — gcloud-go does not read
  `api_endpoint_overrides` and accepts any well-formed property name, so
  there is no schema to update.
- **New hidden alpha groups `meridian`, `onboarding`,
  `workspace-key-access`** — alpha only. **Removed groups** `genomics`,
  `managed-flink` and hidden `smart-guardrails` — not in gcloud-go;
  `telco-automation` is handled under #1974.
- **Proxy settings resolution moved to `core/proxy_config.py`** — an
  internal Python refactor with no user-visible change.

## Identity and Access Management 588.0.0 (#1960)

- **`--recommend` on `gcloud beta iam service-accounts delete` no longer has
  any effect** (588.0.0) — a beta-only flag. gcloud-go follows the GA
  track, and its `iam service-accounts delete` has no `--recommend`, so
  nothing changes.

## Kubernetes Engine 583.0.0–589.0.0 (#1961)

- **Bundled `kubectl` version updates** (583.0.0, 585.0.0, 588.0.0) —
  gcloud-go does not bundle `kubectl` (see #1809).
- **`--wiz-sensor-api-key-secret-uri`, `--wiz-sensor-proxy-secret-uri` and
  `--wiz-sensor-registry-secret-uri` on `gcloud container clusters create`,
  `create-auto` and `update`** (589.0.0) — gcloud-go's `clusters create`
  and `update` build the `Cluster` / `ClusterUpdate` body from
  `--config-file` (and `create-auto` is not ported), so the add-on is
  already configurable through `addonsConfig.wizSensorConfig`
  (`enabled`, `apiKeySecretUri`, `proxySecretUri`, `registrySecretUri`) on
  create and `desiredAddonsConfig.wizSensorConfig` on update.
- **`--add-maintenance-exclusion-scope` becoming a choice list** — gcloud-go
  has no `--add-maintenance-exclusion-*` flags; exclusions and their
  `maintenanceExclusionOptions.scope` (`NO_UPGRADES`, `NO_MINOR_UPGRADES`,
  `NO_MINOR_OR_NODE_UPGRADES`) are set in the `maintenancePolicy` of the
  `--config-file` body.
- **New hidden `clusters create|update` flags** (`--enable-cluster-scale-to-zero`,
  `--default-compute-class`, `--network-suite`, …) — hidden and
  unadvertised in gcloud-python; the underlying fields are likewise
  reachable through `--config-file`.

## Looker 588.0.0–589.0.0 (#1962)

- **Regional endpoint support (`--endpoint-mode`)** (588.0.0) —
  implemented. The 16 commands gcloud-python marks as supporting regional
  endpoints (`looker backups create|delete|describe|list`, `instances
  create|delete|describe|export|import|list|restart|restore|update`,
  `operations cancel|describe|list`) take `--endpoint-mode` (else the
  `regional/endpoint_mode` property) and use
  `looker.REGION.rep.googleapis.com` for `regional`, and for
  `regional-preferred` in the regions gcloud-python's API map lists.
  `looker regions list` stays global-only and, like gcloud-python, fails
  when the property is `regional`. The selection logic is shared with
  `workstations` (`internal/cli/regional_endpoint.go`).
- **`instances update --linked-lsp-project-number` sending an empty update
  mask** (589.0.0) — gcloud-go's `update` takes the instance body from
  `--config-file` and defaults the update mask to the fields in it (or
  `--update-mask`), so `linkedLspProjectNumber` is masked whenever it is
  set; the bug does not apply.
- **New `--edition` choices (`core-*-annual`, `core-trial-*-annual`,
  `nonprod-core-*-annual`) on `instances create`** — gcloud-go sets
  `platformEdition` in the `--config-file` body, so the new editions are
  usable as their API enum values (e.g. `core-s-annual` is
  `LOOKER_CORE_S_ANNUAL`).
- **`--google-auth-enabled` / `--workforce-auth-enabled` on `instances
  create|update`** — alpha only.

## Network Management 588.0.0 (#1964)

- **`--connection-logging` on `gcloud network-management
  vpc-flow-logs-configs create|update`** (588.0.0, GA) — implemented, with
  gcloud-python's choices (`enabled` / `connection-logging-enabled` →
  `CONNECTION_LOGGING_ENABLED`, `disabled` / `connection-logging-disabled`
  → `CONNECTION_LOGGING_DISABLED`); `update` adds `connection_logging` to
  the update mask.
- **Updated `connectivity-tests` examples** (588.0.0) — help text only;
  gcloud-go's short help does not carry the Python examples.

## Network Connectivity 586.0.0 (#1963)

- **`--hub`, `--auto-accept` and `--psc-routing-enabled` on `gcloud
  network-connectivity transports create` promoted to GA** (586.0.0) —
  gcloud-go's `transports create` takes the `Transport` body from
  `--config-file`, so `hub`, `autoAccept` and `pscRoutingEnabled` are
  already settable there.

## Network Security 586.0.0–588.0.0 (#1965)

- **`DENY_BY_DEFAULT` action for `gcloud network-security authz-policies
  import`** (586.0.0) — gcloud-go has no `authz-policies import`; its
  `authz-policies create|update` take the `AuthzPolicy` body from
  `--config-file`, so `action: DENY_BY_DEFAULT` is already accepted there.
- **`server-tls-policies create|update` with granular flags** (588.0.0),
  **`rate-limit-policies`** (beta in 587.0.0) and **`firewall-endpoints
  wildfire-verdict-change-requests`** (586.0.0) — alpha/beta only; gcloud-go
  follows the GA track. (gcloud-go's `server-tls-policies create|update`
  already exist, taking the body from `--config-file`.)

## Network Services 583.0.0 (#1966)

- **`gcloud network-services telemetry-policies delete|describe|list|export|import`
  promoted to beta** (583.0.0), and the new **`egress-routings`** and
  **`mcp-transcoders`** groups — alpha/beta only; gcloud-go follows the GA
  track.

## Number Registry 583.0.0–589.0.0 (#1967)

- **`gcloud number-registry org-number-registries create|delete|describe|list`**
  — alpha only (the `number-registry` group has no GA commands); gcloud-go
  follows the GA track and does not have the group.

## Orchestration Pipelines 583.0.0–586.0.0 (#1969)

- **`gcloud orchestration-pipelines info`** (586.0.0) and the
  **`BUNDLE_ID` default variable for `orchestration-pipelines deploy`**
  (583.0.0) — the `orchestration-pipelines` group exists only in
  gcloud-python's beta track; gcloud-go follows GA and does not have it
  (see #1817).

## Parametermanager 584.0.0 (#1970)

- **`--tags` on `gcloud parametermanager parameters create`** (584.0.0) —
  beta only; gcloud-go follows the GA track.

## Policy Troubleshooter 584.0.0 (#1971)

- **`gcloud policy-troubleshoot error-info-id`** (584.0.0) — alpha/beta
  only (`release_tracks: [ALPHA, BETA]`); gcloud-go's GA
  `policy-troubleshoot` group, like gcloud-python's, has only `iam`.

## Security Command Center 587.0.0 (#1972)

- **`--[no-]deletion-notifications-enabled` on `gcloud scc bqexports
  create|update` and `gcloud scc notifications create|update`** (587.0.0)
  — gcloud-go's commands take the `BigQueryExport` /
  `NotificationConfig` body from `--config-file`, so
  `deletionNotificationsEnabled: true|false` is already settable there.
  On `update`, `true` is picked up by the default update mask (the
  populated fields); to turn it off, pass
  `--update-mask=deletionNotificationsEnabled`, since a `false` value is
  not a populated field.

## Oracle Database 589.0.0 (#1968)

- **Labels-only `update` commands** (589.0.0, GA) — implemented for
  `cloud-exadata-infrastructures`, `cloud-vm-clusters`, `db-systems`,
  `exascale-db-storage-vaults`, `goldengate-connections`,
  `goldengate-connection-assignments` and `goldengate-deployments`
  (`internal/cli/oracle_database_update_labels.go`). Like gcloud-python's
  declarative `read_modify_update` commands, each gets the resource, applies
  `--labels` or `--update-labels` / `--remove-labels` / `--clear-labels`,
  patches with `updateMask=labels` (and `--request-id`), and waits for the
  operation unless `--async`, printing the same status lines and the
  updated resource. Argument-conflict errors match gcloud-python. With no
  labels flag, gcloud-go fails up front with gcloud-python's
  `Must specify at least one valid parameter to update.` rather than
  getting the resource and sending an empty update mask.
- **`odb-networks odb-subnets update`** — gcloud-go has not ported the
  `odb-networks odb-subnets` subgroup, so its `update` comes with it.

## Software Delivery Trust 583.0.0–589.0.0 (#1973)

- **New `gcloud software-delivery-trust` group** (`attestations`,
  `operations`, `policies` (+ `revisions`) and `policy-bindings`) — alpha
  only; gcloud-go follows the GA track and does not have the group.

## Transfer 583.0.0–585.0.0 (#1975)

- **`--match-glob` (583.0.0, GA) and `--include-storage-classes` (585.0.0) on
  `gcloud transfer jobs create|update`, with `--clear-match-glob` /
  `--clear-include-storage-classes` on `update`** — gcloud-go's `transfer
  jobs create|update` do not port gcloud-python's object-condition flags
  (`--include-prefixes`, `--include-modified-before-absolute`, …); object
  conditions come from the `--config-file` `TransferJob` body, where
  `transferSpec.objectConditions.matchGlob` and
  `transferSpec.objectConditions.includeStorageClasses` are already
  settable. On `update`, the mask is the body's top-level fields, so the
  file must carry the whole `transferSpec`.

## Vector Search 587.0.0 (#1976)

- **`--dense-scann-target-recall` on `gcloud vector-search collections
  data-objects search`** (587.0.0) — gcloud-go has not ported the
  `collections data-objects` subgroup (only `collections
  import-data-objects|export-data-objects`), so the flag comes with
  `data-objects search`.

## Workbench 589.0.0 (#1977)

- **`--nic-type` choice fixed from `VIRTIGO_NET` to `VIRTIO_NET` on `gcloud
  workbench instances create`** (589.0.0) — gcloud-go's `instances create`
  takes the `Instance` body from `--config-file` and has no `--nic-type`
  flag; `gceSetup.networkInterfaces[].nicType: VIRTIO_NET` was always the
  API's value there, so the typo never affected gcloud-go.

## Telco Automation 583.0.0–589.0.0 (#1974)

- **`gcloud telco-automation` removed upstream** (between 582.0.0 and
  589.0.0, without a release note) — gcloud-python 589.0.0 dropped the
  whole group (`operations describe|wait`, `orchestration-cluster
  create|delete|describe|list`) together with its generated
  `telcoautomation` API client and its `api_endpoint_overrides` entry (see
  #1959). gcloud-go removes the group too
  (`internal/cli/telco_automation*.go`), so `gcloud telco-automation` is
  an unknown command, as in gcloud-python.

## Breaking Changes 595.0.0–596.0.0 (#2316)

- **`gcloud data-catalog` entries, entry-groups, tag-templates, tags and
  search removed** (596.0.0) — Python keeps them in the tree under
  `@base.Deprecate(is_removed=True)`: hidden, help prefixed `(REMOVED)`,
  and failing once their arguments parse with `This command has been
  removed. Please use \`gcloud dataplex ...\` instead.` gcloud-go does the
  same with `markRemoved` (`internal/cli/removed_commands.go`), printing the
  message as is (no trailing period or auth sentence), and drops the API
  code behind those commands. Only `data-catalog taxonomies` (and its
  policy-tags) is still visible and working. gcloud-go's own required-flag
  errors still come first, but its wording differs from Python's
  `argument (...): Must be specified.` as it already did.
- **`gcloud notebooks runtimes`, `instances` and `environments` removed**
  (595.0.0) — the groups are gone from Python's tree, so gcloud-go deletes
  them (`internal/cli/notebooks_{runtimes,instances,environments}.go`);
  only `notebooks locations list` is left.
- **`gcloud cluster-director clusters export|import` check fields inside map
  entries** (595.0.0–596.0.0) — the hypercomputecluster v1 export schemas
  now describe `computeResources`, `networkResources`, `storageResources`
  and `labels` with `additionalProperties`, so export drops output-only
  fields inside them (such as `storageResources.*.bucket`) and import
  rejects them and fields `create`/`update` don't support (such as
  `terminalStorageClass`, or `bootDisk.storagePools` on Slurm login nodes
  and node sets). gcloud-go's embedded schemas
  (`internal/cli/schemas/hypercomputecluster/v1/`) are refreshed from
  596.0.2; `export_schema.go` already walked `additionalProperties`
  schemas. The export output was checked against Python's
  `export_util.Export`.
- **`gcloud compute disks update --replace-license` fails when the license
  is absent** (595.0.0) — gcloud-go has no `compute disks update`.
- **`bq mk|update --connection` drops `--s3_service_directory_service`;
  `--udf_resource`/`--view_udf_resource` read a local file only when the
  whole value is a path** (596.0.0) — the `bq` CLI is not part of gcloud-go
  (its `gcloud bq` group covers only migration workflows).
- **Python 3.10 deprecated, 32-bit platforms and `CLOUDSDK_PYTHON` support
  ending** (596.0.0) and **`skaffold`/`minikube` dropped from the Snap
  package** (595.0.0) — packaging only; gcloud-go is a static Go binary.

## AI Platform 596.0.0 (#2317)

- **`--ignore-conflicts` on `gcloud ai semantic-governance-policies
  create|update`** (596.0.0) — sent as the `ignoreConflicts` query parameter
  (`googleapi.QueryParameter`, since the vendored aiplatform v1 client does
  not have it yet). Python adds the flag on GA only; gcloud-go has one track.
- **Conflicting policies listed when the conflict check blocks a save**
  (596.0.0) — the server returns the create/patch operation already done;
  when it failed with ErrorInfo reason
  `SEMANTIC_GOVERNANCE_POLICY_CONFLICTS_FOUND`, gcloud-go fails with
  Python's `PolicyConflictsError` text (`Policy [ID] wasn't saved: ...`,
  one block per finding, ending `To save it anyway, run the command again
  with --ignore-conflicts.`), printed as is. Non-blocking findings and a
  `FAILED` check are logged as Python's two warnings
  (`aiSGPReportPolicyAnalysis` in `internal/cli/ai_semantic_governance.go`).
  Other operation errors are left alone, as before.

## Agent Identity 595.0.0–596.0.0 (#2319)

- **Regional endpoints (REP) for `gcloud agent-identity`** (595.0.0) —
  every command is now `regional_endpoint_compatibility: SUPPORTED`, so
  `--endpoint-mode` is on all `auth-providers` and `access-summaries`
  commands as well as the `authorizations` ones. They share
  `regionalEndpoint` with the `regional/endpoint_mode` property fallback
  (`internal/cli/agent_identity_endpoint.go`); the `authorizations`
  commands, which ignored the property, now honour it too. The 596.0.2 API
  map lists agentidentity endpoints for `us`, `eu`, `us-central1`,
  `us-east1`, `us-east4`, `us-east7`, `us-west1` and `us-west8`, so
  `regional-preferred` now picks `agentidentity.LOCATION.rep.googleapis.com`
  there (it was always global before).
- **`auth-providers resolve-authorization` promoted to GA** (596.0.0) —
  ported: `resolve-authorization AUTH_PROVIDER --client-user-id=ID
  --location=L` POSTs `v1/NAME:resolveAuthorization` with `clientUserId`
  through `inv.rawConfigCall`, since the vendored agentidentity v1 client
  has no `ResolveAuthorization`, and prints the response (`authorization:
  NAME`).
- The GA `auth-providers query`, `query-workloads` and
  `revoke-authorization` commands (GA since before 594.0.1) were not part of
  this sync; #2390 added them.

## API Gateway 595.0.0–596.0.2 (#2318)

No code change needed: the only change is to the help of `--enable-streaming`
on `gcloud api-gateway gateways create`. It gains a paragraph on gateways
recreated within 34 days of deleting a non-streaming gateway with the same
ID, which keep non-streaming mode and their hostname unless the flag is
given. That is server behaviour. gcloud-go's flag help is the one-line
summary of Python's first paragraph, and the flag still sets
`streamingMode: STREAMING_MODE_ENABLED` (see the 585.0.0 note below).

## AlloyDB 595.0.0 (#2320)

No code change needed:

- **AlloyDB Auth Proxy install instructions in `gcloud alloydb connect`
  download the latest release** (595.0.0) — the URLs in `connect.py` move
  from `.../alloydb-auth-proxy/v1.17.2` to `.../alloydb-auth-proxy/latest`.
  gcloud-go has not ported `alloydb connect` (see the 592.0.0 note under
  AlloyDB 590.0.0–594.0.0).
- **`instance_helper.py` Agent Pool update logic** (`_UpdateAgentPoolConfig`,
  595.0.0) — `--agent-pool-min-size`/`--agent-pool-max-size` exist only in
  alpha and beta, and `_IsAgentPool` is always false on GA because the v1
  API has no `AGENT_POOL` instance type. So on GA the only effect is an
  extra instance GET when `--psc-auto-connections` or
  `--clear-psc-auto-connections` is given, which changes nothing.
  gcloud-go follows GA, and its `alloydb instances update` takes the body
  from `--config-file` rather than those flags.

## Anthos 595.0.0–596.0.2 (#2321)

No code change needed: both items are rebuilds of separately shipped Go
binaries, not changes to the `gcloud anthos` command surface:

- **`anthoscli` 0.2.63, built with Go 1.26.11** (595.0.0) — gcloud-go does
  not bundle `anthoscli` (see Anthos 588.0.0 below).
- **`nomos` 1.26.1-rc.1, built with Go 1.26.12** (596.0.2) — the `nomos`
  component (Config Sync CLI) is not bundled with gcloud-go either.

## Apigee 595.0.0 (#2322)

No code change needed:

- **`--from-template` help on `gcloud apigee apis import`** (595.0.0) —
  feature file paths in a template now resolve relative to the template's
  directory, so they can be in a subdirectory such as `features/`. The
  matching `command_lib/apigee/aft` changes (a `<ProxyOperationMode>`
  element with an optional `defaultLlmProvider` attribute, validated against
  `LLM`/`MCP` and `GEMINI`/`OPENAI`/`VERTEX_GOOGLE`) are part of the Apigee
  Feature Template compiler. gcloud-go does not implement template
  compilation: `apis import --from-template` fails and asks for
  `--from-bundle` (`internal/cli/apigee_apis.go`), so there is nothing to
  mirror until the compiler is ported.
- **`--service-account` on `gcloud apigee apis deploy` promoted to GA**
  (595.0.0) — gcloud-go has not ported `apigee apis deploy`.

## App Engine 595.0.0 (#2323)

No code change needed:

- **Java SDK 5.2.1, Jetty 12.1.15, the dev server classpath fix and
  RemoteRpc deserialization allowlist** (595.0.0) — these are changes to the
  separately installed `app-engine-java` component and local development
  server, which gcloud-go does not ship.
- **`command_lib/app/exceptions.py` and `api_lib/app/appengine_api_client.py`**
  — Python deletes the Gen1-to-Gen2 migration helpers
  (`UnsupportedRuntimeError`, `InvalidOutputDirectoryError`,
  `MissingGen1ApplicationError`, `CheckGen1AppId`, `MigrateConfigYaml`,
  `MigrateCodeFile`) along with `command_lib/app/migration_util.py`. No
  command in the 594.0.1 surface used them, and gcloud-go has no equivalent.

## App Lifecycle Manager 595.0.0–596.0.2 (#2324)

No code change needed: the changes to `gcloud app-lifecycle-manager flags
create`, `flags list`, `flags releases list|update` and `flags revisions
create` are help examples only (`--location=global` instead of
`us-central1`, plus a `--with-default-evaluation` example on `flags
create`). gcloud-go has not ported `app-lifecycle-manager flags`.

## Artifact Registry 595.0.0 (#2325)

- **`gcloud artifacts repositories list` applies `--limit` while paging**
  (595.0.0) — gcloud-go's `repositories list` had no `--limit`. It now has
  one and pages as apitools' `YieldFromList` does: each request asks for at
  most the remaining limit when `--page-size` is set, and no further pages
  are fetched once the limit is reached (`listArtRepos`). gcloud-go lists
  one location with a server-side `--filter` and has no `--sort-by`, so
  Python's fallbacks that drop the server limit (client-side filtering,
  multi-key sort) don't arise.
- **`print-settings` serializes the active service account's credentials**
  (`print_settings/credentials.py`) — instead of reading
  `legacy_credentials/ACCOUNT/adc.json`, Python base64-encodes
  `creds.ADC(cred).adc` as `json.dumps(sort_keys=True, indent=2)`. gcloud-go
  used to encode the stored key file as is. It now builds the same
  seven-field ADC (`type`, `client_email`, `private_key_id`, `private_key`,
  `client_id`, the effective `token_uri`, and `universe_domain`, which
  defaults to `googleapis.com`) with the same layout
  (`artServiceAccountADC`). `--json-key` files are still encoded as is, as
  in Python.
- **Universe-aware Docker URI parsing** (`docker_util.py`,
  `vulnerabilities/list.py` now `UniverseCompatible`, `endpoint_util.py`)
  — the regexes and `repo_index` logic are unchanged in the default
  universe. gcloud-go's artifacts commands support only the default
  universe, so nothing changes.
- **Ruby versions in the vulnerability scan of `versions describe`**
  (`version_util.py`) — gcloud-go's `versions describe` does not show the
  package vulnerability scan.
- `util.py` lazily imports `upgrade_util`; `vpcsc-config` and
  `requests.py` changes are help text only.

## Assured Workloads 595.0.0–596.0.0 (#2326)

- **`--kaj-enrollment-type` on `gcloud assured workloads create|update`**
  (596.0.0) — ported for `--version=v2`. Choices are
  `key-access-transparency-enabled|disabled`, sent as the Workload's
  `kajEnrollmentType`; on update it adds `kaj_enrollment_type` to the
  update mask. With `--version=v1` the flag is rejected with Python's
  message. Python's new validation is mirrored: on create, the flag needs
  `--cloud-control-config` or `--cloud-control-configs-from-file`. A V2
  update now needs at least one of the controls flags or
  `--kaj-enrollment-type`, and `--framework-major-revision` still needs
  controls. A KAJ-only update no longer sends `cloudControlConfigs`.
- **`--workload-id` metavar** (595.0.0) — help text only.

## Audit Manager 595.0.0–596.0.0 (#2327)

- **Regional endpoints (REP)** (596.0.0) — `audit-schedules create`,
  `list` and `update` and `operations describe` are now
  `@base.RegionalEndpointsSupported`, so they take `--endpoint-mode`
  (with the `regional/endpoint_mode` property fallback) and build their
  client for the schedule's or operation's location (`auditManagerEndpoint`).
  `global` counts as no location. In `regional` mode with no location (and
  no `api_endpoint_overrides/auditmanager`) they fail with Python's
  `A regional location must be provided ...` error. The 596.0.2 API map
  lists `asia-south1`, `europe-west1`, `me-central2` and `us-central1`
  for `regional-preferred`. `audit-schedules describe` is not annotated in
  Python, so it stays global and rejects `regional/endpoint_mode=regional`
  with the "does not support regional endpoints" error.
- **`--report-export-formats` on `audit-schedules create`** (595.0.0) —
  ported: `pdf` (case-insensitive, `ArgList` error `X must be one of
  [pdf]`) is sent as `reportExportFormats: [REPORT_EXPORT_FORMAT_PDF]`.
  The vendored auditmanager v1 client lacks the field, so such creates go
  over REST, as `--parameter-overrides` already did
  (`auditManagerCreateREST`).
- **`AUDIT_SCHEDULE` is a resource argument on `audit-schedules describe`
  and `update`** (596.0.0) — a full resource name still works, and a short
  ID now combines with `--location` and `--project`, `--folder` or
  `--organization` (`auditManagerResourceName`, shared with `operations
  describe`). gcloud-go's parse errors are shorter than Python's multitype
  resource errors.
- `audit-reports generate` (`--report-export-formats`), `audit-scopes
  generate` and `enrollments add` (location in the suggested enroll
  command) are not ported (they are stubs in gcloud-go).

## BigLake 596.0.0 (#2328)

No code change needed: `--update-from-file`, `--update-representations` and
`--remove-representations` were added to `gcloud beta biglake iceberg
views update` (with the matching `command_lib/biglake/arguments.py`
helpers). `biglake iceberg views` is alpha/beta only, and gcloud-go follows
the GA track and has not ported it.

## BigQuery 595.0.0–596.0.0 (#2329)

No code change needed:

- **`bq` CLI changes** (595.0.0–596.0.0): Google Auth by default for
  impersonated and Compute Engine service accounts, `bq update --edition
  --reservations --capacity_commitments`, `--secret_manager_managed_params`,
  resource ID/URL and `--location` validation, `bq truncate` and `bq ls
  --format=csv` fixes, credential redaction in debug output, reading
  `--connection_credential`/`--connector_configuration`/`--params` from a
  file, the resumable-upload URL check, the universe-domain warning, and
  the bundled `requests`/`urllib3`/`httplib2` updates. The standalone `bq`
  tool is not part of gcloud-go: its `gcloud bq` group only wraps the
  BigQuery Migration API (`bq migration-workflows`).
- **`bqms` component 0.2.46** (596.0.0) — packaging only.
- **New alpha group `gcloud alpha bq migration lineage`** (`describe`,
  `trace`) and the `bq migration` extractor/translation changes
  (`--prompt-for-password`, `--password-secret-version`,
  `--bucket-owner-project`, `--skip-bucket-verification`, and
  `command_lib`/`api_lib` `bq/migration` updates) — alpha only, and
  gcloud-go has not ported `bq migration` (see BigQuery 590.0.1–593.0.0).

## Cloud Bigtable 595.0.0–596.0.2 (#2332)

- **`gcloud bigtable memory-layers describe|list|update` promoted to GA**
  (595.0.0) — ported (`internal/cli/bigtable_memory_layers.go`):
  `describe CLUSTER --instance`, `list --instance [--cluster]` (parent
  `.../clusters/-` without `--cluster`, default table
  `CLUSTER`/`STATE` sorted by cluster) and `update CLUSTER --instance
  --enable|--disable [--async]`. Update patches `memoryLayer` with update
  mask `memory_config` (`--enable` sends an empty `memoryConfig`), waits
  with `Updating memory layer for cluster [C]...done.` and prints the
  operation's resulting memory layer; with `--async` it logs `Update in
  progress for memory layer [NAME].`
- **`--deletion-protection`, `--enable-automated-backup`,
  `--automated-backup-retention-period` and `--automated-backup-locations`
  on `bigtable instances tables restore` in GA** (596.0.0) — gcloud-go's
  `tables restore` already had them. The GA group also brings
  `--automated-backup-keep-hot-duration` (sets `keepHotDuration`), now
  added, and `--no-enable-automated-backup`, which sends a disabled policy
  (`{disabled: true}`) and is hidden, as Python does not document it.
- **`--use-memory-layer` on `app-profiles create|update` in GA and the
  `USE_MEMORY_LAYER` column in `app-profiles list`** (595.0.0) — gcloud-go's
  app-profile commands take the body from `--config-file` (set
  `standardIsolation.memoryConfig: {}` there) and print the full resources,
  so there is no flag or column to add.
- **`cbt` 1.25.10–1.25.14** (595.0.0–596.0.2) — the `cbt` component is not
  bundled with gcloud-go.

## Cloud Build 596.0.0 (#2333)

- **`--worker-ranked-machine-series` on `gcloud builds worker-pools
  create|update` and `--clear-worker-ranked-machine-series` on update**
  (596.0.0) — ported. Values `e`, `n` and `c` (case-insensitive, with
  Python's `ArgList` error `X must be one of [e, n, c]`) become
  `MACHINE_SERIES_E|N|C` in
  `privatePoolV1Config.workerConfig.rankedMachineSeries`. Clearing sends an
  empty list. On update, the path is added to the update mask unless
  `privatePoolV1Config` already covers it. The vendored cloudbuild v1
  client has no such field, so those requests are sent as raw REST
  (`internal/cli/builds_ranked_machine_series.go`); the two flags are
  mutually exclusive.
- **`worker-pools update --kms-key/--clear-kms-key` and the KMS key region
  check** — gcloud-go's worker-pool commands take the body from
  `--config-file` (`privatePoolV1Config.kmsKeyName`), so there are no such
  flags. The server checks the key's region.
- **Non-default universes for `gcloud builds`** (596.0.0), `worker-pools
  create|update` becoming `DefaultUniverseOnly`, and universe-specific help
  for `submit --tag/--pack/--no-cache` — gcloud-go's builds commands
  support only the default universe.
- `builds pipelines run --file` and `pipeline-runs list` changes are alpha
  only and not ported.

## Certificate Manager 595.0.0–596.0.2 (#2330)

No code change needed: the `gcloud certificate-manager` group is now marked
`@base.Autogenerated` and drops its help category (help output only),
`command_lib/certificate_manager/resource_args.py` changes only help text,
and `certificate-manager observed-certificates` is not ported to gcloud-go.

## Cloud Backup DR 596.0.0 (#2331)

No code change needed: the `backup-labels` key in `--backup-rule`,
`--add-backup-rule` and `--backup-rules-from-file` on `gcloud backup-dr
backup-plans create|update`, the help changes to `backup-plans create`,
`backup-plan-associations fetch-for-resource-type` and the
`restore-verification-plan-associations` commands, the
`restore-templates update` change and the hidden `backups
generate-insights` all concern commands that are still
not-yet-implemented stubs in gcloud-go (see the other Cloud Backup DR
notes).

## Cloud Composer 595.0.0 (#2334)

No code change needed:

- **API error message in permission-denied (HTTP 403) errors from
  `gcloud composer environments create|update`** (595.0.0) — Python adds
  the status message to its custom "operation failed because of lack of
  proper permissions" text. gcloud-go never had that custom text; it
  already prints the API's own error message for any failed create or
  update.
- **`--airflow-rbac-*` create flags in GA** — gcloud-go's `environments
  create` takes the Environment body from `--config-file`, where
  `config.airflowRbacConfig` can be set, so there are no such flags. The
  related `airflow_rbac_util.py` changes (GA messages, a confirmation
  prompt before removing the last binding) are part of those flags.
- **`environments list-workloads --show-running-tasks`** (`flags.py`,
  `dags_util.py`) — alpha/beta only; gcloud-go follows GA.
- `environments_util.py` — help text only otherwise.

## Cloud Data Catalog 595.0.0–596.0.2 (#2335)

Already handled under Breaking Changes 595.0.0–596.0.0 (#2316): the
`data-catalog entries`, `entry-groups`, `search`, `tag-templates` and
`tags` commands are hidden and fail with Python's "This command has been
removed" message (`markRemoved`). The remaining
`entries create|delete|describe|list|lookup|update` YAML changes only set
`is_removed: true` on help/deprecation metadata.

## Cloud Dataflow 595.0.0–596.0.0 (#2336)

No code change needed:

- **`--cloud-build-worker-pool` on `gcloud dataflow flex-template build`**
  (beta in 595.0.0, GA in 596.0.0) — the flag is in Python's image-building
  group (with the legacy-release warning and regional build submission in
  `api_lib/dataflow/apis.py`), so it only applies when gcloud builds the
  template image. gcloud-go's `flex-template build` only writes the spec
  for a prebuilt `--image`, so there is no image build to route to a worker
  pool.
- **`--enable`/`--disable` on `gcloud dataflow config-store-settings
  create`** (595.0.0) and the `config-store-settings` help changes —
  gcloud-go has not ported `config-store-settings`.

## Cloud Dataplex 595.0.0–596.0.2 (#2337)

No code change needed: the new `gcloud alpha dataplex entry-groups
batch-change-metadata` command, `entry-groups create --type` (split into an
alpha-only `CreateAlpha` class, with the matching `resources.yaml` and
`api_lib/dataplex/entry_group.py` changes) and the hidden `dataplex
change-events describe|list` group are all alpha only. gcloud-go follows
the GA track.

## Cloud Dataproc 595.0.0–596.0.2 (#2338)

No code change needed: the changes are to `gcloud dataproc environments`
(`create`, `delete`, `export`, `import`, `list`, `update`, `revisions`,
with new `--network-tags`, `--service-account`, `--subnetwork`, `--etag`
and `--clear-*` flags in `command_lib/dataproc/environments/util.py`),
which gcloud-go has not ported, and help text of `dataproc clusters
repair`. `command_lib/dataproc/flags.py` adds a
`--serverless-runtime-profile` resource argument helper that no 596.0.2
command uses yet.

## Cloud Datastream 595.0.0–596.0.2 (#2339)

No code change needed: `api_lib/datastream/util.py` is refactored (the
MySQL, Oracle and PostgreSQL column/table/schema parsers now share
`_SetOptionalFields` and list comprehensions) with no change in the
messages they build.

## Cloud Firestore 595.0.0 (#2342)

- **`--enable-firestore-data-access`, `--enable-mongodb-compatible-data-access`
  and `--enable-realtime-updates` on `gcloud firestore databases update`
  in GA** (595.0.0) — ported, with their `--no-` forms. They set
  `firestoreDataAccessMode`/`mongodbCompatibleDataAccessMode`
  (`DATA_ACCESS_MODE_ENABLED|DISABLED`) and `realtimeUpdatesMode`
  (`REALTIME_UPDATES_MODE_ENABLED|DISABLED`) and add those fields to the
  update mask. gcloud-go's `databases update` still takes the rest of the
  body from `--config-file`, which is now optional when one of these flags
  is given (`internal/cli/firestore_databases_data_access.go`).

## Cloud IAM 595.0.0 (#2344)

- **`revoke_url` in `gcloud iam workforce-pools create-login-config`**
  (595.0.0) — the generated file now includes
  `revoke_url: https://cloudoauth.UNIVERSE/v1/common/revoke`
  (`cloudoauth.mtls.UNIVERSE` with `--enable-mtls`), as Python's
  `cred_config.CloudOauthEndpoints` builds it.
- **New `gcloud iam workforce-pools installed-apps` group** (595.0.0) —
  ported (`internal/cli/iam_workforce_pools_installed_apps.go`):
  `create INSTALLED_APP --client-id --all-scopes-granted [--display-name]
  [--description]`, `delete`, `describe`, `list [--show-deleted]
  [--page-size]`, `undelete` and `update [--display-name] [--description]
  [--all-scopes-granted]`, each with `--location` and `--workforce-pool`
  (or a full `locations/L/workforcePools/P/installedApps/A` name). The
  vendored iam v1 client has no installedApps service, so they are raw REST.
  Output follows the declarative commands: `create` logs `Created workforce
  pool installed app [ID].` and prints the app; `delete` and `update` log
  `Deleted`/`Updated ...` and print nothing unless `--format` is given;
  `describe`, `list` and `undelete` print the response.
- **`--clear-workload-identity-federation-config` (`flags.yaml`) and
  `workload-identity-pools update`** — gcloud-go has not ported
  `workload-identity-pools update`. The `cred_config.py` change is the
  `CloudOauthEndpoints` helper above.

## Cloud Deploy 595.0.0–596.0.2 (#2340)

No code change needed: `command_lib/deploy/release_util.py` changes only
help text.

## Cloud Filestore 596.0.0 (#2341)

No code change needed: the new `gcloud beta filestore volume-pools` group
(`create`, `delete`, `describe`, `list` and the `volumes` subgroup) and its
`resources.yaml` entries are beta only. gcloud-go follows the GA track.

## Cloud Functions 595.0.0–596.0.2 (#2343)

No code change needed: `functions deploy` (2nd gen) now pins the uploaded
source object's generation from the upload response's `x-goog-generation`
header (`source_util.UploadToGeneratedUrl`, `v2/deploy/command.py`).
gcloud-go has not ported `functions deploy`.

## Cloud Infrastructure Manager 595.0.0 (#2345)

No code change needed: Python's `infra-manager deployments apply` now builds
an `updateMask` from the flags given (`deploy_util._BuildDeploymentUpdateMask`).
That lets `--labels=""`, `--annotations=""` and `--input-values=""` clear
entries, and Python now backfills partial Git source fields from the existing
deployment. gcloud-go's `deployments apply` takes the Deployment body from
`--config-file` rather than per-field flags. On update it already sends an
`updateMask`, either `--update-mask` or the body's populated top-level
fields. To clear a field, list it in `--update-mask` and leave it empty in
the body.

## Cloud Logging 595.0.0–596.0.2 (#2346)

No code change needed: the `logging sinks create` and `logging sinks update`
changes are help text only.

## Cloud Monitoring 595.0.0–596.0.2 (#2347)

No code change needed: the new hidden `gcloud alpha monitoring slo-configs`
group (`create`, `delete`, `describe`, `list`, `update`), its `location` and
`slo_config` entries in `resources.yaml`, and the `SetSloConfigUpdateMask`
hook in `hooks.py` are alpha only. gcloud-go follows the GA track.

## Cloud Resource Manager 595.0.0–596.0.2 (#2348)

No code change needed: the new `gcloud alpha resource-manager semantic-tags
bindings describe` command and its `semantic_tags.GetSemanticTagBinding`
helper are alpha only. gcloud-go follows the GA track and has not ported
`resource-manager semantic-tags`.

## Cloud Run 595.0.0–596.0.0 (#2349)

No code change needed. The changes touch features gcloud-go's `run` commands
don't have:

- **Universe-aware console links** for `run jobs` and `run worker-pools`
  (596.0.0, `messages_util._GetCloudWebDomain`). These only differ outside
  the default universe, and gcloud-go supports only the default universe.
- **`run worker-pools update --gpu=0`** fix (595.0.0) and in-place
  manual-to-automatic scaling in `beta run worker-pools update` (595.0.0).
  gcloud-go has no `--gpu` or scaling flags, and its `worker-pools update`
  patches a `--config-file` body.
- **`cloud-express.yaml` tracking** in `run deploy` and `run services
  delete`, the source-upload archive/MIME type changes
  (`sourcedeploys/sources.py`), unified build `--base-image` /
  `--clear-base-image` / `--automatic-updates`, and the poller and
  `serverless_operations.py` refactors. gcloud-go's `run deploy` is
  image-only and has no source deploys.
- **SSH and dev commands** (`run jobs ssh`, `run services ssh`, hidden
  `run worker-pools ssh`, `--execution`/`--task`/`--session`/`--message`,
  `run services|instances dev sync`, `run start-iap-tunnel`,
  `api_lib/run/ssh.py`, `iap_tunnel.py`, `ssh_command.py`) are hidden and
  alpha/beta only, and not ported.
- `api_lib/run/constants.py` is help text only.

## Cloud SQL 595.0.0–596.0.2 (#2350)

No code change needed:

- **`cloud-sql-proxy` component 2.28.2 / 2.28.4** — gcloud-go doesn't ship
  packaged components.
- **Hidden `--auto-reencrypt-resources` / `--clear-auto-reencrypt-resources`
  on `sql instances patch`** (`diskEncryptionConfiguration.autoReencryptConfig`,
  `flags.AddAutoReencryptResources`, `instances._ParseAutoReencryptConfig`).
  The flags are hidden, and gcloud-go doesn't port Cloud SQL's other hidden
  `patch` flags either (`--enforce-cmek-log-encryption-at-source`,
  `--msdtc-host-mappings`, `--semi-managed-sql-server`).
- **Hidden `sql instances start` / `stop`** are alpha only.

## Cloud Services 595.0.0–596.0.2 (#2351)

No code change needed:

- `services api-keys create|delete|get-key-string|update` gain an
  `@express_hooks.TrackCommand` decorator for `cloud-express.yaml` tracking,
  which gcloud-go has not ported (see Cloud Run, #2349).
- The new `common_flags.py` flags (`--key`, `--key-string-id`,
  `--create-key-string`, `--description`, `--expire-time`, `--clear-expiry`,
  `--reason`, `--etag`, ...) and the `apikeys.py` v3 helpers are for the
  API Keys v3 / alpha commands. The GA `add_key_create_args` /
  `add_key_update_args` / `add_key_undelete_args` defaults keep the v2
  behaviour, so the GA commands are unchanged.
- `services identity create` is help text only, and not in gcloud-go.

## Cloud Spanner 595.0.0–596.0.2 (#2352)

- **`wait-for-reencryption` promoted to beta** (595.0.0). The re-encryption
  notice printed by `spanner databases update` after a KMS key change now
  suggests `gcloud beta spanner databases wait-for-reencryption` (was
  `gcloud alpha`). gcloud-go prints the same text. gcloud-go follows GA, so
  it doesn't port `wait-for-reencryption` itself.
- **Hidden `--auto-match-partitions` on `spanner backups copy`** and the
  matching `backups.py` change are alpha only.
- `spanner-migration-tool` 4.0.11 is a packaged component, which gcloud-go
  doesn't ship.

## Cloud Storage 595.0.0–596.0.2 (#2353)

Implemented:

- **`--storage-class` on `gcloud storage rsync`** (595.0.0). It sets the
  storage class of uploaded and cloud-copied destination objects, with
  Python's help text. With a local destination it fails, as in Python's
  `cp_command_util.validate_storage_class`: `Cannot specify storage class for
  a non-cloud destination: file://DEST`. `cp` now also has this check, the
  `-s` shorthand and the new help text. `cp` and `rsync` copies between
  buckets now honour `--storage-class` too: they send the source object's
  metadata with the requested class.
- **Download destination containment** (596.0.0,
  `copy_util.should_skip_file_download_if_outside_destination`). `cp`/`mv`
  downloads into a directory (recursive or not) and `rsync` downloads now
  skip any object that would land outside the destination directory. That
  means keys that are or start with `..`, or whose normalized local path is
  not inside the directory. They print Python's `Skipping copy of source URL
  URL because it would be copied outside the expected destination
  directory: DEST.` (rsync shows the absolute directory). A skipped `mv`
  keeps its source. `rsync` used to reject any key with a `..` component and
  skipped them for cloud destinations too. Now `a/../b` downloads to
  `DEST/b`, and cloud-to-cloud syncs no longer skip such keys, as in Python.

No code change needed:

- **`--preserve-symlinks` download fixes and writing through existing
  destination symlinks** (596.0.0): gcloud-go's `cp`/`mv` have no symlink
  flags. Downloads write to the destination path with `os.Create`, which
  follows an existing symlink. Without `--preserve-symlinks`, Python also
  writes through it, to the symlink's `realpath`.
- **`rsync` names with line breaks or `#`** (596.0.0, the JSON inventory
  lines in `rsync_command_util.py` / `get_sorted_list_file_task.py`):
  gcloud-go compares listings in memory, not through sorted list files.
- **Resumed uploads with a different `--storage-class`** (596.0.0,
  `tracker_file_util.py`), **sliced download `TypeError`** and **CSEK /
  `accept-encoding: gzip` headers leaking between requests** (595.0.0):
  gcloud-go has no tracker files, sliced downloads or per-thread header
  state.
- **Windows `rsync` with
  `storage/convert_incompatible_windows_path_characters` off**: gcloud-go
  doesn't read that property.
- **`gcloud-crc32c` 1.0.1 / 1.0.2 and gsutil 5.39**: packaged components.
- **`buckets anywhere-caches`, `buckets create|delete`, `insights
  dataset-configs`** changes (`--ingest-on-write-prefixes-file`, Express
  tracking, the new `--sinks` / `--cloud-storage-*` flags), gRPC bidi
  streaming and appendable writes (`storage/enable_grpc_bidi_streaming`,
  `storage/finalize_appendable_writes`), parallel composite upload,
  daisy-chain and streaming task refactors: these commands or transports
  are not in gcloud-go.

## Cloud Workstations 595.0.0 (#2354)

Implemented:

- **`--console-base-url` promoted to GA** on `workstations clusters
  create|update` (`workstationCluster.consoleBaseUrl`). gcloud-go takes the
  cluster from `--config-file`, but sent it through the vendored
  workstations/v1 client, which has no `consoleBaseUrl` and silently dropped
  it. Like `configs` (#2174), `clusters create`, `describe`, `list` and
  `update` now use raw REST. `consoleBaseUrl` now reaches the API and shows
  in the output, and request paths, update masks and messages are unchanged.

No code change needed:

- **`--boost-config` GA on `workstations configs create|update`** (including
  `enableAutomaticFailover`): already supported through the `--config-file`
  body sent over raw REST (#2174).
- **`--boost` GA on `workstations start`** and the beta/alpha-only
  `--push-oauth-credentials` on `start`, `ssh` and `start-tcp-tunnel`
  (`workstations.py`, `util.py`, `flags.py`): gcloud-go has not ported
  `workstations start`, `ssh` or `start-tcp-tunnel`. The `configs.py`
  changes are the flag-to-message mapping behind those flags.

## Compliance Manager 595.0.0 (#2356)

No code change needed: the new GA `compliance-manager frameworks update`,
and the `_create_ga.yaml` / `_update_ga.yaml` partial changes (dropping
`--major-revision-id` from update), are in a group gcloud-go only stubs.
Like the other `compliance-manager` groups, `frameworks` (including
`update`) is registered but not implemented yet.

## Components and Packaging 595.0.0–596.0.2 (#2357)

No code change needed: the Cloud Bigtable emulator (`cbtemulator`)
rebuilds, Cloud Spanner emulator 1.5.61 / 1.5.63 and Config Connector
1.162.0 are packaged components, which gcloud-go doesn't ship.

## Database Migration 595.0.0–596.0.2 (#2359)

No code change needed: the new `database-migration conversion-workspaces
set-draft-entity-ddl` command (`--entity-name`, `--entity-type`, `--ddl` /
`--ddl-file`, `--ddl-kind`, `--based-on-ddl-kind`) and its
`conversion_workspaces_entities_client.py` support are hidden in
gcloud-python, so not ported.

## Cluster Director 595.0.0–596.0.0 (#2355)

Implemented:

- **`serviceAccount` on Slurm login nodes and node sets** (595.0.0, GA).
  gcloud-go takes the cluster from `--config`, which rejected
  `serviceAccount` as an unknown field because the vendored
  hypercomputecluster v1 client lacks it. `--config` now accepts
  `orchestrator.slurm.loginNodes.serviceAccount` and
  `orchestrator.slurm.nodeSets[].serviceAccount` with only `email` and
  `scopes`. Scopes default to cloud-platform, as in Python's
  `_MakeSlurmServiceAccount`. All other fields are still checked against the
  typed `Cluster`. `clusters create`, `update`, `describe`, `list`, `export`
  and `import` now send and read clusters as raw JSON (`cdCall`), so the
  field reaches the API, shows in output and survives export/import.
  Previously an import with update mask `*` would have cleared it. Request
  paths and query parameters are unchanged.
- **Over-privileged service account warning** on `clusters create` and
  `update` (596.0.0, `_service_account_check.py`). For each login node and
  node set it resolves the service account. An unset one is the Compute
  Engine default, `NUMBER-compute@developer.gserviceaccount.com`, and the
  project number comes from Resource Manager when the project is an ID. It
  then reads the project IAM policy (version 3) and prints Python's
  `WARNING: Service account [EMAIL] (used by the COMPONENTS of this
  cluster) has over-privileged roles on project [P]: ROLES. ...` for
  unconditional bindings of over-scoped roles (`roles/editor`,
  `roles/owner`, ..., `roles/*.admin|editor|owner` and their camelCase or
  versioned forms). If the project number can't be found, or the policy
  read returns 403 and the account is the Compute Engine default, it prints
  Python's "may have the roles/editor role" warning instead. Other errors
  are ignored, and each Resource Manager call has a 10-second limit.
  `update` only checks components whose service account differs from the
  existing cluster, as Python's `CollectChangedServiceAccountUsages` does.

No code change needed:

- **`additionalDisks` removed from `--update-managed-instance-groups`** and
  the beta release notes: beta only, and gcloud-go has no granular cluster
  flags.

## Compute Engine 595.0.0–596.0.0 (#2358)

Implemented:

- **`compute ssh` / `scp` no longer print `Uploading public SSH key [KEY.pub]
  to project metadata.`** Python 595.0.0 removed it from
  `ssh_utils.BaseSSHHelper` (instance and project metadata). gcloud-go only
  uploads to project metadata and now prints just `Updating project ssh
  metadata...`. `Uploading public SSH key to OS Login.` (from
  `command_lib/util/ssh/ssh.py`) is unchanged.

No code change needed. gcloud-go only lists, describes or stubs most of the
affected groups:

- **Commands gcloud-go doesn't implement:** `disks snapshot --guest-flush`
  for regional disks, `disks create --source-machine-image*` (GA), `disks
  update --remove-licenses` warnings and `--replace-license` errors,
  `target-https-proxies create|update --certificate-manager-certificates`
  universe domain, `network-attachments update --connection-preference`
  (GA), `machine-images create --include-disks|--exclude-disks` (GA),
  `ssl-policies get|set-iam-policy` / `add|remove-iam-policy-binding` (GA),
  `interconnects groups test-iam-permissions`, `routers
  upload-route-policy|upload-named-set` URL-safe fingerprints,
  `backend-services create|update|import|export` dynamic forwarding (GA),
  and the other `instance-groups managed`, `networks`, `routers`,
  `url-maps`, `vpn-tunnels`, `security-policies`, `reservations`,
  `wire-groups`, `accelerator-interconnects`, `ha-controllers` and `hosts`
  changes listed in the issue.
- **`forwarding-rules create` discontiguous `--ports`** for global
  `INTERNAL_MANAGED` TCP proxy rules: gcloud-go's `create` has only
  `--port-range` and no `--load-balancing-scheme`.
- **`addresses create --purpose=SYSTEM_MANAGED`** (beta), **`networks
  subnets create --purpose`** values (beta/preview), the `instance-groups
  managed list-instances` dynamic columns (promoted to beta only),
  `diagnose restarts|ssh` (alpha) and the `preview` commands and flags: not
  GA.
- **IAP tunnel** (`iap_tunnel_websocket.py`, `iap_tunnel_websocket_utils.py`):
  refactored auth-error retry classification and a Cloud Run `session_id`.
  gcloud-go's tunnel doesn't reconnect after auth errors and has no Cloud Run
  targets.
- `request_helper.py` (`QueryFormability`), `instances create` (lazy
  import) and the help-only files: no behaviour change for gcloud-go.

## Device Run 595.0.0–596.0.0 (#2360)

No code change needed: gcloud-go has not ported `device-run`. The changes
are also beta or alpha only: `sessions submit xctest` (promoted to beta,
`--xctest-timeout` up to `3h`), `sessions submit instrumentation
--performance-metrics[-target-package]`, `devices describe` lifecycle
details and the `devices list` `STATE` column.

## Distributed Cloud Edge 595.0.0–596.0.2 (#2361)

No code change needed: the new `edge-cloud zones add-iam-policy-binding`
and `remove-iam-policy-binding` commands are alpha only. gcloud-go follows
the GA track.

## Eventarc 595.0.0 (#2362)

No code change needed:

- **`message-buses update` no-op label updates** now print `No update to
  perform.`. gcloud-go's `message-buses update` takes a `--config-file`
  body and `--update-mask`, with no `--update-labels` / `--remove-labels` /
  `--clear-labels`.
- **`message-buses publish --avro-message`** base64 validation: gcloud-go's
  `publish` has `--json-message` and the `--event-*` flags but not
  `--avro-message`.
- **`triggers create|update`** custom-event triggers (`--cel-match`,
  `--message-bus`, `--message-bus-project`, `--crypto-key`,
  `--destination-http-endpoint-uri` validation): gcloud-go's `triggers
  create|update` take the Trigger body from `--config-file` and don't have
  these flags.
- **Hidden `eventarc default-message-bus`** group: hidden, so not ported.
  The `base.py`, `message_buses.py` and `triggers.py` changes support the
  above.

## Firebase 595.0.0–596.0.2 (#2363)

No code change needed: the changes are to `firebase sql services
create|describe|update` (AlloyDB flags `--alloydb-cluster-id` /
`--alloydb-instance-id`, `--service`) and the hidden `firebase sql rest`,
plus their `api_lib/firebase` support (`apps.py`, `projects.py`, `sql.py`,
`util.py`). gcloud-go only ports `firebase test`.

## GKE Hub 595.0.0 (#2364)

No code change needed:

- **`container fleet|hub config-management enable` promoted to GA** (with
  the `MembershipSpec` schema for `--fleet-default-member-config`):
  gcloud-go only registers `config-management` as stubs.
- **`policycontroller` deprecation** and the `mesh update` change:
  gcloud-go has not ported those groups.
- **`rollouts resume --skip-progression-gate`** and the `rolloutsequences`
  `--stage-config` flag changes: alpha only.

## Google Cloud CLI 595.0.0–596.0.1 (#2365)

Implemented:

- **`auth login` passes the account as `login_hint`** (595.0.0).
  gcloud-go's `auth login` used to accept and silently ignore an account
  argument. It now takes an optional `ACCOUNT_NAME` (or the global
  `--account`, as in Python) and adds it as the OAuth `login_hint` query
  parameter, so the browser pre-selects that account. As in Python's
  `ExtractAndValidateAccount`, credentials for a different account fail with
  `You attempted to log in as account [A] but the received credentials were
  for account [B]. ...` and are not stored. More than one positional is an
  error.

No code change needed:

- **`auth application-default login` `login_hint`**: gcloud-go's ADC login
  copies a `--cred-file` and has no browser flow.
- **`auth revoke` / `auth application-default revoke` messages** for
  workforce (external-account authorized-user) credentials without
  `revoke_url`, **`auth login` external-account universe checks**, the
  **`auth application-default print-access-token` universe-domain
  mismatch** error, the **`api_endpoint_overrides/iamcredentials`
  validation** and the **external-account introspection endpoint
  hardening**: gcloud-go's auth commands don't handle external-account /
  workforce credentials and support only the default universe.
- **Remembered non-retryable `invalid_grant` refresh errors**: gcloud-go
  refreshes at most once per invocation.
- **`--log-http` redaction of STS, Cloud OAuth and Workstations
  `:pushCredentials` requests**, and the hidden
  `core/log_http_show_response_body`: gcloud-go's `--log-http` logs API
  requests below the OAuth transport. Token requests are not logged, and
  the bearer token is always replaced.
- **New and renamed properties** (`api_endpoint_overrides/agentendpoint`,
  `gdchardwaremanagement`, `telemetrymanagement`, boolean `proxy/rdns`,
  `storage/enable_grpc_bidi_streaming`, `storage/enable_rcu_bidi_streaming`,
  `storage/finalize_appendable_writes`): gcloud-go doesn't validate property
  names and doesn't read these.
- **Declarative export schemas** with map fields as `additionalProperties`
  schemas: gcloud-go's export/import walker already handles them, and the
  embedded schemas were synced to 596.0.2 (#2387).
- **`cloud-express.yaml` tracking** (`command_lib/express/hooks.py`): not
  mirrored. It labels and records resources for the Cloud Express
  workflow, which gcloud-go doesn't support (see #2349, #2351).
- **Python packaging and runtime**: the bundled Python 3.14.10,
  `cryptography` 50.0.2, the Python 3.10 deprecation and gsutil unbundling
  warnings, the Go-based preview, the removed parity hooks and
  `GOCLOUD_DISABLE_TELEMETRY`, `config virtualenv`, `topic startup` help,
  the survey and prompt-completion changes, the alternate-release-track
  parser hint, the `base.py` deprecation docs and the mTLS error-hint
  endpoint parsing. None of these exist in gcloud-go.

## Kubernetes Engine 595.0.0–596.0.2 (#2366)

No code change needed:

- **New GA cluster settings** (`--autopilot-cluster-policies` /
  `--remove-autopilot-cluster-policies`, `--enable-granular-nat`,
  `--network-suite` on `container clusters create|update`) and the hidden
  `--expendable-pods-priority-cutoff`, `--ubuntu-kernel-track` and
  `--enable-wiz-sensor` plumbing (`flags.py`, `api_adapter.py`).
  gcloud-go's `clusters create|update` send the `--config-file` body
  unchanged over raw REST (#2186), so these fields can already be set there.
- **`net.ipv6.conf.default.forwarding` in `--system-config-from-file`**:
  gcloud-go has no `--system-config-from-file`. `linuxNodeConfig.sysctls`
  in the `--config-file` body is passed through as given.
- **`--target-node-version` / `--clear-target-node-version`** and the IPv6
  `--max-pods-per-node` fix: beta only.
- **`container binauthz policy evaluate-and-sign` CronJob support**
  (`binauthz/util.py`): not ported.
- **The master IP rotation prompt typo fix**: gcloud-go has no
  `--start-ip-rotation` prompt.
- **`kubectl` and `gke-gcloud-auth-plugin` builds**: packaged components,
  which gcloud-go doesn't ship.

## ML Diagnostics 595.0.0–596.0.2 (#2367)

No code change needed: the new `mldiagnostics monitored-events create`
command is alpha only. gcloud-go follows the GA track.

## Migrate to Virtual Machines 595.0.0–596.0.2 (#2368)

No code change needed: the `migration vms image-imports create` and
`machine-image-imports create` changes (including the `flags.yaml` changes
to `--skip-os-adaptation` and `--service-account`) are help text only.

## Model Armor 595.0.0–596.0.0 (#2369)

No code change needed: the new `--csam-filter-settings-enforcement` /
`--csam-filter-settings-confidence-level` flags on `model-armor templates
create|update` and `floorsettings update`, and `--[no-]data-residency-compliant`
on `floorsettings update`, map to template and floor-setting fields.
gcloud-go's commands take those bodies from `--config-file` and send them
as raw JSON, so the fields can already be set there.

## NetApp 595.0.0–596.0.2 (#2370)

No code change needed: the new `netapp volumes quota-rules report` is
hidden, so not ported. The `util.GetClientInstance(location=...)` and
`quota_rules/client.py` changes support it.

## Network Security 595.0.0–596.0.2 (#2372)

No code change needed: the `command_lib/network_security/resource_args.py`
change is help text only.

## Network Services 595.0.0–596.0.2 (#2373)

No code change needed: the only change adds a `virtualModel` resource to
`command_lib/network_services/resources.yaml`, which no GA command uses
yet.

## Notebooks 595.0.0–596.0.2 (#2374)

No code change needed: the removal of `notebooks environments`,
`instances` and `runtimes` was already done with the 595.0.0–596.0.0
Breaking Changes sync (#2316, see above). Only `notebooks locations` is
left. The `api_lib/notebooks/util.py` change drops the helpers those groups
used.

## Orchestration Pipelines 596.0.0 (#2376)

No code change needed: `orchestration-pipelines trigger --params` and the
runner / Cloud Composer Airflow version checks in `validate` and `deploy`
are beta only. gcloud-go follows the GA track.

## Sensitive Data Protection 595.0.0 (#2378)

No code change needed: the regional endpoint support is for `gcloud dlp`,
which gcloud-go has not ported.

## Workload Manager 595.0.0 (#2382)

No code change needed: `workload-manager` was promoted from alpha to beta
only. gcloud-go follows the GA track.

## Workspace Add Ons 595.0.0–596.0.2 (#2383)

No code change needed: the `workspace-add-ons chat-app-config describe`
change (help and format examples) is to a command gcloud-go has not
ported.

## reCAPTCHA Enterprise 595.0.0–596.0.2 (#2384)

No code change needed: the new `--tags` flag on `recaptcha keys create` is
hidden, so not ported.

## Network Management 595.0.0–596.0.0 (#2371)

Implemented:

- **`--destination-cloud-run-revision` on `network-management
  connectivity-tests create|update`, and `--clear-destination-cloud-run-revision`
  on `update`** (596.0.0). These set `destination.cloudRunRevision.uri`,
  with update mask `destination.cloudRunRevision.uri`, or clear
  `destination.cloudRunRevision`. URIs are validated with Python's
  `ValidateCloudRunRevisionsURIs` pattern and error, and the set and clear
  flags are mutually exclusive. They go in the raw JSON body (#2192),
  because the vendored client's `Endpoint` lacks `cloudRunRevision`.

No code change needed:

- **`monitoring-points download-install-script --cloud-deployment-type`**
  and its `--hostname` validation: gcloud-go has not ported
  `download-install-script`.
- **Hidden `connectivity-tests execute`**: hidden, so not ported. The
  `globalLocation` entry in `resources.yaml` supports it.

## Oracle Database 595.0.0 (#2375)

Implemented:

- **`oracle-database locations list|describe`** (595.0.0, GA): raw JSON
  `projects/P/locations[/L]`.
- **`oracle-database odb-networks odb-dns-zones update`** (595.0.0): a
  labels-only update (`--labels` or `--update-labels` / `--remove-labels` /
  `--clear-labels`, `--async`, `--request-id`). It reads the zone, patches
  `labels` with update mask `labels`, and prints `Updated odbDnsZone [ID].`
  and the zone, like the other labels-only updates (#1968).
- **`odb-networks update`**: `--psc-interface-config-network-attachment` is
  now a resource argument. It takes a full
  `projects/P/regions/R/networkAttachments/N` name, or an ID with the new
  `--region` (and the project from `--project`). An ID without `--region`
  fails with Python's "Failed to find attribute [region]" error. The new
  `--clear-psc-interface-config-network-attachment` clears
  `serviceConnectivityConfig.pscInterfaceConfig.networkAttachment`.

No code change needed:

- **`--region` on `odb-networks create`**: gcloud-go's `create` takes the
  OdbNetwork body from `--config-file`, so a full attachment name goes
  there.
- **The alpha `_partials`** (`service-integrations`, `cloud-vm-clusters` /
  `exadb-vm-clusters update --identity-connector-disabled`,
  `autonomous-databases refresh` help) and the
  `projects_locations_workload_identity_pools` resource: alpha-only, help
  text, or not used by a GA command.

## Secure Source Manager 595.0.0 (#2377)

Implemented: **`source-manager branch-rules`, `hooks`, `issues` (and
`issues comments`) and `pull-requests` (and `pull-requests comments`)
promoted to GA** (595.0.0), all ported in
`internal/cli/source_manager_groups.go`:

- `branch-rules create|delete|describe|list|update`, `hooks
  create|delete|describe|list|update`, `issues
  close|create|delete|describe|list|open|update`, `issues comments
  create|delete|describe|list|update`, `pull-requests
  close|create|describe|list|list-file-diffs|merge|open|update` and
  `pull-requests comments
  batch-create|create|delete|describe|list|resolve|unresolve|update`.
- Resource arguments follow Python. The positional (`BRANCH_RULE`,
  `HOOK`, `ISSUE`, `ISSUE_COMMENT`, `PULL_REQUEST`, `PULL_REQUEST_COMMENT`)
  or anchor flag (`--repository`, `--issue`, `--pull-request` for create,
  list and comment commands) takes an ID or a full name, combined with
  `--region`, `--repository`, `--issue` / `--pull-request` and the project.
  Missing attributes give Python's "Failed to find attribute" error.
- Flags, request bodies and update masks match Python. That includes the
  explicit `false` booleans in `branch-rules create`, hooks' `target_uri`
  mask entry, `comment.body` for PR comments, `--[no-]` booleans on
  `update`, `--events` choices, the batch-create file shapes and full
  comment names for `resolve|unresolve`. So do the "One of [...] must be
  supplied" errors.
- Mutations follow `GetOperationResult`. With `--async` they print Python's
  "... request issued for [...]." and the operation. Otherwise they print
  the response of an operation that is already done, or wait with "Waiting
  for ... to be ...done." and fetch the resource. Then they log
  `Created|Updated|Deleted [NAME].` or "... request completed for [...]".
  Lists use Python's default tables (hooks, issues, comments, pull requests,
  file diffs) or YAML documents (branch rules), with `--filter`, `--limit`,
  `--sort-by`, `--page-size` and `--uri`.
- Resources are sent and read as JSON objects through `rawConfigCall`, as
  `repos create|update` are (#2198).

## Service Extensions 595.0.0 (#2379)

Implemented:

- **`--kms-key-name` on `service-extensions wasm-plugins create|update`
  promoted to GA** (595.0.0, `kmsKeyName`). gcloud-go has no `wasm-plugins
  create|update`. It manages plugins with `import` (create or patch from a
  YAML/JSON file), `export`, `describe` and `list`. Those used the vendored
  networkservices/v1 `WasmPlugin`, which lacks `kmsKeyName`, so the field
  was dropped from imports and output. They now send and read plugins as
  raw JSON. Request paths are unchanged, and the `import` update mask is
  the file's sorted top-level fields plus `name`.

No code change needed:

- **`service-extensions producer-extensions`** and the
  `extension-bindings` changes: alpha/beta only.
- **`wasm-plugins create|update`** and `wasm_plugin_api.py`: not ported
  (see above).

## Transfer 596.0.0 (#2380)

Implemented, for **`transfer agents install --mount-directories`**
(596.0.0, `surface/transfer/agents/install.py`):

- **Mounts below `/transfer_root`**: each path in `--mount-directories`,
  the logs directory and the credentials file (`--creds-file`, read-only)
  are mounted at the same path below `/transfer_root` in the agent
  container. Mounts are ordered parent before child, and each destination
  appears once. `--enable-mount-directory` is now always passed. Before, the
  logs directory was mounted at `/tmp` (so `--log-dir` didn't match, the
  `--logs-directory` bug) and the paths at their own location.
- **Path checks**: an empty path (including `--mount-directories=`), a path
  with `:`, a path that resolves to `/`, or one whose symbolic links can't
  be resolved fails with Python's `Invalid value for [FLAG]: Cannot mount
  the path [P] to the agent container: ...`. Relative paths and `~` are
  resolved against the working directory and home. A credentials file that
  a writable mount exposes at another path, or through a symbolic link,
  fails with Python's read-only errors. All commands are built before any
  container starts, so a bad path stops the install. `/` in
  `--mount-directories` still mounts the whole filesystem.

gcloud-go still mounts a credentials file only when `--creds-file` is given.
Python falls back to the ADC file, which gcloud-go's `install` has never
done.

## Vector Search 595.0.0 (#2381)

Implemented:

- **`--force` on `vector-search collections delete`** (595.0.0): sends
  `force=true`, so the collection's indexes and data objects are deleted
  too.
- **`--included-fields` / `--excluded-fields` on `collections
  export-data-objects`** (595.0.0, mutually exclusive): they set the request
  body's `fieldFilter.includedFields.fields` or
  `fieldFilter.excludedFields.fields` on top of the `--config-file` body.
- The Vector Search commands now honour
  `api_endpoint_overrides/vectorsearch`.

No code change needed:

- **`vector-search collections indexes update`** (beta/GA): gcloud-go has
  not ported the `collections indexes` subgroup (nor `data-objects`, see
  #1976), so `update` comes with it. The `_create`/`_update` partial changes
  are help text.

## Breaking Changes 590.0.0–594.0.0 (#2132)

- **`ACCOUNT_NAME` positional takes precedence over `--account`** on
  `gcloud auth print-access-token`, `print-identity-token`, `login`,
  `application-default login` and `activate-service-account` (594.0.0) —
  gcloud-go's `auth print-access-token` already preferred the positional
  (now covered by `TestAuthPrintAccessTokenPositionalWins`); its usage line
  and `activate-service-account`'s now say `ACCOUNT_NAME`. gcloud-go's
  `print-identity-token`, `login` (with `--cred-file`) and
  `application-default login` take no account positional.
- **`ACCOUNT_ID` positional of `gcloud billing accounts
  get-iam-policy|set-iam-policy|add-iam-policy-binding|remove-iam-policy-binding`
  always required and preferred over `--account`** (594.0.0) — gcloud-go
  already requires `ACCOUNT_ID` (`cobra.ExactArgs`) and never fell back to
  `--account`; no change.
- **`PROJECT_ID` positional of `gcloud compute shared-vpc` commands always
  required** (594.0.0) — gcloud-go's `compute shared-vpc` commands are
  not-yet-implemented stubs; the rule applies when they are ported.
- **`--evaluation-spec` of `gcloud beta app-lifecycle-manager flags
  create|update` uses `defaultVariant`/`defaultAllocation`/`variantId`/
  `allocationId`** (593.0.0) — gcloud-go has not ported
  `app-lifecycle-manager flags`.
- **Datastore and Firestore emulators require Java 25** (592.0.0) —
  `gcloud emulators datastore start` now checks for a Java 25+ JRE on PATH
  before starting the emulator, with gcloud-python's
  `java.RequireJavaInstalled` error messages (`internal/cli/emulators_java.go`).
  `emulators firestore start` is still a stub in gcloud-go.
- **Docker images drop the system Python and C compiler; `CLOUDSDK_PYTHON`
  must be unset** (592.0.0) — packaging of Google's Docker images only;
  gcloud-go is a single static binary and does not use Python.
- **`gcloud components update` stuck on macOS for 590.0.x** (591.0.0) and
  **removed `gcloud-man-pages`, `app-engine-grpc` and `cloud-build-local`
  components** (590.0.0) — gcloud-go has no component manager (only
  `components repositories`), so nothing to change.

## AI 590.0.0–594.0.0 (#2133)

- **`--system-labels` of `gcloud ai model-garden models deploy` no longer
  ignored for Model Garden and Hugging Face models** (594.0.0) — gcloud-go
  has not ported `ai model-garden models deploy` (only `describe` and
  `list`).
- **`gcloud beta ai endpoints deploy-model` requests automatic resources
  for Gemini on GDC connected endpoints** (590.0.0) — beta-only client-side
  defaulting driven by `--machine-type`/`--accelerator`/replica flags.
  gcloud-go's `ai endpoints deploy-model` sends the `DeployModelRequest`
  from `--config-file` as written, so callers choose `automaticResources`
  or `dedicatedResources` themselves.
- **Agent runtimes (`--to-revisions`, `--always-latest`,
  `--clear-dns-peering-configs`, hidden `update-traffic` and `revisions`
  commands), `ai task-stores`, `endpoints mutate-deployed-model` and the
  `--runtime` flag** — alpha/beta or hidden surfaces gcloud-go has not
  ported.

## Agent Registry 591.0.0–594.0.0 (#2135)

- **`gcloud agent-registry skills` (incl. IAM commands), `skills revisions`,
  `publishers`, `findings` (591.0.0) and `skill-encryption-spec`,
  `skills revisions download` (594.0.0) promoted to GA** — ported in
  `internal/cli/agent_registry_ga.go` against the agentregistry **v1** API.
  The vendored `google.golang.org/api/agentregistry/v1` client only carries
  the skills IAM methods, so these commands call the v1 REST API directly;
  they honour `api_endpoint_overrides/agentregistry` and `--endpoint-mode`
  (gcloud-python's API map lists no agentregistry regional endpoints, so
  `regional-preferred` uses the global endpoint). `revisions download` GETs
  `download/v1/{name}?alt=media` in one request (Python's ranged/parallel
  download is an optimisation), then, like Python, extracts a ZIP payload
  next to it and removes the archive.
- **`--scanning-state` removed from `skills create|update`** (592.0.0) —
  never added in gcloud-go; `--scanning-policy` sets
  `scanningConfig.policy` (update mask `scanningConfig`).
- **`skills create --payload` uploads the ZIP as the initial revision**
  (594.0.0) — gcloud-go sends it as
  `initialRevision.archiveUploadSource.archiveContent`.

## Agent Identity 590.0.0–593.0.0 (#2134)

- **`gcloud agent-identity auth-providers authorizations
  get-iam-policy|set-iam-policy|add-iam-policy-binding|remove-iam-policy-binding|test-iam-permissions`
  promoted to GA** (593.0.0) — the GA track calls the agentidentity **v1**
  API (alpha/beta still use v1alpha). gcloud-go follows GA, so these
  commands now use the v1 client (`gcp.Clients.AgentIdentityAt`, which
  replaces `AgentIdentityAlpha`); `--endpoint-mode` is unchanged
  (`regional_endpoint_compatibility: SUPPORTED`). v1 `getIamPolicy` is a GET.
- **Cross-App Access (`--xaa-auth-provider-*`) and Connector Reference
  (`--connector-reference-auth-provider*`) flags on `gcloud agent-identity
  auth-providers create|update`** (593.0.0) — gcloud-go builds the
  `AuthProvider` body from `--config-file`, where these map to
  `authProviderTypeParams.xaaAuthProvider` and
  `authProviderTypeParams.connectorReferenceAuthProvider`. The vendored
  `google.golang.org/api` v0.307.0 `agentidentity/v1` client has no such
  fields, so they are dropped from the request until the module is bumped
  (v0.317.0 has them, but that bump also removes APIs gcloud-go uses, e.g.
  the Data Catalog v1 entry groups and Bigtable `RestoreTableRequest.Table`).
- **`gcloud beta agent-identity auth-providers resolve-authorization`**
  (590.0.0) — alpha/beta only; not ported.
- **auth-provider IAM command YAMLs split per track** — GA uses the v1 API,
  which gcloud-go's auth-provider IAM commands already call.

## AlloyDB 590.0.0–594.0.0 (#2136)

gcloud-go's `alloydb instances create|create-secondary|update` take the
`Instance` body from `--config-file` and call
`google.golang.org/api/alloydb/v1` (v0.307.0), so the new flags map to body
fields rather than gcloud-go flags:

- **`--[no-]enable-psc-auto-dns` and `--[no-]enable-psc-auto-connection-policy`**
  (593.0.0, GA) — set `pscInstanceConfig.pscAutoDnsState`
  (`PSC_AUTO_DNS_STATE_ENABLED|…_DISABLED`) and
  `pscInstanceConfig.pscAutoConnectionPolicyState` (`ENABLED|DISABLED`) in
  the config file; both fields exist in the vendored v1 client.
- **`--autoscaler-target-connections-count`** (592.0.0, GA) — maps to
  `autoScalingConfig.policy.connectionsCount.targetCount`. The vendored v1
  client has no `connectionsCount`, so the field is dropped until
  `google.golang.org/api` is bumped.
- **Autoscaler flags promoted to GA** (592.0.0) — `autoScalingConfig` is
  already settable via `--config-file`; gcloud-go has no track split.
- **`z4d-highmem-16-standardlssd` machine type** (594.0.0) —
  `machineConfig.machineType` is a free-form string in the config file.
- **`--connection-pooling-authproxy-pooler-scaling-type`** (592.0.0) and
  **`--enable-public-dns`** (590.0.0) — beta-only; `--enable-lakehouse-integration`
  on `clusters update` is alpha-only.
- **AlloyDB Auth Proxy v1.17.2 in `gcloud alloydb connect`** (592.0.0) —
  gcloud-go has not ported `alloydb connect`.

## Apigee 590.0.0 (#2137)

No code change needed:

- **mTLS `UnauthorizedRequestError` fix** (590.0.0) — Python's
  `command_lib/apigee/request.py` now builds the organization's host from
  parts: it inserts `mtls` when `context_aware/always_use_mtls_endpoint` or
  `context_aware/use_client_certificate` is set (e.g.
  `apigee.us.rep.mtls.googleapis.com`), and ends the host with
  `core/universe_domain` rather than a hard-coded `googleapis.com`. gcloud-go
  does not implement mTLS client certificates (see #1806). Its API clients
  also do not honour `core/universe_domain`. So `gcp.ApigeeHostForLocation`
  keeps returning the non-mTLS `googleapis.com` hosts, which match Python's
  default configuration.

## App Engine 590.0.0–592.0.0 (#2138)

No code change needed:

- **`vpc_access` in `app.yaml` for `gcloud app deploy`** (592.0.0, Direct VPC
  egress for the standard environment) — gcloud-go's `app deploy` is still a
  stub (#299). The setting applies once `app deploy` is ported.
- **`gcloud beta app migrate-to-run` changes** (590.0.0 region defaulting to
  the App Engine application's region; 591.0.0 masked environment variable
  values in the printed `service.yaml`; 592.0.0 `--from-image`,
  `--destination-repository` and the export-failure reason) — the command is
  beta-only and gcloud-go has not ported it (see the 589.0.0 note below).
- **Java SDK 5.2.0** (592.0.0) and **`app-engine-python` 1.9.119** (590.0.1)
  — bundled SDK components that gcloud-go does not ship.

## App Hub 592.0.0 (#2139)

No code change needed:

- **`MULTI_REGIONAL` choice for `--scope-type` on `apphub applications
  create`** (592.0.0) — gcloud-go's `applications create` takes the
  `Application` body from `--config-file` and has no `--scope-type` flag.
  `scope.type` is a free-form string in the vendored `apphub/v1` client, so
  `scope: {type: MULTI_REGIONAL}` already reaches the API.

## App Lifecycle Manager 593.0.0–594.0.0 (#2140)

Implemented (#2218):

- **`gcloud app-lifecycle-manager` promoted to GA** (593.0.0). gcloud-go now
  has the eight GA subgroups: `releases`, `rollout-kinds`, `rollouts`,
  `saas`, `tenants`, `unit-kinds`, `unit-operations` and `units`, each with
  `create`, `delete`, `describe`, `list` and `update` (40 commands) over
  `saasservicemgmt/v1` (`internal/cli/app_lifecycle_manager.go`). As noted
  for 589.0.0, the deprecated `saas-runtime` alias is not added.
- **`unit-kinds create|update --application-template-component`,
  `--application-template-component-revision`,
  `--composite-ref-application-template`, `--composite-ref-revision`** and
  **`unit-kinds update --clear-application-template-component`** (593.0.0).

Not applicable (GA track only):

- **`flags create --with-default-evaluation`** (594.0.0). The release note
  is for `gcloud beta app-lifecycle-manager flags create`. The `flags`
  subgroup (`flags`, `flags attributes|releases|revisions`, `flags
  pull|push`) is ALPHA/BETA only in 594.0.1, so it is not ported. Arguments
  marked `release_tracks: [ALPHA, BETA]` inside GA commands
  (`rollouts create --flag-release`, `units create|update --flag-revisions`,
  `unit-operations create|update --flag-update`) are left out as well.

## Artifact Registry 592.0.0–594.0.0 (#2141)

Implemented:

- **`artifacts attachments download` validates attachment file names**
  (592.0.0). gcloud-go now names each downloaded file the way Python does:
  the file's `artifactregistry.googleapis.com/file_name` annotation (fetched
  with `files.get`), else the unescaped part of the file ID after its last
  `:`. It previously used the file resource's base name. It then rejects
  names that are empty or blank, `.` or `..`, contain `/`, `\` or NUL, start
  with a Windows drive, or resolve through a symlink to outside
  `--destination`. The error is `Invalid attachment file name: NAME`.
- **`artifacts print-settings` rejects non-default-universe service account
  credentials** (`command_lib/artifacts/print_settings/credentials.py`). A
  `--json-key` file, or a stored service account credential, whose
  `universe_domain` is not `googleapis.com` now fails with Python's
  messages.

No code change needed:

- **`URI` positional of `artifacts vulnerabilities list` renamed to
  `ARTIFACT_URI` in help text** (594.0.0) — help text only. gcloud-go's
  `vulnerabilities list` takes the image via `--image` rather than a
  positional.
- **Help-text example updates** for `artifacts docker images list`
  (regional `*-docker.pkg.dev` hosts) and `artifacts repositories
  add-iam-policy-binding` (adds `--location`) — gcloud-go does not carry
  these examples.

## Assured Workloads 594.0.0 (#2142)

Implemented:

- **`WORKLOAD_ID` positional of `assured workloads create` renamed to
  `WORKLOAD`** (594.0.0). gcloud-go's usage line and its two positional
  errors now use the new name, matching gcloud-python 595.0.0:
  `argument [WORKLOAD]: At most one of [[WORKLOAD] --external-identifier |
  --workload-id] can be specified.` and `Invalid value for [WORKLOAD]: Flag
  cannot be used with --version=v1. …`.

No code change needed:

- **Hidden alpha-only commands** `assured compliance-reports aggregate|describe`,
  `assured compliance-reports control-summaries list`,
  `assured compliance-summaries list` and `assured finding-summaries list`,
  with their `--compliance-report`, `--location`, `--start-time`,
  `--end-time` and `--view` flags (`command_lib/assured/flags.py`) — hidden
  and on the alpha track only; gcloud-go follows GA.
- **Hidden `--view` flag on the violations commands** — gcloud-go has not
  ported `assured workloads violations`.

## Audit Manager 591.0.0–593.0.0 (#2143)

Implemented:

- **`gcloud audit-manager audit-schedules describe AUDIT_SCHEDULE`**
  (591.0.0) — gets the schedule by its full resource name
  (`projects|folders|organizations/…/locations/…/auditSchedules/…`).
- **`--parameter-overrides` on `audit-manager audit-schedules create`**
  (593.0.0) — inline JSON/YAML or a `.json`/`.yaml` file holding a
  non-empty map from cloud control resource name to `{parameters: [...]}`.
  Keys are validated against gcloud-python's schema (`name`,
  `parameterValue` with `stringValue`, `boolValue`, `numberValue`,
  `stringListValue.values`, and `oneofValue` up to three levels deep).
  The vendored `google.golang.org/api` v0.307.0 `auditmanager/v1` client has
  no `parameterOverrides` field, so when the flag is given the schedule is
  created over REST. ArgObject's `KEY=VALUE` shorthand is not supported.

No code change needed:

- **`--parameter-overrides` on `audit-reports generate` and `audit-scopes
  generate`** (593.0.0) — gcloud-go has not ported those commands (its
  `audit-reports` and `audit-scopes` commands are stubs).
- **`--endpoint-mode` on `audit-schedules describe`** (regional endpoints)
  — gcloud-go's other `audit-schedules` commands do not offer it either;
  requests go to the global endpoint.
- **`audit-schedules create` help-text examples** — gcloud-go does not carry
  them.

## Beyondcorp 591.0.0–592.0.0 (#2144)

No code change needed:

- **`--dispatch-info-output-type` on `beyondcorp security-gateways
  create|update`, and upstream `dispatchInfo` on `security-gateways
  applications create|update`** (591.0.0, repeated in 592.0.0) — gcloud-go's
  gateway and application `create`/`update` take the resource body from
  `--config-file`. Set `proxyProtocolConfig.contextualHeaders.dispatchInfo.outputType`
  on the gateway, or `contextualHeaders.dispatchInfo.outputType` on an
  application upstream. The vendored `beyondcorp/v1` client already has
  `ContextualHeaders.DispatchInfo`.
- **`gcloud beta beyondcorp app` and `client-connector` groups removed**
  (592.0.0) — beta-only groups that gcloud-go never implemented (see the
  589.0.0 note below).

## BigLake 590.0.0–594.0.0 (#2145)

gcloud-go implements only `gcloud biglake iceberg catalogs`, whose `create`
and `update` take the catalog body from `--config-file` (see the
584.0.0–589.0.0 note below), so no item needs a code change:

- **`federated` value for `--catalog-type`** (590.0.0), and the GA promotion of
  **`--federated-catalog-identity-mode`** and
  **`--metadata-service-directory-name`** on `iceberg catalogs create|update`
  (590.0.0) — set `catalog-type` and the `federated-catalog-options` object
  (`identity-mode`, `metadata-service-directory-name`) in the
  `--config-file` payload. The same applies to the other
  federated-catalog options Python's `create`/`update` gained (generic
  Iceberg `--catalog-url`, `--auth-type`, `--oauth2-server-url`,
  `--oidc-audience`, `--warehouse`, `--custom-headers`, `--trust-config`,
  and the Glue/Snowflake/Unity role and principal flags).
- **`--clear-kms-key` on `iceberg catalogs update`** — Python sends an empty
  `encryption-config.kms-key-name` with update-mask path
  `encryption_config.kms_key_name`. In gcloud-go, pass
  `--update-mask=encryption_config.kms_key_name` with a config file that
  omits the key.
- **`--snowflake-user-identity-federation-role`** (593.0.0) and
  **`--workday-api-client-client-id`** (592.0.0) on `iceberg catalogs
  create|update` — beta/alpha-only; gcloud-go follows GA (they are also
  settable as `federated-catalog-options` keys).
- **`gcloud biglake iceberg views`** promoted to beta (594.0.0) — still
  alpha/beta-only, so not ported.
- **`--kms-key` / `--clear-kms-key` on `hive catalogs create|update`**
  (592.0.0, beta) and **`data-product-sharing unpublish` promoted to GA**
  (594.0.0) — gcloud-go has not ported the `hive` or `data-product-sharing`
  subgroups; these land when those subgroups are added.

## BigQuery 590.0.1–593.0.0 (#2146)

No item needs a gcloud-go code change:

- **`bq` CLI changes** (593.0.0: the Python UDF build-status message in
  `bq query` and build-status columns in `bq show --routine`, the
  regional-endpoint `--api` discovery fix, `--condition_expression`,
  `--condition_title` and `--condition_description` on `bq mk|update
  --reservation_assignment`, and removal of `--multi_region_auxiliary` and
  the `multiRegionAuxiliary` column) — these target the standalone Python
  `bq` binary in `platform/bq/`, as in the earlier BigQuery notes. gcloud-go's
  `bq` group only wraps the BigQuery Migration API (`bq migration-workflows`).
- **Bundled `PyYAML` and `certifi` / `httplib2` CA updates** (590.0.1,
  591.0.0, 593.0.0) — Python dependencies that gcloud-go does not ship. Go
  uses the system trust store.
- **New alpha group `gcloud alpha bq migration`** (`metadata extract`,
  `query-logs extract`, `translate`, `translate-batch`, `translate-metadata`,
  `translation describe|generate-source-ddl`, `validation configure|run`,
  and hidden `lineage describe`) — alpha-only; gcloud-go follows GA.

## Certificate Authority Service 590.0.0 (#2147)

Implemented:

- **`--filter` on `privateca subordinates list`** (590.0.0) — gcloud-go now
  sends `(FILTER) AND type:SUBORDINATE` as the server-side filter, as
  Python does (plain `type:SUBORDINATE` without `--filter`). `roots list`
  likewise sends Python's `FILTER AND type:SELF_SIGNED`. Both commands now
  page through every result; before, they fetched only the first page,
  filtered by type on the client, and ignored `--filter`.

## Certificate Manager 590.0.0–594.0.1 (#2148)

No code change needed:

- **`certificate-manager certificates create` rewritten from a declarative
  YAML command to Python** (`surface/certificate_manager/certificates/create.py`,
  with `--certificate-file`, `--private-key-file`, `--domains`,
  `--dns-authorizations`, `--issuance-config` and `--scope` moved into
  `command_lib/certificate_manager/flags.py`). The flags and request are
  unchanged: short DNS authorization and issuance config IDs still expand
  under the certificate's location. gcloud-go's `certificates create` takes
  the `Certificate` body from `--config-file`, so it is unaffected.
- **Hidden alpha-only `certificate-manager observed-certificates
  describe|list`** — gcloud-go follows GA.

## Access Context Manager 590.0.0–594.0.1 (#2149)

Implemented:

- **Server-side `--filter` on `access-context-manager cloud-bindings list`**
  — Python's `ProcessFilter` hook now sends `--filter` unchanged as the
  request's `filter` (it previously converted camelCase to snake_case), and
  the help documents the values the server accepts (`principal:groupKey`, the
  default; `principal:serviceAccount OR
  principal:serviceAccountProjectNumber`; `principal:federatedPrincipal`;
  snake_case also accepted). gcloud-go previously ignored `--filter` here; it
  now sends it as the request `filter`.

No code change needed:

- **`restrictedClientApplication` scopes in `scopedAccessSettings` for
  federated principals** (`cloud_bindings/create.yaml`, `update.yaml` help
  text) — gcloud-go's `cloud-bindings create|update` send the
  `GcpUserAccessBinding` from `--config-file` without client-side
  validation, so these scopes already reach the server.
- **Removed one-day cap on `--session-length`** (`command_lib/accesscontextmanager/cloud_bindings.py`)
  — gcloud-go has no `--session-length` flag. Session settings are set in
  the `--config-file` body.

## Cloud Backup DR 592.0.0–594.0.0 (#2150)

Not yet implemented. Every gcloud-go `backup-dr` command is still a "not
yet implemented" placeholder (see the 584.0.0–585.0.0 note below), so none
of these changes can be applied until the group is ported:

- **Groups promoted to GA**: `applied-auto-protection-policies`,
  `auto-protection-bindings`, `auto-protection-policies`,
  `binding-matching-resources` (592.0.0), and `restore-templates`,
  `restore-template-executions`, `restore-verification-plans`,
  `restore-verification-plan-associations` (593.0.0). These are now on the
  GA track gcloud-go follows, so a port should include them (and not only
  the original twelve groups).
- **`applied-auto-protection-policies list`**: `--location` is now required
  with no `-` default (592.0.0), and `--location=-` is rejected because
  listing across all locations is not supported (594.0.0).
- **`backup-plans update --backup-rules-from-file` fixes** (592.0.0): an
  empty `backup-rules` list no longer fails with `update mask is required`,
  and `--compute-instance-properties` / `--disk-properties` given in the
  same command are no longer cleared.
- **`backup-plans create`**: the `netapp.<UNIVERSE_DOMAIN>/Volume` resource
  type is documented, and the backup-rule flag is now track-aware.
- **Hidden additions** `backup-insight-plans link-dataset|unlink-dataset`
  and `backups purge-insights` — hidden; port alongside the group if they
  reach GA.

## Cloud Bigtable 590.0.0–593.0.0 (#2151)

gcloud-go's `bigtable tables create|update` and `schema-bundles
create|update` take the resource body from `--config-file`, and the
vendored `bigtableadmin/v2` client has every new field, so no item needs a
code change:

- **`--timestamp-granularity=millis|micros` on `tables create`** (591.0.0)
  — set `granularity: MILLIS|MICROS` on the `Table` body.
- **`--automated-backup-keep-hot-duration` on `tables create|update`** and
  **`--clear-automated-backup-keep-hot-duration` on `tables update`**
  (592.0.0) — set `automatedBackupPolicy.keepHotDuration` in the body. To
  clear it, pass `--update-mask=automatedBackupPolicy.keepHotDuration` with
  the field omitted. The alpha-only flag on `tables restore` is not ported.
- **`--avro-schema-path` on `schema-bundles create|update`** (592.0.0) —
  set `avroSchema.jsonSchemas` in the `SchemaBundle` body.
- **`clusters update`** — the GA class is unchanged apart from
  `DefaultUniverseOnly`. `--node-scaling-factor` is alpha-only.
- **Hidden `instances apply-ddl`** (`--ddl`, `--ddl-file`) — hidden and
  alpha/beta-only.
- **Go rebuilds of the bundled `cbt` component** for CVE-2026-39820,
  CVE-2026-94439 (Go 1.26.4 / 1.26.9) and CVE-2026-81870
  (`go.opentelemetry.io/otel/sdk` 1.45.0) — these apply to Python's
  bundled `cbt` binary. gcloud-go already depends on otel/sdk 1.45.0. Its
  `go.mod` still declares `go 1.26.0`, which CI and release builds use, so
  raising that is tracked separately.

## Cloud Build 590.0.0–594.0.1 (#2152)

No code change needed:

- **Alpha-only `--network-attachment`, `--route-all-traffic` and
  `--disable-public-ip-address` removed from `builds worker-pools create`**
  (`surface/builds/worker_pools/create.py`) — gcloud-go never had these
  alpha flags.
- **Hidden alpha-only `builds pipelines triggers apply|delete|describe|list`**
  — gcloud-go follows GA.

## Cloud Composer 594.0.0 (#2153)

Implemented:

- **`--rollback-image-version` on `composer environments update`**
  (594.0.0). gcloud-go gets the environment and requires a Composer 3+
  image version (`Cannot specify rollback-image-version. Composer version 3
  or greater is required.`) and at least one
  `config.softwareConfig.imageVersionRollbackTargets` entry (`No rollback
  targets available for this environment.`). It then confirms with Python's
  prompt (`Rollback aborted by user.` on no) and patches
  `config.softwareConfig.imageVersion` to the first target with update mask
  `config.software_config.image_version`. The flag replaces `--config-file`
  (now required only without it) and cannot be combined with
  `--update-mask`. Python's prompt fails when stdin is not interactive
  unless `--quiet` is given; gcloud-go's shared prompt proceeds instead.

No code change needed:

- **Airflow RBAC flags (`--airflow-rbac-*`) and
  `--operation-settings-strategy` on `environments create|update`** —
  track-gated to alpha/beta; gcloud-go follows GA.

## Cloud DNS 591.0.0 (#2154)

Implemented:

- **`--endpoint-ip` optional on `gcloud beta dns outbound-endpoints create`**
  (591.0.0). The command is alpha/beta-only in Python, but gcloud-go already
  ships it (see the 589.0.0 note), so it follows suit. Without it, gcloud-go
  omits `endpointIp` and the server allocates an IPv4 address from
  `--subnetwork`. The help text is Python's.

No code change needed:

- **`dns managed-zones update` labels handling** — Python now computes the
  labels diff with `labels_util.Diff.FromUpdateArgs`, fetches the zone only
  when labels may change, and skips the labels update when nothing changes.
  gcloud-go's `managed-zones update` patches the zone from `--config-file`
  and has no label flags.

## Cloud Dataflow 590.0.0–594.0.0 (#2155)

Not yet implemented:

- **`gcloud dataflow config-store-settings` promoted to GA** (590.0.0) —
  the group (`create`, `delete`, `describe`, `list`, `resolve`) is now on
  the GA track gcloud-go follows, but gcloud-go has not ported it. When it
  is ported, include the 594.0.0 change: project-level settings accept a
  project ID as well as a project number.

## Cloud Dataplex 590.0.0–592.0.0 (#2156)

Implemented (on gcloud-go's `dataplex datascans create SCAN
--type=data-documentation`, its equivalent of Python's `datascans create
data-documentation`):

- **`--sql-dialect=GOOGLE_SQL|SPARK_SQL`** (592.0.0) — sets
  `dataDocumentationSpec.sqlDialect`. Other values fail with Python's
  argparse-style invalid-choice error.
- **`--custom-instructions`** (592.0.0) — sets
  `dataDocumentationSpec.customInstructions`. The vendored
  `google.golang.org/api` v0.307.0 `dataplex/v1` client lacks the field, so
  when the flag is given the scan is created over REST.

Both flags are rejected with other `--type` values.

No code change needed:

- **`--custom-instructions`, `--clear-custom-instructions` and
  `--sql-dialect` on `datascans update data-documentation`** — gcloud-go
  has not ported `datascans update`.
- **`dataplex dbt metadata-jobs create` fixes** (590.0.0: dotted dbt
  resource names, and colliding Dataplex entry IDs now warn instead of
  failing) — gcloud-go has not ported `dataplex dbt` (`metadata-jobs` is
  still a placeholder).

## Cloud Dataproc 591.0.0–592.0.0 (#2157)

Implemented:

- **`dataproc clusters export` drops non-importable fields** — gcloud-go
  previously printed the cluster exactly as returned by the API. It now
  applies Python's export filtering: Dataproc-generated `goog-dataproc-*`
  labels and the cluster-specific `hdfs:dfs.namenode.*-address` /
  `dpgke:dpgke.unstable.outputOnly.*` properties are dropped; so are
  `projectId`, `clusterName`, `clusterUuid`, `status`, `statusHistory`,
  `metrics`, `lifecycleConfig.idleStartTime` / `autoDeleteTime`, and each
  instance group's `instanceNames`, `isPreemptible` and
  `managedGroupConfig`. Since 591.0.0, when any `*FlexibleConfig` is set,
  `masterConfig`, `workerConfig`, `secondaryWorkerConfig`,
  `gceClusterConfig.zoneUri` and `master:` / `primary_worker:` /
  `secondary_worker:` software properties are dropped too.

No code change needed:

- **`--master-flexible-config`, `--worker-flexible-config` and
  `--secondary-worker-flexible-config` promoted to GA** on `clusters
  create|update` and `workflow-templates set-managed-cluster` (591.0.0) —
  gcloud-go takes the cluster body from `--config-file`, where the
  `*FlexibleConfig` fields (present in the vendored `dataproc/v1` client)
  can be set.
- **Hidden `dataproc environments` and `environments revisions`** groups
  (with `--python-packages-repository`) — hidden; not ported.

Not yet possible:

- **`--scheduling-timeout` and `--requested-run-duration` on `clusters
  create`** (592.0.0, Dynamic Workload Scheduler) — Python sets
  `config.schedulingConfig.schedulingTimeout` / `requestedRunDuration`
  (and extends the operation wait by the scheduling timeout). The vendored
  `google.golang.org/api` v0.307.0 `dataproc/v1` client has no
  `ClusterConfig.SchedulingConfig`, so the field is dropped from
  `--config-file` until the client is bumped.

## Cloud Datastream 592.0.0 (#2158)

No code change needed:

- **`datastream private-connections create` dropped `--labels`** (592.0.0
  fix) — gcloud-go's `private-connections create` takes the
  `PrivateConnection` body, including `labels`, from `--config-file` and
  sends it unchanged, so it never had this bug.
- **`streams update` docstring fix** — no behaviour change.

## Cloud Filestore 590.0.0–594.0.1 (#2159)

No code change needed:

- **Hidden beta-only `filestore instances networks add|update`** with
  their `--name`, `--connect-mode`, `--address-mode`,
  `--psc-endpoint-creation-mode`, `--ip-address` and `--psc-connection-id`
  flags (`command_lib/filestore/instances/flags.py`) — hidden and
  beta-only; gcloud-go follows GA.

## Cloud IAM 590.0.0–594.0.0 (#2160)

Implemented (`iam workload-identity-pools create-cred-config`):

- **`--actor-token-field-name` and `--actor-token-type`** (593.0.0) — the
  actor token field is added to `credential_source.format` and
  `actor_token_type` (default `urn:ietf:params:oauth:token-type:jwt`) to
  the config, with Python's validation errors (`--actor-token-type`
  requires `--actor-token-field-name`; the field name needs
  `--credential-source-file`, a JSON source and
  `--credential-source-field-name`, and must differ from it). A file
  source now defaults `format.type` to `json` when a field name is given,
  and rejects types other than `json`/`text`.
- **`--credential-source-file` combined with `--credential-cert-path`**
  (593.0.0) for certificate-bound token exchanges — the file source gains a
  `certificate` block; the subject token type stays JWT; mTLS STS
  endpoints are used.
- **X.509 output matches Python** — gcloud-go previously wrote the
  certificate, key and trust chain paths inline in
  `credential_source.certificate`. It now writes Python's block
  (`use_default_certificate_config: true` or
  `certificate_config_location`, plus `trust_chain_path`), requires
  `--credential-cert-private-key-path`, and writes the workload certificate
  config (`{"cert_configs": {"workload": {"cert_path", "key_path"}}}`) to
  `--credential-cert-configuration-output-file` or
  `certificate_config.json` in the gcloud config directory.

No code change needed / not yet ported:

- **`--vendor-type` on `workforce-pools providers create-oidc|create-saml|
  update-oidc|update-saml`** (590.0.0) — gcloud-go's `workforce-pools
  providers create|update` take the provider from `--config-file`, and the
  vendored client has `vendorType`.
- **`--attribute-sync-interval` / `--clear-attribute-sync-interval`**
  (594.0.0) — `workforcePoolProvider.attributeSyncInterval` is missing from
  the vendored `google.golang.org/api` v0.307.0 `iam/v1` client, so it is
  dropped from `--config-file` until the client is bumped.
- **`--discovery-uri` and `--actor-providers` on `workload-identity-pools
  providers create-oidc|update-oidc`** (591.0.0) — gcloud-go has only a
  generic `providers create` (`--type`, `--issuer-uri`, ...) and has not
  ported `create-oidc`/`update-oidc`.
- **`--organization` on `workload-identity-pools describe|list`** —
  alpha-only.
- **New flags in `command_lib/iam/flags.yaml`** (custom user/group
  attributes, `--user-type`, allowed custom claims, workload identity
  federation client/issuer) — for commands gcloud-go has not ported or
  that take `--config-file`.

## Cloud Infrastructure Manager 592.0.0 (#2161)

Implemented:

- **Paid Terraform version warning on `infra-manager deployments apply`**
  (592.0.0). gcloud-go now does what Python does. It takes the version
  pinned by the `--config-file` deployment's `tfVersionConstraint` (or else
  the existing deployment's); only an exact `X.Y.Z` / `=X.Y.Z` constraint
  counts. If `terraformVersions/X.Y.Z` exists in the location, it warns
  `Terraform version X.Y.Z is a paid version and will incur charges for
  deployments. ...` for 1.6.0 and later. The pre-existing Python warning
  `Terraform version X.Y.Z is DEPRECATED|OBSOLETE.` is added at the same
  time. Lookup failures are ignored, as in Python.

## Cloud Key Management Service 592.0.0–593.0.0 (#2162)

Implemented:

- **`kms locations list` default table with `HSM_SINGLE_TENANT_AVAILABLE`**
  (593.0.0). gcloud-go previously printed YAML without `--format`. It now
  prints Python's `table(locationId, metadata.hsmAvailable,
  metadata.ekmAvailable, metadata.hsmSingleTenantAvailable)`, with
  booleans as `True`/`False` and `Listed 0 items.` when empty.
- **`kem-ecdh-p256` / `kem-ecdh-p384` for `--default-algorithm`** (592.0.0).
  gcloud-go now maps Python's kebab-case choices to the API enum (for
  example `kem-ecdh-p256` to `KEM_ECDH_P256`) on `kms keys create
  --default-algorithm` and `kms keys versions create --algorithm`. Before,
  it sent the value unchanged, so only enum names worked. The vendored
  client already lists the new algorithms. `kms keys update` takes
  `versionTemplate.algorithm` from `--config-file`.

## Cloud Logging 590.0.0–594.0.1 (#2163)

No code change needed:

- **`logging operations list`** (`surface/logging/operations/list.py`) —
  the help now lists the supported request types (`CopyLogEntries`,
  `CreateBucket`, `UpdateBucket`, `MoveBucket`, `CreateLink`,
  `DeleteLink`, `SelectiveRedaction`). The rest of the change is code
  formatting; there is no behaviour change.

## Cloud Managed Kafka 590.0.0–594.0.1 (#2164)

No code change needed:

- **Hidden alpha-only `--binary-version` / `--kafka-version` on
  `managed-kafka clusters update`** (`clusters/update.yaml`,
  `command_lib/managed_kafka/flags.yaml`; the two-step Kafka version
  upgrade) — hidden and alpha-only; gcloud-go follows GA. gcloud-go's
  `clusters update` takes the `Cluster` body from `--config-file`.

## Cloud Memorystore 591.0.0–593.0.0 (#2165)

Implemented:

- **`gcloud redis clusters` basic auth commands promoted to GA** (591.0.0).
  gcloud-go now has Python's `redis clusters create-token-auth-user CLUSTER
  --token-auth-user`. It also has `token-auth-users list|describe|delete`
  (`--cluster`; delete sends `force=true` after Python's confirmation
  prompt), `token-auth-users create-auth-token USER`, and `token-auth-users
  auth-tokens list|describe|delete` (`--cluster --token-auth-user`), all
  with `--region`. The list tables are Python's (`TOKEN_AUTH_USER_NAME,
  STATE`; `AUTH_TOKEN_NAME, TOKEN, CREATE_TIME, STATE`, sorted by
  `createTime`). gcloud-go's earlier `add-token-auth-user --user` is kept.
  `--auth-mode` on `clusters update` (also GA now) is set through
  `authorizationMode` in `--config-file`.

No code change needed:

- **`ipVersion` key in `memorystore instances create --endpoints`**
  (593.0.0) — alpha/beta-only (`_create_alpha.yaml`, `_create_beta.yaml`).
- **Hidden alpha-only `--zonal-failure-emulation-spec` /
  `--clear-zonal-failure-emulation-spec` on `redis clusters create|update`**.

## Cloud Resource Manager 590.0.0 (#2166)

Not yet implemented:

- **`resource-manager boundaries`** (`create`, `delete`, `describe`,
  `list`, `update`), **`boundary-configs`** (`describe`, `update`) and
  **`capability-configs`** (`create`, `delete`, `describe`, `list`,
  `update`) promoted to GA (590.0.0) — these groups are now on the GA
  track gcloud-go follows, but gcloud-go has not ported them. They use
  `cloudresourcemanager/v3`, scoped by `--organization` / `--folder` (and
  `--project` for capability-configs, per the updated
  `command_lib/resource_manager/capability_configs` flags). The vendored
  `google.golang.org/api` v0.307.0 client has the `CapabilityConfigs`
  services but no `Boundaries` / `BoundaryConfig`, so boundaries need a
  client bump or raw REST.

No code change needed:

- **`resource-manager semantic-tags`** — alpha-only.

## Cloud Run 590.0.0–594.0.0 (#2167)

Implemented:

- **Regional endpoints GA** (594.0.0). `run deploy` and every `jobs`
  (incl. `executions`), `revisions`, `services` and `worker-pools` (incl.
  `revisions`) command except `logs` now take `--endpoint-mode`
  (`@base.RegionalEndpointsSupported`). With `regional`, or with
  `regional-preferred` for a region in the API map, they use
  `https://run.REGION.rep.googleapis.com/` (v1 and v2). `regional-preferred`
  for an unlisted region uses the global endpoint. Otherwise they use
  `https://REGION-run.googleapis.com/` as before (`RegionalConnectionContext`,
  `run_util.GetGapicClientInstance`). `services list` and `jobs list`
  without `--region` fail in `regional` mode with Python's "You must specify
  a region using the `--region` flag when regional endpoints are enabled."
  `domain-mappings`, `multi-region-services` and `regions list` are not
  annotated and are unchanged.
- **`--clear-vpc-connector` on `run worker-pools deploy`** (GA in the CLI
  tree, along with `--vpc-connector`, which gcloud-go already had). It
  rejects being combined with `--vpc-connector`, as Python does, and resets
  the egress setting when no Direct VPC interface is left
  (`VpcAccessChanges`). gcloud-go's `worker-pools update` takes the body
  from `--config-file`, so these flags are not added there.

No code change needed:

- **`--domain` on `run deploy` with `regional-preferred`** (594.0.0),
  **`--[no-]ambient-networking` / `--ambient-scope`** (593.0.0),
  **`--public`** (592.0.0) and **`domain-mappings create --dry-run`**
  (590.0.0) are beta/alpha-only. gcloud-go follows GA.
- **`--min`, `--max`, `--scaling`, `--scaling-cpu-target`,
  `--clear-scaling-cpu-target` on `worker-pools deploy|update`** were
  promoted to beta (594.0.0), not GA.
- **`--add-iap-users` / `--remove-iap-users` / `--no-iap`**, the
  worker-pools Pub/Sub scaling flags, `--base-image`, `--clear-base-image`
  and `--no-build` are alpha-only, as is the source-deploy unified build
  refactor in `deploy.py`.

## Cloud SQL 590.0.0–594.0.0 (#2168)

Implemented:

- **`sql blue-green-deployments create|delete|describe|list|switchover`**
  promoted to GA (594.0.0). They use the sqladmin/v1 client's
  `BlueGreenDeployments` service. `--region` falls back to `compute/region`,
  with Python's missing-region error when neither is set. Python's prompts
  and `<progress>...done.` lines are kept, and `describe --show-config-diff`
  sends `view=DETAILED` (else `BASIC`). `delete --delete-old-source` is
  supported. `list` sends `--filter` / `--sort-by` to the API (`filter`,
  `orderBy`) and prints Python's `NAME, PROJECT_ID, SOURCE_INSTANCE,
  TARGET_INSTANCE, CREATE_TIME` table, with `createTime.iso()`.
- **`sql instances reconcile-networking INSTANCE --psc-dns [--force]
  [--networks]`** (592.0.0) and **`sql ssl customer-managed-certs
  delete|list|update`** (new, GA). The vendored `google.golang.org/api`
  sqladmin client (v0.307.0, and v0.319.0 too) has neither method, so these
  use raw REST on gcloud-python's `sql/v1beta4` paths. The REST base honours
  `api_endpoint_overrides/sql`, and the call needs a billing/quota project,
  like other REST-backed commands. `update` reads the PEM files as bytes
  (base64 in JSON), sends `primaryDnsRecord` only for the flags given, and
  takes `--intent` (only `PG_LOGICAL`), `--allow-missing` and
  `--update-mask`. `list` prints `CUSTOMER_MANAGED_CERTS_FORMAT` (`BUNDLE,
  INTENT, PRIMARY_DNS, PRIMARY_IPV4_ADDRESS, FILE_PATHS`).
- **`--[no-]msdtc-enabled` and `--msdtc-rpc-auth-mode` on `sql instances
  create|patch`** promoted to GA (594.0.0). The v1 client's `Settings`
  lacks these fields, so when either flag is set the instance goes through
  REST (`sql/v1beta4`) with `settings.msdtcEnabled` / `msdtcRpcAuthMode`
  merged into the body. That path doesn't send `create`'s
  `x-goog-request-params` routing header. `patch --msdtc-enabled` asks
  Python's restart confirmation, and `turn-off-rpc-security` prints Python's
  warning.
- **`--skip-precheck` on `sql instances patch`** (GA) sets the instance's
  `skipPrecheck`. gcloud-go's `patch` takes `databaseVersion` from
  `--config-file`.

No code change needed:

- **`POSTGRES_19` in `--database-version`** (590.0.0) — gcloud-go's
  `--database-version` is free-form on `instances create` and `flags list`.
- **`cloud-sql-proxy` component bumps to 2.26.2 / 2.26.3** — gcloud-go does
  not ship the proxy component.
- **`--no-replication-lag-max-seconds-for-recreate`** — alpha/beta-only.
- **`--view` on `sql users describe|list`** and the credential-audit findings
  column — the flag is hidden in gcloud-python.
- **`sql instances list` help** no longer promises name order (use
  `--sort-by=name`) — help text only.
- **`--endpoint-mode` on `ssl customer-managed-certs`**
  (`@base.RegionalEndpointsSupported`) — gcloud-go's sql commands have no
  regional-endpoint support yet.
- **Hidden additions**: `instances execute-sql-read-only`, the PSC endpoint
  allowlisting flags, the Entra ID manager flags and `--initial-users`
  (hidden or alpha/beta). Also the rename of `--enable-accelerated-replica-mode`
  to `--enable-accelerated-replication`, which gcloud-go didn't have.

## Cloud Shell 592.0.0–593.0.0 (#2169)

No code change needed. gcloud-go's `cloud-shell get-mount-command`, `scp`
and `ssh` are still "Not yet implemented" stubs (#314), so these changes
apply when they are ported:

- **`cloud-shell get-mount-command` deprecated** (593.0.0). gcloud-python
  prints the `@base.Deprecate` warning ("`gcloud cloud-shell
  get-mount-command` is deprecated and will be removed in a future release.
  Please use `gcloud cloud-shell scp` or `gcloud cloud-shell ssh` instead.")
  and still runs.
- **Passwordless `cloud-shell scp`** (592.0.0). It prepares the environment
  without adding a key (`PrepareEnvironmentNoKey`). It then tries the
  Cloud Shell TCP tunnel to remote ports 22 and 2222 with password-only
  auth (`PubkeyAuthentication=no`, `PreferredAuthentications=password`,
  `BatchMode=yes`, `LogLevel=QUIET`). Only if both fail does it add the
  public key and retry port 22 with key auth.
- **`cloud-shell ssh` skips uploading the SSH public key** for passwordless
  connections (592.0.0). The key is added only for the key-auth fallback
  attempt.

## Cloud Spanner 590.0.0–593.0.0 (#2170)

Implemented:

- **Re-encryption notice on `spanner databases update`** (593.0.0). After a
  KMS key change, gcloud-python prints how to wait for background CMEK
  re-encryption: "Database encryption configuration updated. ..." after
  waiting, or "Encryption update request issued. ..." with `--async`. The
  notice includes the `gcloud alpha spanner databases
  wait-for-reencryption` command line. gcloud-go's `update` only took
  `--config-file`, so it now also has Python's GA flags:
  `--[no-]enable-drop-protection`, `--kms-keys` and `--clear-kms-keys`
  (exactly one, with Python's "No updates requested" / "Multiple updates
  requested" errors) and `--async`. They send the same `Database` patch and
  update mask (`enable_drop_protection` / `encryption_config`, with an
  explicit null `encryptionConfig` for `--clear-kms-keys`). Unless `--async`
  is given, they wait with "Updating database....done." and print the
  database. The `--config-file` / `--update-mask` form is unchanged and
  can't be combined with these flags.

No code change needed:

- **`spanner databases wait-for-reencryption`** (593.0.0) — alpha-only.
- **`spanner cli` error for an incompatible `spanner-cli` on `PATH`**
  (590.0.0) — gcloud-go's `spanner cli` is a stub and ships no
  `spanner-cli` component.
- **`spanner backups copy --instance-partition-mappings`** — alpha-only.

## Cloud Speech API 594.0.0 (#2171)

No code change needed:

- **`ml speech recognizers` promoted to beta** (594.0.0). It is still
  alpha/beta-only (`@base.ReleaseTracks(BETA, ALPHA)`), and gcloud-go follows
  GA. That includes the new `ValidateRecognizerResourceFlag` in
  `command_lib/ml/speech/flag_validations.py`, used by
  `recognizers create|update|run-short|run-batch`: `--location` falls back
  to `ml_engine/location`, and with no recognizer the default `_` recognizer
  is used. gcloud-go's GA `ml speech operations`, `recognize` and
  `recognize-long-running` are unchanged.

## Cloud Storage 590.0.1–594.0.0 (#2172)

No code change needed:

- **`storage buckets update` merges repeated `--update-labels` /
  `--remove-labels`** (594.0.0) and **`--labels` / `--labels-file` on
  `storage buckets create`** (591.0.0) — gcloud-go has only `storage buckets
  list` and `describe`; `create` and `update` are not ported.
- **`storage rsync` file sorting on Windows** (593.0.0) — Python's rsync
  writes sorted listing files and merges them, and on Windows `file://`
  paths sorted with `\` instead of `/`. gcloud-go's rsync compares source and
  destination as maps keyed by slash-separated relative paths
  (`filepath.ToSlash`), so ordering doesn't affect it.
- **`gsutil` component updated to 5.38** (590.0.1) — gcloud-go ships no
  `gsutil` component.
- **`--gemini-enrichments-config-file`** (`command_lib/storage/flags.py`,
  `api_lib/storage/feature_config_api.py`) — used only by the alpha
  `storage feature-configs` group.
- **`storage objects describe-context`** — hidden and alpha-only.
- **`CheckHashes` / `StoragePreferredApi` moved to
  `properties.VALUES.storage`** (`fast_crc32c_util.py`, `rsync_command_util.py`,
  `tasks/cp/*`, `api_factory.py`) — refactor only; `storage/check_hashes`
  values and behaviour are unchanged.
- **`StorageClient.CreateBucketIfNotListed`** (`api_lib/storage/storage_api.py`)
  — a list-first variant of `CreateBucketIfNotExists` for Cloud Run source
  deploys (`check_source_bucket_via_list`); covered by the Cloud Run sync
  (#2167).

## Cluster Director 593.0.0–594.0.0 (#2175)

- **`cluster-director clusters export` and `import`** (593.0.0) —
  implemented. They work like Python's generated declarative commands
  (`command_lib/export/util.py`), using the hypercomputecluster v1 export
  schemas (copied into `internal/cli/schemas/`):
  - `export` writes the cluster as YAML without the fields the schema
    disallows (output-only `createTime`, `updateTime`, `reconciling`, …),
    and with int64 fields as numbers. Output goes to `--destination` (then
    `Exported [NAME] to 'FILE'.`) or stdout. Other schema errors are logged
    as warnings, as Python's `_FilterYAML` does.
  - `import` reads `--source` (or stdin) and rejects YAML that fails the
    schema with jsonschema's message (for example `Additional properties are
    not allowed ('createTime' was unexpected)`, `'loginNodes' is a required
    property`). gcloud-go prints only the message's first line, without
    Python's "Failed validating …" dump of the schema. If the cluster exists,
    `import` patches it with update mask `*`, or prints `Request not sent for
    [NAME]: No changes detected.` when the imported cluster equals it. If the
    cluster doesn't exist, it creates it. Then it prints `Request issued for:
    [ID]` and waits (or, with `--async`, prints `Check operation [...] for
    status.`).
  - As in the 594.0.1 schemas, map values (`computeResources`,
    `networkResources`, `storageResources`) are not checked or filtered.
  - `--endpoint-mode` is not ported, as on the other `cluster-director`
    commands.
- **`--config` removed from `clusters create` and `update`, and
  `--update-mask` from `update`** (593.0.0). Python now only builds clusters
  from its granular flags, which gcloud-go doesn't port (#1946). gcloud-go
  keeps `--config` / `--update-mask`, since they are its only way to describe
  a cluster. Use `export`/`import` for the same declarative workflow.
- **`--quickstart-cluster` folded into `--reference-architecture=quickstart`,
  and the fix for `startupScript`, `labels` and `bootDisk` under
  `computeInstance` in `--update-slurm-node-sets` being ignored**
  (593.0.0) — these change granular flags, which gcloud-go doesn't port.
- **`--existing-instances`, `--add-existing-instances`,
  `--remove-existing-instances`, the managed-instance-group flags and
  `resourcePolicyConfig` in `--slurm-node-sets`** (593.0.0–594.0.0) —
  alpha/beta-only.
- **`clusters ssh` and `update --controller-version`** — alpha-only.

## Cloud Tasks 594.0.0 (#2173)

No code change needed, because gcloud-go has only the queue-level `tasks`
commands (`tasks queues|locations|cmek-config`):

- **`tasks batch-create`, `--tasks-from-file` / `--failed-tasks-file` on
  `tasks delete`, and the task-level retry flags (`--max-attempts`,
  `--max-retry-duration`, `--min-backoff`, `--max-backoff`,
  `--max-doublings`) on `tasks create-http-task` /
  `create-app-engine-task`** (594.0.0) — promoted to GA. They all belong to
  task-level commands (`create-*-task`, `delete`, `batch-create`), which
  gcloud-go has not ported (see #1944). Queue-level retry configuration
  can still be set through `tasks queues create|update --config-file`.
- **`--from-file` deprecated on `alpha|beta tasks delete`** — alpha/beta
  only.

## Cloud Workstations 590.0.0–593.0.0 (#2174)

- **`--disk-provisioned-iops` and `--disk-provisioned-throughput` on
  `workstations configs create|update` promoted to GA** (593.0.0) —
  gcloud-go's `configs create|update` take the `WorkstationConfig` from
  `--config-file`, where these are
  `persistentDirectories[].gceHd.provisionedIops` /
  `provisionedThroughput` (Python sets them only for
  `--pd-disk-type=hyperdisk-balanced-ha`). The vendored workstations/v1 Go
  client doesn't have those fields, and decoding the file into its
  `WorkstationConfig` silently dropped them. google.golang.org/api only
  gained them after v0.311.0, and v0.312.0 removed the Data Catalog v1
  client gcloud-go uses, so the module isn't bumped. Instead, `configs create`
  and `update` now send the file's body with raw REST (honouring
  `api_endpoint_overrides/workstations` and `--endpoint-mode`), so every field
  in it reaches the API. This also covers
  `host.gceInstance.boostConfigs[].enableAutomaticFailover` (590.0.0,
  beta flag). As with other raw-REST commands, a quota project is required.
- **`--direct-access-ports` on `workstations clusters create|update`**
  (592.0.0) and **`enable-automatic-failover` in `--boost-config`**
  (590.0.0) — alpha/beta-only flags.
- **`configs create` marked `UniverseCompatible`, and the persistent-storage
  flag group no longer varies by release track** — no behaviour change for
  gcloud-go, which uses `--config-file`.

## Components and Packaging 590.0.0–594.0.0 (#2176)

No code change needed:

- **Config Connector 1.160.0 / 1.161.0, cbt-emulator rebuilds (Go 1.26.9,
  CVE-2026-39820), Cloud Spanner Emulator 1.5.59 and Cloud Firestore
  Emulator 1.23.0 with its fixes and features** — component releases.
  gcloud-go ships no components. Its `emulators` commands start the emulator
  binaries a Cloud SDK install already provides.
- **Datastore and Firestore emulators require Java 25** (`emulators
  datastore|firestore start` drop the Java 21 deprecation warning) —
  already implemented for `emulators datastore start` by the Breaking Changes
  sync (#2132, `internal/cli/emulators_java.go`). `emulators firestore start`
  is still a stub.

## Compute Engine 590.0.0–594.0.0 (#2177)

Implemented:

- **`compute instance-templates export` and `import`** (590.0.0, all
  tracks) — work like Python's `surface/compute/instance_templates/export.py`
  and `import.py`, using the compute v1 `InstanceTemplate` export schemas
  (copied into `internal/cli/schemas/compute/v1/`) and the schema code from
  #2175:
  - The template is global unless `--region` (or a regional URL) is given.
    `--global` and `--region` are mutually exclusive.
  - `export` writes the template to `--destination` or stdout without the
    output-only fields. The output was checked byte-for-byte against
    Python's `export_util.Export`.
  - `import` validates `--source` (or stdin) against the schema, with
    jsonschema's first error line as the message (checked against
    `/usr/bin/gcloud`). It then sets the name from the argument, inserts the
    template, waits, and prints it as a `---` YAML document. As in Python, it
    never updates an existing template.
- **Help links in compute operation errors** (592.0.0) — failed operations
  that gcloud-go waits for (`waitForGlobalOp` / `waitForRegionOp`) append the
  `errorDetails[].help.links` lines, as `CreateHelpLinksMsg` does
  (`\n\tDESCRIPTION: URL`).
- **`compute ssh` / `scp` status messages** (594.0.0) — on stderr:
  `Generated SSH keys at [KEY] and [KEY.pub].`, `Uploading public SSH key
  [KEY.pub] to project metadata.`, `Uploading public SSH key to OS Login.`
  and, for `ssh` without `--plain` (and not with `--dry-run`), `Using private
  SSH key [KEY] to log in.` gcloud-go has no OS Login certificates, security
  keys or instance-metadata key upload, so Python's variants of these
  messages for those paths, the certificate clean-up message and the
  known-hosts mismatch check don't apply.

No code change needed: these flags belong to commands gcloud-go has not
ported, or are on commands where gcloud-go has only a subset of flags:

- **`addresses create`**: the `PASSTHROUGH_LOAD_BALANCER_AVAILABILITY_GROUP0|1`
  `--purpose` values pass through gcloud-go's free-form `--purpose`.
  `--network-attachment` / `--service-class-id` (GA) aren't added, because
  the vendored compute v1 client's `Address` has no `networkAttachment` /
  `serviceClassId` fields.
- **`instances create` / `update` / `bulk create` and `instance-templates
  create`**: `--svsm-config` (needs `--confidential-compute-type=SEV_SNP`)
  and `--identity-type` (part of the workload-identity flags, now without
  `WORKLOAD_IDENTITY`). gcloud-go's `instances create` has neither the
  confidential-compute nor the workload-identity flags, and `instances
  update` only handles labels and deletion protection.
- **`instance-groups managed create|update`**: `--instance-flexibility-policy`
  and its overrides, and the beta `--update-policy-allowed-actions` /
  `--allowed-actions`. gcloud-go's command takes only `--size`, `--template`
  and `--region`. The `list-instances` column colouring is cosmetic and not
  ported.
- **Commands gcloud-go only has as `describe`/`list`, or doesn't have**:
  `public-delegated-prefixes create --purpose`, `forwarding-rules` /
  `backend-services` `EXTERNAL_PASSTHROUGH` and circuit-breaker flags,
  `--service-lb-policy`, `url-maps import|export|validate`
  (`imageOptimizationPolicy`) and `invalidate-cdn-cache` matchers,
  `routers add-bgp-peer`, `reservations update
  --require-specific-reservation`, `hosts` / `reservations hosts
  --reservation-subblock`, `advice`, `future-reservations`.
- **Alpha/preview-only**: `accelerator-pod-controllers`,
  `folder-rollout-plans`, `folder-rollouts`, `interconnects
  set-iam-policy`, `operations describe|list --folder|--organization`,
  `forwarding-rules create --network-attachment|--service-class-id`, and the
  hidden `network-location-bindings`.

## Database Migration 590.0.0–593.0.0 (#2178)

- **`--failback` on `database-migration migration-jobs promote`** (590.0.0)
  — implemented. It sets `failback: true` in the `PromoteMigrationJobRequest`,
  which promotes the job from destination back to source during the FAILBACK
  phase.
- **`--schemas-filter`, `--tables-filter`, `--excluded-schemas-filter`,
  `--excluded-tables-filter` on `migration-jobs create|update`** (593.0.0)
  — gcloud-go's `create` and `update` take the `MigrationJob` from
  `--config-file`. These flags only build
  `objectsConfig.sourceObjectsConfig` (`objectsSelectionType:
  SPECIFIED_OBJECTS` with schema and table `SourceObjectConfig`s), which
  can be written in the file. The vendored datamigration/v1 client has
  those types.
- **`--ai-processing-location` on `conversion-workspaces create|update`**
  (591.0.0) — Python stores it as the `ai_processing_location` key of
  `globalSettings`, which can be set (or omitted to remove it) in the
  `--config-file` `ConversionWorkspace`.

## Design Center 594.0.0 (#2179)

No code change needed:

- **`design-center spaces application-templates export` and
  `application-templates revisions export`** (594.0.0) — these export IaC
  for an application template or revision. gcloud-go's `design-center`
  has only the `spaces` commands (`create|delete|describe|list|update` and
  the IAM commands). The `spaces application-templates` group, GA in
  gcloud-python, is not ported, so its new `export` commands are not
  either.

## Device Run 593.0.0 (#2180)

No code change needed:

- **`--target-app`, `--pre-target-apps`, `--post-target-apps` on `beta
  device-run sessions submit instrumentation`, and the deprecation of its
  `--apps`** (593.0.0) — `device-run` is beta-only in gcloud-python, and
  gcloud-go doesn't implement it.

## Eventarc 593.0.0 (#2181)

No code change needed:

- **`eventarc triggers list` failing for triggers without event filters**
  (593.0.0) — Python's `EventFiltersDictToType` raised on a trigger with no
  `eventFilters`. gcloud-go's `triggerEventType` loops over
  `Trigger.EventFilters` and returns an empty TYPE when there are none, so
  it never had the bug.

## Firebase 590.0.0–594.0.1 (#2182)

No code change needed:

- **`firebase auth domains list`** (new group, alpha only) — gcloud-go
  follows the GA track, so it does not apply.
- **Hidden `firebase sql services create|delete|describe|list|update`**
  — the `firebase sql` group is hidden and alpha only, so it does not
  apply either.

## Firebase Test Lab 592.0.0 (#2183)

- **`firebase test` group deprecated** (592.0.0) — Python marks the group
  `@base.Deprecate(is_removed=False)`, so every command under it logs
  `WARNING: Firebase Test Lab is deprecated and will be fully shut down on
  September 30, 2027. ...` before it runs, and the group help starts with
  `(DEPRECATED)` and the same text. gcloud-go prints the same warning on
  stderr before every `firebase test` command (it is suppressed by
  `--verbosity=error|critical|none`, like `log.warning`), and its help
  carries the `(DEPRECATED)` notice.
- **`firebase test android locales list` was mis-named** — gcloud-go
  registered it as `firebase test android locales locales`; it is now
  `list`, as in Python.
- The release-track changes on the `firebase test android` catalog
  commands (now in ALPHA and BETA as well as GA) need nothing, since
  gcloud-go does not split tracks.

## GKE Hub 590.0.0–593.0.0 (#2184)

No code change needed:

- **`--auto-rollout-scope` and `--ignored-clusters-selector` on
  `container fleet|hub rolloutsequences create|update`, and
  `--clear-ignored-clusters-selector` on `rolloutsequences update`**
  (593.0.0), plus **`--prioritized` on `rolloutsequences upgrade`**
  (promoted to GA in 591.0.0) — gcloud-go's `rolloutsequences` commands
  are still "not yet implemented" stubs, so these flags will come with
  their implementation.
- **`container fleet|hub config-management update`** (promoted to GA in
  591.0.0) and **`--view`, `--memberships`, `--filter`, `--sort-by` on
  `config-management describe`** (promoted to GA in 590.0.0; Python
  merged `DescribeBeta` into `Describe`) — gcloud-go's `config-management`
  subcommands are stubs too.
- **`--read-only`** (593.0.0) **and `--no-install-connect-agent`**
  (590.0.0) **on `container fleet|hub memberships register`** — gcloud-go
  has no `memberships register`. Its own `memberships create` sends a
  Membership from `--config-file` straight to the API and never touches
  the cluster or installs the Connect agent.
- **`gwkubeconfig_util`** — Python renamed the attribute it reads from
  `container.use_app_default_credentials` to
  `container.use_application_default_credentials`. The property is still
  `container/use_application_default_credentials`, so behaviour is
  unchanged, and gcloud-go does not port the fleet kubeconfig helpers
  (`memberships get-credentials`) anyway.

## Google Cloud CLI 590.0.0–594.0.1 (#2185)

- **`config set core/format|core/default_format` validate choices**
  (594.0.0) — gcloud-go's `config set` now rejects values other than
  `config, default, disable, flattened, json, list, none, object, text`
  with Python's `Invalid value for property [core/format]: [X] is not one
  of ['config', ...]` error (`config.ValidatePropertyValue`). Other
  properties with choices are still not validated by gcloud-go.
- **Error details for failed long-running operations** (594.0.0) — Python
  now appends a failed operation's `error.details` to the error line
  (LocalizedMessage, Help links, the rest as YAML, as for HTTP errors).
  gcloud-go renders no error details for HTTP errors either, and its ~50
  per-API operation waiters each format the failure their own way, so this
  needs a shared LRO error type first; not done here.
- **`config config-helper` with `auth/credential_file_override`** (594.0.0)
  — gcloud-go has no `config config-helper`.
- **Properties added/removed** (`api_endpoint_overrides/identitytoolkit`,
  `orchestration`, `ml_engine/location`, ...; removed
  `access_context_manager/enable_gcsl`, `run/enable_unified_build`, ...) —
  gcloud-go checks only that property names are well formed, so nothing
  to change.
- **Universe-domain changes** (credential universe checks, `auth revoke`
  skipping the server-side revoke, `auth configure-docker` registry hosts,
  `auth/auth_host` and `auth/token_host` handling, workforce login config
  redirect, regional endpoints refused outside the default universe, no
  DirectPath outside it) — gcloud-go supports only the default
  `googleapis.com` universe, where behaviour is unchanged.
- **Regional endpoints** — `@base.RegionalEndpointsNotSupported` commands
  (`run multi-region-services`, `bigtable instances apply-ddl`) now say
  `this command only supports global endpoints`. gcloud-go implements
  neither. `IsRegionalEndpointRequired` and friends serve `run`'s
  `@base.RegionalEndpointsRequired` handling, which gcloud-go does not
  model.
- **`ACCOUNT_NAME` positional precedence** — covered under Breaking
  Changes 590.0.0–594.0.0 (#2132).
- **Help text of `--configuration` and `--verbosity`** — gcloud-go uses
  its own short flag help, so nothing to change.
- **`CLOUDSDK_CORE_LOG_FILE` reuse, `gl-go/` User-Agent token, ECP HTTP
  proxy headers, read-only `<command>.yaml` hints, bundled Python,
  `certifi`, `grpcio`, `pip`, pyOpenSSL/cryptography and
  `enterprise-certificate-proxy` updates, Windows bundled Python, deb/rpm
  Java dependencies** — Python packaging or runtime internals with no
  gcloud-go counterpart.

## Kubernetes Engine 590.0.0–594.0.0 (#2186)

- **New cluster and node-pool settings** — `--enable-cluster-scale-to-zero`
  and `--cluster-scale-to-zero-delay` (594.0.0), `--default-compute-class`
  (593.0.0), `--enable-dataplane-v2` on `clusters update` and
  `--datapath-provider` on `node-pools update` (592.0.0),
  `--node-config-update-mode` on `node-pools update` (591.0.0), the
  `reservedSystemCpus` kubelet option (590.0.0), and the new `bmsai`
  `--confidential-node-type` and `ltsc2025` `--windows-os-version`
  choices. gcloud-go's `clusters create|update` and `node-pools
  create|update` take their request body from `--config-file`, so these are
  `autoscaling.scaleToZeroConfig` (`enabled`, `delay`;
  `desiredClusterAutoscaling` on update),
  `autoscaling.defaultComputeClassConfig`, `desiredDatapathProvider:
  ADVANCED_DATAPATH`, `nodeNetworkConfig.datapathProvider`,
  `nodeConfigUpdateMode: LIVE_UPDATE_WITHOUT_DRAIN`,
  `kubeletConfig.reservedSystemCpus`, `confidentialNodes.confidentialInstanceType:
  BMSAI` and `windowsNodeConfig.osVersion: OS_VERSION_LTSC2025`.
  The vendored container/v1 structs (google.golang.org/api v0.307) lack
  several of these fields (`scaleToZeroConfig`, `reservedSystemCpus`,
  `nodeConfigUpdateMode`, `NodeNetworkConfig.datapathProvider`), and
  decoding the file into them silently dropped them. These four commands
  now send the file's fields unchanged (`internal/cli/container_raw.go`,
  over `gcp.Clients.RawHTTP`) and decode only the returned Operation, so
  any field the API accepts gets through. This also corrects the #1961
  note's claim that scale-to-zero was reachable through `--config-file`.
- **`--num-nodes=0` on `clusters create` and the default-pool-only flags
  it rejects** (590.0.0, 593.0.0) — gcloud-go has no `--num-nodes`. A
  cluster without a default node pool is `initialNodeCount: 0` (and no
  `nodePools`) in the `--config-file` body.
- **`NUM_NODES` shows `0` instead of empty** (593.0.0) — gcloud-go's
  `clusters list` table already printed `0`; `TestCtnClDefaultTable` now
  covers it. gcloud-go's `clusters create` prints the operation, not the
  cluster table.
- **`clusters describe` no longer suggests a node upgrade for clusters
  without node pools** (593.0.0) — gcloud-go's `describe` never prints an
  upgrade hint.
- **Clear errors from `clusters upgrade`, `clusters resize` and `clusters
  update --enable-autoscaling` for clusters without node pools** (593.0.0)
  — gcloud-go implements neither `upgrade` nor `resize`, and has no
  `--enable-autoscaling` flag.
- **`--stack-type=ipv6` with `--no-enable-ip-alias`** (593.0.0) — alpha and
  beta only, and gcloud-go has no such flags.
- **Bundled `kubectl` versions** (590.0.0, 593.0.0) — gcloud-go does not
  bundle `kubectl` (see #1809).
- **`kubeconfig.py`** — Python renamed the attribute it reads to
  `container.use_application_default_credentials`; the property is
  unchanged, and gcloud-go does not implement `clusters get-credentials`.

## Looker 593.0.0 (#2187)

No code change needed:

- **`--workforce-auth-enabled` and `--google-auth-enabled` on `looker
  instances create|update` promoted to GA, and `--oauth-client-id` /
  `--oauth-client-secret` no longer required on create** (593.0.0) —
  gcloud-go's `looker instances create|update` take the `Instance` from
  `--config-file`, so these are `authType.workforceAuthEnabled`,
  `authType.googleAuthEnabled` and `oauthConfig.clientId|clientSecret`
  there (the vendored looker/v1 client has `AuthType`). Python's new
  `ValidateOAuthConfig` hook demands both OAuth flags when Google auth is
  on, which is the default when no auth type is given. gcloud-go never
  required them and leaves that check to the API.

## ML Diagnostics 590.0.0–594.0.1 (#2188)

No code change needed:

- **`mldiagnostics machine-learning-run start-continuous-profiling|stop-continuous-profiling`
  and `mldiagnostics profiler-session describe`** — the whole
  `mldiagnostics` group is alpha only in gcloud-python, and gcloud-go
  follows the GA track (it has no `mldiagnostics` group).

## Model Armor 593.0.0 (#2189)

No code change needed:

- **`--filter-version-selector` and `--filter-version-selector-alias` on
  `model-armor templates create|update`** (593.0.0) — they set
  `templateMetadata.filterVersionSelector.version` (e.g. `v1`) or
  `.alias` (`FILTER_VERSION_ALIAS_STABLE`, `_LATEST`, `_LEGACY`,
  `_RETIRED`). gcloud-go's `templates create|update` send the
  `--config-file` body to the API unchanged (Model Armor has no generated
  Go client), so those fields already pass through. On update, pass
  `--update-mask=templateMetadata.filterVersionSelector`. The default
  mask is the file's top-level keys (`templateMetadata`), which replaces
  the whole metadata.

## NetApp 590.0.0–594.0.1 (#2190)

No code change needed:

- **Hidden `netapp inventory describe` with `--view=basic|full`** — the
  `inventory` group is hidden and alpha/beta only in gcloud-python, and
  gcloud-go follows the GA track.

## Network Connectivity 590.0.0–593.0.0 (#2191)

- **`--export-psc-published-services-and-regional-google-apis` and
  `--export-psc-global-google-apis` on `network-connectivity hubs
  create|update` promoted to GA** (593.0.0; Python's GA `hubs update` is
  now the former beta command) — these set
  `exportPscConfig.publishedServicesAndRegionalGoogleApis` and
  `exportPscConfig.globalGoogleApis`. gcloud-go's `hubs create|update` take
  the `Hub` from `--config-file`, but decoded it into the vendored
  networkconnectivity/v1 struct (google.golang.org/api v0.307), which has
  no `exportPscConfig`, so the field was silently dropped. Every
  `network-connectivity` create and update built on `ncCRUD` (hubs, spokes,
  internal ranges, policy-based routes, regional endpoints, service
  connection policies, multicloud data transfer configs, transports) now
  sends the file's fields unchanged, through the same
  `rawConfigCall`/`gcp.Clients.RawHTTP` path as `container` (#2186). On
  update, the default `updateMask` is the file's top-level keys, as before.
- **`hubs` and `policy-based-routes` describe/delete/update used the wrong
  resource path** — gcloud-go requested
  `projects/P/locations/global/global/hubs/H` (with "global" twice), so
  they could never find the resource. They now use
  `projects/P/locations/global/hubs/H` and
  `.../global/policyBasedRoutes/R`, as Python does.
- **`--purpose` on `network-connectivity internal-ranges create`**
  (590.0.0) — `purpose` (`VPC_SUBNET`, `INTERNAL_ADDRESS`, ...) in the
  `InternalRange` body of `--config-file`.
- **`--group` on `beta network-connectivity transports create`** (591.0.0)
  — beta only, setting the v1beta `Transport.group`. gcloud-go follows the
  GA track and calls v1.
- **`hubs list-spokes` help** — new `--view=detailed` examples only.

## Network Management 593.0.0 (#2192)

- **`--source-datastream-private-connection` on `network-management
  connectivity-tests create|update`, and
  `--clear-source-datastream-private-connection` on `update`** (593.0.0) —
  added to gcloud-go. The value must match gcloud-python's private
  connection pattern (`projects/PROJECT/locations/LOCATION/privateConnections/NAME`),
  with Python's `Invalid value for flag source_datastream_private_connection`
  error otherwise, and the two update flags are mutually exclusive. On
  update they patch `source.datastreamPrivateConnection` (the clear flag
  sends `""`), as Python's `ClearEndpointAttrs` does.
- **`--config-from-file` dropped `source.datastreamPrivateConnection`** —
  the vendored networkmanagement/v1 `Endpoint` (google.golang.org/api
  v0.307) has no such field. `connectivity-tests create|update` now send
  the test as a JSON object (the file's fields overlaid with the flags)
  through `rawConfigCall`, as `container` (#2186) and
  `network-connectivity` (#2191) do. Without flags, the update mask is
  still the file's top-level keys.

## Network Security 590.0.0–592.0.0 (#2193)

No code change needed:

- **WildFire promoted to GA** — the WildFire flags on `network-security
  firewall-endpoints create|update` (591.0.0) and `--wildfire-analysis-profile`
  on `security-profile-groups create|update` (590.0.0). gcloud-go's
  commands take the resource from `--config-file`, and the vendored
  networksecurity/v1 structs already have the fields:
  `wildfireSettings` (`enabled`, `wildfireRegion`,
  `wildfireRealtimeLookupDuration`, `wildfireRealtimeLookupTimeoutAction`,
  `wildfireInlineCloudAnalysisSettings`), `endpointSettings`
  (`contentCloudRegion`, `httpPartialResponseBlocked`) and
  `SecurityProfileGroup.wildfireAnalysisProfile`. A WildFire analysis
  profile is a `security-profiles create` body with `type:
  WILDFIRE_ANALYSIS` and `wildfireAnalysisProfile` (overrides, inline ML
  exceptions, submission and inline cloud analysis rules). The 592.0.0
  YAML schema updates are for Python's export/import, which gcloud-go's
  `security-profiles` and `security-profile-groups` don't have.
- **`security-profiles wildfire-analysis` subcommands promoted to GA**
  (`create|delete|describe|list|update`, `add-override|update-override|delete-override`,
  `add-|delete-inline-ml-exception`, `add-|delete-submission-rule`,
  `add-|delete-inline-cloud-analysis-rule`; 590.0.0–591.0.0), including the
  fix for full resource URIs without `--location=global` — gcloud-go has
  only the generic `security-profiles` CRUD, not the per-type subgroups.
- **`firewall-endpoints wildfire-verdict-change-requests create|get|list`
  promoted to GA, and `--async` removed from `create`** (591.0.0) — not
  ported to gcloud-go.
- **`server-tls-policies create|update` promoted to GA** (591.0.0) —
  gcloud-go already has them (from `--config-file`).
- **`--wildfire-analysis-profile-project` on `security-profile-groups
  update`** (591.0.0) — names a project-scoped profile. In gcloud-go it's
  the full profile name (`projects/P/locations/global/securityProfiles/N`)
  in the `wildfireAnalysisProfile` field of the `--config-file` body.
- **`--scm-profile*` and `--clear-scm-profile` on
  `security-profile-groups create|update`, and `security-profiles scm`**
  — alpha only.
- **Hidden `cost-per-token-policies`, `token-aggregation-policies` and
  `token-budget-policies` groups** — hidden in gcloud-python, so not ported.

## Onboarding 590.0.0–594.0.1 (#2195)

No code change needed:

- **`onboarding express get-project`** — the new `onboarding` group is
  alpha only, and gcloud-go follows the GA track.

## Network Services 593.0.0 (#2194)

- **`network-services multicast-group-consumer-activations list` uses one
  default table for every track** (`NAME`, `CREATE_TIME`,
  `MULTICAST_CONSUMER_ASSOCIATION`, `MULTICAST_GROUP_RANGE_ACTIVATION`) —
  gcloud-go's `list` printed the raw resources as YAML. It now prints that
  table (and `Listed 0 items.` on stderr when empty) unless `--format` is
  given.
- **`multicast-group-producer-activations create` drops the alpha
  `--multicast-group`, and its `list` uses one table** — gcloud-go's
  `multicast-group-producer-activations` commands are not-yet-implemented
  stubs.
- **`network-services express-links`** (593.0.0) — alpha/beta only.
- **Hidden `network-services registered-clusters`** — hidden and alpha only.
- **`service-lb-policies create|update`** — help-text escaping only.

## Oracle Database 593.0.0 (#2196)

The vendored oracledatabase/v1 client (google.golang.org/api v0.307, and
v0.311, the newest gcloud-go can use) has none of these methods and
fields, so the new commands call the REST API directly
(`internal/cli/oracle_database_raw.go`, over `rawConfigCall`/`rawList`).
They print what gcloud-python's declarative commands print (`Create
request issued for: [ID]`, `Waiting for operation [OP] to complete...done.`,
`Created KIND [ID].`, the resource), and take `--async` where Python does.

- **`cloud-vm-clusters|exadb-vm-clusters enable-identity-connector|disable-identity-connector`**
  — added (`POST NAME:enableIdentityConnector`), printing the cluster when
  done.
- **`database-connections create|delete|describe|execute-sql|list|test|update`**
  — added with Python's flags: `create` takes `--connection-string`
  (required), `--display-name`, `--username`, `--password-secret-version`,
  `--wallet-secret-version`, `--odb-network`, `--labels`, `--request-id`.
  `update` takes `--[clear-]wallet-secret-version`,
  `--[clear-]password-secret-version` and the labels flags, with a sorted
  update mask as in Python. `execute-sql` takes `--sql-statement` and
  repeated `--params name=NAME,value=JSON[,typeName=TYPE]`. The secret
  version and network flags take full resource names; Python's
  `--region`-style resource attribute flags are not modelled.
- **`db-system-compute-performances list`, `flex-components list`** — added.
- **`odb-networks odb-dns-zones create|delete|describe|list`** — added
  (`--odb-network`, `--location`; `create` takes `--domain` and `--labels`).
  The hidden `odb-dns-zones update` is not.
- **`odb-networks update`** — added with
  `--psc-interface-config-network-attachment` (mask
  `serviceConnectivityConfig.pscInterfaceConfig.networkAttachment`),
  `--clear-service-connectivity-config` (mask `serviceConnectivityConfig`)
  and the labels flags. Python's nested `--clear-psc-interface-config-network-attachment`
  and `--region` attribute flag are not modelled.
- **`--identity-connector-disabled` and `--odb-dns-zone` on
  `cloud-vm-clusters create`, `--identity-connector-disabled` on
  `exadb-vm-clusters create`, `--psc-interface-config-network-attachment`
  on `odb-networks create`** — these are `identityConnectorDisabled`,
  `odbDnsZone` and `serviceConnectivityConfig` in the `--config-file` body.
  The vendored structs lack them and dropped them, so these three creates
  now send the file unchanged. Their `describe` and `list` now return the
  API's JSON too, so new output fields such as `identityConnector` show.
- **`lh` choice of `--properties-db-workload` on `autonomous-databases
  create`** — `properties.dbWorkload: LH` in the `--config-file` body (a
  string field, so it passes through).

## Secret Manager 590.0.0–594.0.1 (#2197)

No code change needed:

- **`secrets enable-managed-rotation`** — Python now looks up the request
  message as `CloudSqlSingleUserCredentials` (falling back to
  `CloudSQLSingleUserCredentials`), a client-library class rename. The wire
  field is still `cloudSqlSingleUserCredentials`, which gcloud-go already
  sends. The help examples now pass `--instance-id=my-instance` without a
  project prefix; gcloud-go passes `--instance-id` through unchanged either
  way.

## Secure Source Manager 591.0.0–593.0.0 (#2198)

- **`--[no-]enable-vulnerability-scanning` on `source-manager repos
  create|update`** (593.0.0) — added. It sets
  `scanConfig.vulnerabilityScanConfig.enabled`, and on update adds it to
  the update mask, as Python does. The vendored securesourcemanager/v1
  `Repository` (google.golang.org/api v0.307) has no `scanConfig`, so `repos
  create|update` now send the repository as a JSON object through
  `rawConfigCall`.
- **`source-manager branch-rules`, `hooks`, `issues` (and `issues
  comments`), `pull-requests` (and `pull-requests comments`) promoted to
  beta** (591.0.0) — still alpha/beta only, so gcloud-go (GA track) doesn't
  have them.

## Service Extensions 590.0.0 (#2199)

No code change needed:

- **`service-extensions extension-bindings`** (alpha/beta) and
  **`service-extensions cdn-edge-extensions`** (beta) — not GA, and
  gcloud-go follows the GA track.

## Service Health 593.0.0 (#2200)

No code change needed:

- **`service-health impacts describe|list`** (593.0.0) — alpha/beta only,
  and gcloud-go follows the GA track.

## Software Delivery Trust 590.0.0–594.0.1 (#2201)

No code change needed:

- **`software-delivery-trust attestations create`, `authorities`,
  `policies verify` and `settings binauthz-config describe|update`** —
  alpha only, and gcloud-go follows the GA track.

## Workload Manager 590.0.0–594.0.1 (#2202)

No code change needed:

- **`workload-manager evaluations|rules` commands** — the new
  `workload-manager` group is alpha only, and gcloud-go follows the GA
  track.

## Workspace Add Ons 594.0.0 (#2203)

No code change needed:

- **`beta workspace-add-ons chat-app-config describe|update`** (594.0.0) —
  beta only, and gcloud-go follows the GA track.
- **`beta workspace-add-ons deployments` and `beta workspace-add-ons
  get-authorization`** (594.0.0) — beta copies of the existing GA commands,
  which is what gcloud-go implements.

## Workspace Key Access 591.0.0 (#2204)

No code change needed:

- **`beta workspace-key-access configs|endpoints|operations`** (591.0.0) —
  beta only, and gcloud-go follows the GA track.

## Breaking Changes 584.0.0–589.0.0 (#1915)

The Cloud Services items (586.0.0) are implemented: `services api-keys
create` fails without `--api-target`, `services api-keys update` fails
unless the key already has API targets or `--api-target` is given (the
existing key is now always fetched first, as in Python), and
`--clear-restrictions` is removed from `update`. The `edge-cloud container
vpn-connections` stub group is removed (587.0.0).

The other items need no gcloud-go code change:

- **`skaffold` deprecation (589.0.0), `managed-flink-client` removal
  (588.0.0), `kustomize` and `kpt` removal and `gcloud-man-pages`
  deprecation (586.0.0)** — Python components; gcloud-go is a single binary
  whose `components` commands are not applicable stubs.
- **`google-cloud-sdk` Snap removal** (586.0.0) — no Snap package exists for
  gcloud-go (see the 580.0.0 note below).
- **`storage buckets anywhere-caches pause` deprecation/removal (584.0.0,
  587.0.0) and the `ADMIT_ON_SECOND_MISS` `--admission-policy` deprecation
  (585.0.0)** — gcloud-go has not ported `storage buckets anywhere-caches`.

## Breaking Changes 569.0.0–582.0.0 (#1763)

The one code-affecting item — the `--auto-commit` default flip on
`gcloud database-migration conversion-workspaces` `convert|seed|import-rules`
(578.0.0) — is now implemented: those three commands default `--auto-commit`
to `true` and accept `--no-auto-commit` to opt out (the historical false
default). `apply` intentionally keeps the opt-in default.

The other breaking-change items in #1763 do not translate to gcloud-go
code:

- **Legacy Cloud SQL Proxy V1 (`cloud_sql_proxy`) removal, mandatory Cloud
  SQL Auth Proxy V2** (582.0.0) — gcloud-go's `sql connect psql/mysql/sqlserver`
  path shells out to the DB client using the instance's public IP directly
  (see `internal/cli/sql_all.go`); no `cloud_sql_proxy` or `cloud-sql-proxy` binary
  is bundled or invoked, so the V1 removal has no effect.
- **`gcloud api-registry mcp servers|tools list`,
  `gcloud api-registry mcp enable|disable`,
  `gcloud beta services mcp policies get|get-effective|test-enabled`,
  `gcloud beta services mcp enable|disable|list` removals** (579.0.0–582.0.0)
  — gcloud-go never implemented the `api-registry` command or any `services
  mcp` subgroup, so the removals do not need to be mirrored. The Agent
  Registry successor at
  `gcloud alpha agent-registry mcp-servers` is exposed in gcloud-go as
  `agent-registry` (see `internal/cli/agent_registry.go`).
- **`google-cloud-sdk` Snap deprecation on 2026-09-29 in favour of
  `google-cloud-cli`** (580.0.0) — gcloud-go is a single native Go binary
  distributed via `go install` and release tarballs; there is no Snap or
  APT package to migrate.
- **`PRESERVED_STATE` column dropped from
  `gcloud compute instance-groups managed list-instances` beta output**
  (579.0.0) — gcloud-go's `formatManagedInstances` default table renders
  NAME/ZONE/STATUS/ACTION/HEALTH and never emitted PRESERVED_STATE, so
  no output change is required.
- **`run_bq_command` tool on the Cloud CLI remote MCP server** (578.0.0)
  — the remote MCP server is a Python-only surface that gcloud-go does
  not implement; tracked under the general MCP-server note in the Google
  Cloud CLI section.
- **`gcloud storage rsync` default gzip decompression + `--do-not-decompress`
  opt-out** (576.0.0) — gcloud-go's `storage rsync` copies bytes verbatim
  (`storageDownloadFile` performs an unmodified media download and
  `storageUploadFile` writes bytes as-is); no automatic gzip decompression
  path exists, so the default flip and the new opt-out have no matching
  behaviour to preserve. If content-encoding-aware rsync is prioritised
  it should land alongside a matching decompression option in `storage cp`.
- **`gcloud container attached clusters get-credentials` deprecation in
  favour of `gcloud container fleet memberships get-credentials`**
  (573.0.0) — the `container attached get-credentials` subcommand in
  gcloud-go is a stub that reports "not yet implemented"; the deprecation
  notice on the not-yet-implemented Python command has nothing to mirror.
  `container fleet memberships` is also a stub today, tracked separately.
- **`anthoscli` component no longer preinstalled in Debian/RPM packages**
  (569.0.0) — gcloud-go does not bundle `anthoscli`; installing it is out
  of scope for the Go binary.

## Certificate Authority Service 569.0.0–580.0.0 (#1764)

The two flag-add items are now implemented:

- `--issuer-pool` / `--issuer-location` / `--issuer-ca` on
  `gcloud privateca subordinates activate` populate
  `ActivateCertificateAuthorityRequest.subordinateConfig.certificateAuthority`
  for first-party activation (gcloud-python 580.0.0). `--issuer-ca` accepts
  either a short id (in which case `--issuer-pool`/`--issuer-location`, or
  the surrounding `--pool`/`--location`, provide the missing components)
  or a fully qualified resource name.
- `--requested-not-before-time` on `gcloud privateca certificates create`
  sets `Certificate.requestedNotBeforeTime` (gcloud-python 569.0.0). The
  server rejects it unless the issuing CA pool's `issuancePolicy` has
  `allowRequesterSpecifiedNotBeforeTime: true`.

The remaining bullets don't need code changes:

- **Suggestion to use `subordinates activate` when `subordinates create`
  with issuer flags fails with `ALREADY_EXISTS`** (580.0.0) — Python's
  `subordinates create` builds a `SubordinateConfig` from `--issuer-…`
  argparse flags before hitting the API, then rewrites its error message
  when the CA already exists. gcloud-go's `subordinates create` takes the
  full `CertificateAuthority` body via `--config-file` and does not
  synthesise a `SubordinateConfig` from flags, so the tailored suggestion
  has no equivalent context to attach to. Users already see the raw
  `ALREADY_EXISTS` error from the API and can rerun as
  `gcloud privateca subordinates activate CA --issuer-ca=...` directly.
- **`allowRequesterSpecifiedNotBeforeTime` support on the CA pool's
  issuance policy** (569.0.0) — set on the `CaPool` resource itself.
  `gcloud privateca pools create/update` in gcloud-go accept the full
  `CaPool` body via `--config-file`, so setting
  `issuancePolicy.allowRequesterSpecifiedNotBeforeTime: true` in the
  payload is supported today.

## Agent Registry 587.0.0 (#1901)

- **587.0.0** — `gcloud agent-registry bindings create` makes
  `--source-identifier` optional (the `binding.source` argument group
  flipped from `required: true` to `required: false`). gcloud-go's
  `agent-registry bindings create` (see `internal/cli/agent_registry.go`) takes the
  whole `Binding` body from `--config-file` and unmarshals it straight into
  `google.golang.org/api/agentregistry/v1alpha.Binding` with no client-side
  check on `source`, so omitting `source.identifier` from the payload
  already works and the API is the sole validator — no code change needed.

## AlloyDB 583.0.0–589.0.0 (#1902)

gcloud-go's `alloydb clusters` commands (see `internal/cli/alloydb_all.go`) take the
request body from `--config-file` and call `google.golang.org/api/alloydb/v1`,
so none of the five items needs a code change:

- **589.0.0** — `--enable-express` on `gcloud beta alloydb clusters
  create|update` (sets `Cluster.expressConfig.enabled`), and **584.0.0** —
  `--edition` (`EDITION_ALLOYDB` / `EDITION_ALLOYDB_DEVELOPER`) on
  `gcloud alpha|beta alloydb clusters create|update`. Both fields exist only
  in the v1alpha/v1beta `Cluster` messages; the v1 API (gcloud-python GA and
  `google.golang.org/api/alloydb/v1` v0.298.0) has neither `expressConfig`
  nor `edition`. They become settable via `--config-file` with no gcloud-go
  code change once they reach v1.
- **583.0.0** — `POSTGRES_19` on `--database-version` for
  `gcloud alpha|beta alloydb clusters create` and `migrate-cloud-sql`. Python
  appends the choice only for the alpha/beta tracks and the v1 enum still
  stops at `POSTGRES_18`. gcloud-go has no `--database-version` flag;
  `databaseVersion` is a plain string in the `--config-file` payload
  (`Cluster` / `RestoreFromCloudSQLRequest.cluster`), so `POSTGRES_19` passes
  through as soon as the v1 API accepts it.
- **587.0.0** — IAM Group user types promoted to GA (`--type=IAM_GROUP` on
  `gcloud alloydb users create`, mapping to `ALLOYDB_IAM_GROUP`). gcloud-go's
  `alloydb users create` reads the `User` body from `--config-file`, and
  `userType` is a plain string, so `userType: ALLOYDB_IAM_GROUP` in the
  payload already works.

## Anthos 588.0.0 (#1903)

- **588.0.0** — "Updated anthos-cli with newer go version and library
  dependencies." This is a rebuild of the separately shipped `anthoscli`
  Go binary (the `anthoscli` component), not a change to gcloud-python's
  `gcloud anthos` command surface. gcloud-go does not bundle `anthoscli`
  (see the 569.0.0 note under Breaking Changes), and its `gcloud anthos`
  commands in `internal/cli/anthos.go` are stubs, so there is nothing to mirror.

## Apigee 583.0.0–589.0.0 (#1904)

Implemented:

- **`gcloud apigee apis delete`** (584.0.0, GA in 589.0.0) — gcloud-go
  already had the command; it now prompts "API proxy [API] and all of its
  revisions will be deleted." (aborting with "Deletion aborted by user."),
  logs "Deleted API proxy [API]." to stderr and prints the deleted proxy,
  matching Python.
- **DRZ endpoints for the CH region** (586.0.0) — Python routes every
  organization-scoped Apigee request to the host for the organization's
  location (looked up via `organizations.getProjectMapping` on the global
  endpoint): `apigee.googleapis.com` for global,
  `apigee.LOCATION.rep.googleapis.com` for the multi-region set (`us`, `eu`,
  `in`, `sa`, and now `ch`), and `LOCATION-apigee.googleapis.com` otherwise.
  gcloud-go previously sent everything to the global host; all
  organization-scoped `apigee` commands, including `apis import`, now route
  the same way (`gcp.ApigeeOrgHost`). `organizations list` and
  `organizations provision` stay on the global endpoint. Python caches the
  project mapping on disk (`.apigee-cached-project-mapping-v2`); gcloud-go
  makes the lookup on each invocation.

No code change needed:

- **`gcloud apigee apis import` promoted to GA** (588.0.0) and
  **`apis delete` / every `apigee apis` command serving GA** (589.0.0) —
  gcloud-go does not maintain separate alpha/beta/GA tracks.
- **`apis import --from-template` compiler fixes** (583.0.0, 588.0.0,
  589.0.0: `FaultRule` step nesting, fault-rule `mode` warning, top-level
  `EventFlow`, feature `defaultEndpoint` routes/fault rules and
  `defaultTarget` merging, `uid`-only name prefixing, template
  `endpoints`/`targets` precedence, generated `metadata.js`, policy child
  ordering, `displayName` acceptance) — gcloud-go's `apis import` does not
  yet compile Apigee Feature Templates (`--from-template` returns an error
  pointing to `--from-bundle`), so these fixes land when the compiler is
  ported.
- **`--service-account` on `gcloud beta apigee apis deploy`** (588.0.0) —
  beta-only, and gcloud-go has not implemented `apigee apis deploy`; the
  flag (the `serviceAccount` query parameter) should be added with the
  command.

## Apihub 588.0.0 (#1905)

- **588.0.0** — `--service-type-enum-values` (and the related clear flags) on
  `gcloud apihub apis update`, setting the API's `serviceType` system
  attribute (`code`, `model`, `agent`, `skill`). gcloud-go has no
  `apihub apis update`; API bodies are written with `apihub apis import`,
  which loads a `GoogleCloudApihubV1Api` from a YAML/JSON file and patches
  every non-empty field. `google.golang.org/api` was bumped to v0.307.0, whose
  `apihub/v1` `Api` struct carries `serviceType` (v0.298.0 lacked it), so
  `serviceType: {enumValues: {values: [{id: agent}]}}` in the import file now
  reaches the API instead of being dropped on unmarshal.

## App Engine 589.0.0 (#1906)

- **589.0.0** — three fixes to `gcloud beta app migrate-to-run` (Serverless
  VPC Access connector dropped for deployed versions, Flexible
  `instance_ip_mode` wrongly mapped to Cloud Run ingress, internal-only
  Flexible apps not routing all egress through Direct VPC).
  `app migrate-to-run` is a beta-only command that translates an App Engine
  service/version config into a Cloud Run service and deploys it; gcloud-go
  has not implemented it, so there is nothing to fix. The corrected mappings
  apply when the command is ported.

## App Lifecycle Manager 589.0.0 (#1907)

- **589.0.0** — the deprecated `gcloud beta saas-runtime` group is now
  hidden (its commands still run with a deprecation warning pointing to
  `gcloud beta app-lifecycle-manager`). In 589.0.0 `saas-runtime` is an
  alpha/beta-only alias that `gcloud_main.py` maps onto a fixed set of
  `app-lifecycle-manager` subgroups, and `app-lifecycle-manager` itself is
  alpha/beta-only. gcloud-go implements neither group, so there is no
  command to hide; if `app-lifecycle-manager` is ported, the `saas-runtime`
  alias should not be added.

## Artifact Registry 584.0.0–587.0.0 (#1909)

Implemented: `gcloud artifacts files upload` (584.0.0) and domain-scoped
project parsing in the Docker image commands (586.0.0). One item needs no
code change:

- **587.0.0** — help text for `gcloud artifacts repositories create` now
  says custom remote repository URIs must use HTTPS. gcloud-go takes the
  remote repository config (including custom upstream URIs) from
  `--config-file` rather than per-field flags, so there is no flag help text
  to update; the API remains the validator.

## Beyondcorp 589.0.0 (#1912)

- **589.0.0** — the `gcloud beta beyondcorp app` group (App Connector
  connectors, connections and gateways) is deprecated: Python marks it with
  `@base.Deprecate`, so its commands print "BeyondCorp App Connector is
  deprecated and will be removed in a future release." The group exists only
  on the alpha/beta tracks and gcloud-go does not implement it (its
  `beyondcorp` command covers `operations` and `security-gateways`), so there
  is no command to deprecate. The group should not be ported.

## BigLake 584.0.0–589.0.0 (#1913)

gcloud-go implements only `gcloud biglake iceberg catalogs`, whose `create`
and `update` take the catalog body from `--config-file` (hyphenated keys, as
sent by Python), so no item needs a code change:

- **`--kms-key` / `--kms-keyring` / `--kms-location` / `--kms-project`**
  (584.0.0) and **`--cross-cloud-cache=enabled|disabled`** (584.0.0) on
  `iceberg catalogs create|update` — Python sends them as
  `encryption-config: {kms-key-name: ...}` and
  `cross-cloud-cache-options: {enabled: ...}`; set those keys in the
  `--config-file` payload.
- **Federated catalog flags promoted to GA / beta** (586.0.0), including the
  new `workday` `--federated-catalog-type` and `--workday-base-url` /
  `--workday-tenant` — gcloud-go has no per-track flags; the
  `federated-catalog-options` object (including `identity-mode` and
  `metadata-service-directory-name`) is set through `--config-file`.
- **`iceberg catalogs update` now sends update-mask paths** for
  `metadata_service_directory_name`, `identity_mode`,
  `encryption_config.kms_key_name` and `cross_cloud_cache_options.enabled`
  (source-level) — gcloud-go's `update` derives the mask from the top-level
  keys of the `--config-file` body (or takes `--update-mask`), so these
  objects are already included whenever they are present in the payload.
- **`--kms-key` and `--cross-cloud-cache` on `delta-sharing catalogs
  create|update`** (584.0.0, 585.0.0), **`--service-directory-name` on
  `delta-sharing catalogs update`** (589.0.0), **`hive catalogs|databases|
  tables` promoted to GA on the Hive v1 API** (588.0.0) and the alpha
  **`data-product-sharing unpublish`** — gcloud-go has not ported the
  `delta-sharing`, `hive` or `data-product-sharing` subgroups (see the
  570.0.0–578.0.0 note below); these land when those subgroups are added.

## BigQuery 583.0.0–589.0.0 (#1914)

No item needs a gcloud-go code change:

- **All nine release-note bullets** (ADLS `abfs://`/`abfss://` URIs in
  `--external_table_definition`, `--dataplex_entry_group` on
  `bq mk|update --transfer_config` and the matching `bq ls` filter,
  clearing/`--service_directory_service` on `bq mk|update --connection`,
  the `--s3_service_directory_service` deprecation, `--migration_workflow`
  setup skipping, reservation-group `creationTime`/`updateTime`, and
  `--precedence`/`--condition` on reservation assignments) target the
  standalone Python `bq` binary in `platform/bq/`, as with #1762 below.
  gcloud-go's `bq` group only wraps the BigQuery Migration API
  (`bq migration-workflows`).
- **New alpha commands `gcloud alpha bq query` and `gcloud alpha bq
  translation describe|generate-source-ddl|translate-batch|
  translate-metadata`** — alpha-only, like the `bq datasets`, `bq tables`
  and `bq jobs` subgroups that gcloud-go has not ported either. They land
  when those alpha `bq` subgroups are added.

## Workbench 572.0.0 (#1824)

The 572.0.0 `--image-family` flag is implemented (see
`internal/cli/workbench_instances.go`: `wbiUpgradeCmd` now populates
`UpgradeInstanceRequest.imageFamily`; tested in
`internal/cli/workbench_groups_test.go`). The accelerator-type enum expansion
is Python argparse-only:

- **572.0.0** — `NVIDIA_RTX6000` added to `--accelerator-type` choices on
  `workbench instances create` / `update`. gcloud-go's `instances
  create` / `update` take the full `notebooks.Instance` body via
  `--config-file` (there is no per-choice argparse validator to
  mirror), so any `AcceleratorConfig.type` value the API accepts —
  including `NVIDIA_RTX6000` — is settable through the YAML/JSON
  payload today.

## Vmware Engine 576.0.0–582.0.0 (#1823)

The 582.0.0 `migrate-management-vms` command is implemented (see
`internal/cli/vmware_private_clouds.go`: `vmwarePcMigrateMgmtVmsCmd` wraps
`ProjectsLocationsPrivateCloudsService.MigrateManagementVms` with
`--cluster-id`, `--request-id`, and `--etag`; tests in
`internal/cli/vmware_test.go`). The other three items are already reachable via
gcloud-go's `--config-file` payload on `vmware private-clouds
create`/`update`:

- **579.0.0** — `--kms-key` on `create`, and `--kms-key` /
  `--encryption-type` on `update`. Populates
  `PrivateCloud.encryptionConfig.cryptoKeyName` and
  `PrivateCloud.encryptionConfig.type` (`CMEK`, `LEGACY_CMEK`, `OTHER`),
  which are exposed on `EncryptionConfig` by
  `google.golang.org/api/vmwareengine/v1` and set through the
  `--config-file` YAML/JSON body today.
- **576.0.0** — `--preferred-zone` / `--secondary-zone` on `create`
  updated to require full resource names when creating a stretched
  private cloud (VPC-SC compliance). gcloud-go does not maintain
  Python-side argparse short-name coercion; users pass the full
  resource name in the `PrivateCloud.stretchedClusterConfig`
  `preferredLocation` / `secondaryLocation` fields via `--config-file`
  today, so the VPC-SC-compliant behaviour is already what happens.

## Service Extensions 572.0.0 (#1821)

- **572.0.0** — Updated import and export schemas for
  `gcloud service-extensions authz-extensions`. The Python update was
  on argparse-level YAML schemas driving `authz-extensions import` /
  `export` (extra optional keys plus a stricter enum validator).
  gcloud-go's `authz-extensions import` (see
  `internal/cli/service_extensions_authz_extensions.go`) unmarshals the file
  straight into `google.golang.org/api/networkservices/v1.AuthzExtension`,
  so any field on the Go client's `AuthzExtension` struct is settable
  through the payload today — no per-schema validator to keep in sync.
  Users on stale YAML with removed keys will see the API reject them,
  matching the new upstream behaviour without a gcloud-go code change.

## Recaptcha 573.0.0–577.0.0 (#1818)

The 577.0.0 `--universal` flag is implemented (see
`internal/cli/recaptcha_keys.go`: sets `Key.universalSettings` on
`recaptcha keys create` and `update`, and joins the existing
`--web`/`--android`/`--ios`/`--express` mutually-exclusive platform
group). The 573.0.0 bug fix has no gcloud-go equivalent:

- **573.0.0** — Fix for `gcloud recaptcha keys create` ignoring
  `--testing-score` when creating Android or iOS keys. gcloud-go's
  `rcpKeyBodyFromFlags` (in `internal/cli/recaptcha_keys.go`) sets
  `Key.testingOptions.testingScore` from `--testing-score` on the
  outgoing body before it selects a platform, so the value is applied
  regardless of whether `--android`, `--ios`, or `--web` is set. The
  Python regression path — a per-platform argparse branch that
  silently dropped the flag on the mobile subgroups — does not exist
  in gcloud-go.

## Orchestration Pipelines 582.0.0 (#1817)

- **582.0.0** — New `gcloud beta orchestration-pipelines` command group.
  This is a brand-new top-level command surface introduced in
  gcloud-python; gcloud-go has no `orchestration-pipelines` command
  (the closest name in the tree is `telco-automation orchestration-cluster`,
  which is a distinct product). Adding the group is standalone work —
  it needs its own `internal/cli/orchestration_pipelines*.go` files plus a
  `gcp.OrchestrationPipelinesService` constructor once the API is
  reachable through `google.golang.org/api/orchestrationpipelines/*`
  (or an equivalent client). Tracked here for follow-up so the
  checkbox in #1817 doesn't hang for lack of a code change.

## Oracle Database 581.0.0 (#1816)

The single 581.0.0 bullet groups three Exascale storage flags across
two commands, neither of which needs a gcloud-go CLI change today:

- **`--total-vm-storage-size-gb` on
  `oracle-database cloud-exadata-infrastructures configure-exascale`**
  — gcloud-go's `cloud-exadata-infrastructures` (see
  `internal/cli/oracle_database_cloud_exadata_infrastructures.go`) exposes
  `create`, `delete`, `describe`, and `list`; the
  `configure-exascale` subcommand is not implemented. `configure-exascale`
  in gcloud-python corresponds to the
  `ProjectsLocationsCloudExadataInfrastructuresService.Patch` call
  with a specific field mask covering the Exascale storage settings;
  a straightforward `configure-exascale` (or `update`) subcommand
  could be added later that patches
  `CloudExadataInfrastructureProperties.totalStorageSizeGb` (and
  siblings) using `--config-file`.
- **`--properties-vm-backup-storage-type` /
  `--properties-vm-file-system-storage-type` on
  `oracle-database cloud-vm-clusters create`** — gcloud-go's
  `cloud-vm-clusters create` (see
  `internal/cli/oracle_database_cloud_vm_clusters.go`) takes the full
  `CloudVmCluster` body via `--config-file`, so these settings would
  live under `properties.*StorageType`. The current version of
  `google.golang.org/api/oracledatabase/v1` used by gcloud-go does
  not yet expose the `vmBackupStorageType` /
  `vmFileSystemStorageType` fields on `CloudVmClusterProperties`
  (only `LocalBackupEnabled`, `DbNodeStorageSizeGb`, and
  `StorageManagementType` are present). Once the Go client library
  catches up, both fields become settable via `--config-file` with no
  gcloud-go code change.

## Network Services 575.0.0–580.0.0 (#1815)

All four 575.0.0–580.0.0 items are either already covered or Python-only:

- **580.0.0** — `network-services telemetry-policies delete` promoted
  to BETA. `telemetry-policies` is a v1beta1-only surface that is not
  exposed by `google.golang.org/api/networkservices/v1` and is not
  implemented in gcloud-go's `internal/cli/network_services*.go`. Both the
  subgroup and its `delete` command should land together when the
  v1beta1 client (or the eventual GA promotion) reaches gcloud-go.
- **579.0.0** — `clientTlsPolicy` field deprecation on
  `network-services endpoint-policies`. gcloud-python emits an
  argparse-level deprecation warning; the underlying `EndpointPolicy.
  clientTlsPolicy` field on the Go client is still present, so
  gcloud-go's `endpoint-policies import` (see
  `internal/cli/network_services_endpoint_policies.go`) continues to accept it
  through the YAML body until the API removes it. No Go-side
  deprecation notice is required.
- **579.0.0** — Regional-locations support for the
  `endpoint-policies` resource name pattern. gcloud-go's
  `endpoint-policies` already takes `--location` and derives
  `projects/PROJECT/locations/LOCATION/endpointPolicies/…` from it
  (`nsResourceName` in `internal/cli/network_services_endpoint_policies.go`),
  so users can pass any regional location today; only the Python
  argparse resource-arg validator required updating.
- **575.0.0** — `edge-cache services` import schema updates to allow
  up to 100 `CORSPolicy.allowOrigins` and a `0s` `CDNPolicy.clientTtl`.
  gcloud-python's `edge-cache services import` had client-side
  argparse validators; gcloud-go's `edge-cache services import`
  (see `internal/cli/edge_cache_services.go`) passes the YAML/JSON payload
  straight through and lets the API enforce limits, so raising the
  cap and allowing `0s` requires no CLI change — the requests
  already succeed on the API side.

## Network Security 570.0.0–580.0.0 (#1814)

Most of the 21 items are Python track promotions (alpha→beta or
beta→GA) or Python-only "project scoping" argparse changes on
subgroups that gcloud-go already exposes as project-scoped CRUD
without alpha/beta/GA distinctions. gcloud-go's `authz-policies`,
`firewall-endpoints`, `security-profiles`,
`security-profile-groups`, `secure-access-connect`, and `operations`
subgroups are all wired to real APIs in `internal/cli/network_security*.go`
and take the full resource body via `--config-file` on create/update:

- **580.0.0** — `mcp` / `policyProfile` GA in `authz-policies import`
  and `export`; **580.0.0** — `loadBalancingScheme` made optional in
  the same commands; **577.0.0** — `networkRules` / `snis` support in
  `authz-policies import`. gcloud-go's `authz-policies` (see
  `internal/cli/network_security_policies.go`) takes the full `AuthzPolicy`
  body via `--config-file` on create/update. The Go client exposes
  `AuthzPolicy.policyProfile`, `AuthzPolicy.networkRules`, and
  `AuthzPolicyTarget.loadBalancingScheme` today, so the fields are
  settable through the YAML/JSON payload. `import`/`export` in Python
  are read-modify-write helpers on top of the same PATCH/GET calls
  gcloud-go's `describe` → edit → `update --config-file` flow already
  supports.
- **576.0.0** and **573.0.0** — Track promotions of
  `security-profiles wildfire-analysis` (project scope, BETA
  promotion). gcloud-go's `security-profiles` (see
  `internal/cli/network_security_profiles.go`) is a single project-scoped CRUD
  group with no wildfire-analysis-specific subgroup; the underlying
  `SecurityProfile.customIntercept`/`customMirroring`/`threatPrevention`/
  `wildfireAnalysis` message fields are reachable via `--config-file`.
- **574.0.0** (×2) — `ull-mirroring-engines` and
  `ull-mirroring-collectors` beta / GA promotions. Both subgroups are
  new API surfaces
  (`ProjectsLocationsUllMirroringEnginesService`,
  `ProjectsLocationsUllMirroringCollectorsService` on
  `networksecurity/v1`) that gcloud-go has not implemented yet.
  Adding them is standalone work.
- **573.0.0** — `network-security operations` command group
  (`describe`, `wait`, `list`, `cancel`). Already implemented at
  `internal/cli/network_security.go` (issue 833); `wait` is not exposed
  because gcloud-go's create/update wait on the LRO by default
  (`--async` opts out), but `describe`/`list`/`cancel` are wired via
  the same builder.
- **573.0.0** — Wildfire subgroups / flags on `firewall-endpoints`.
  `firewall-endpoints` (see `internal/cli/network_security_firewall.go`) is a
  project- and organization-scoped CRUD group taking the full
  `FirewallEndpoint` body via `--config-file`; wildfire-related
  fields on the body are reachable through the payload. The
  `wildfire-verdict-change-requests` sub-resource
  (`ProjectsLocationsFirewallEndpointAssociationsWildfireVerdictChangeRequestsService`
  on the Go client) is a new subgroup and belongs to the same
  follow-up as the `ull-mirroring-*` groups above.
- **572.0.0** — `firewall-endpoints` project-scoping GA. Already
  project-scoped in gcloud-go via `addNSOrgFlags`; the org flag is
  optional.
- **571.0.0** (×6) — Project-scoping GA promotions for
  `security-profiles` (delete/describe/export/import/list),
  `security-profiles custom-intercept`,
  `security-profiles custom-mirroring`,
  `security-profiles threat-prevention` (including override
  helpers), `security-profiles url-filtering`, and
  `security-profile-groups`. gcloud-go's `security-profiles` and
  `security-profile-groups` (see `internal/cli/network_security_profiles.go`)
  are single project-scoped CRUD groups; per-type subgroups exist in
  the Python argparse hierarchy but gcloud-go exposes the same field
  surface through `--config-file` on the parent CRUD. Threat-prevention
  override helpers (`add-override`, `delete-override`,
  `list-overrides`, `update-override`) map to fields on the
  `SecurityProfile.threatPrevention.severityOverrides` /
  `threatOverrides` arrays; those are set through the payload today.
- **570.0.0** — `secure-access-connect` GA (attachments, realms).
  Already implemented in gcloud-go via the v1beta1 REST client (see
  `internal/cli/network_security_sac.go`, issue #835).
- **570.0.0** — Symantec integration / localization flags restricted
  to ALPHA/BETA. gcloud-go does not maintain per-track argparse
  gates; the underlying Symantec-integration fields on the
  security-profile body are always reachable via `--config-file`
  because they are not track-limited on the API side.

## Network Management 570.0.0–578.0.0 (#1813)

Two of the six items map onto fields the current
`connectivity-tests create` already accepts via `--config-from-file`, and
the other four are new subgroups gcloud-go has not implemented yet:

- **578.0.0** — `--source-dms-private-connection` on
  `network-management connectivity-tests`. Populates
  `Endpoint.dmsPrivateConnection` (a string field on the connectivity
  test's source/destination endpoint, exposed by
  `google.golang.org/api/networkmanagement/v1`). gcloud-go's
  `connectivity-tests create` (see `internal/cli/network_management.go`) takes
  the full `ConnectivityTest` body via `--config-from-file`, so the
  field is settable through the YAML/JSON payload today; adding a
  dedicated convenience flag is optional.
- **575.0.0** — `--source-cloud-run-job` on
  `network-management connectivity-tests`. Populates
  `Endpoint.cloudRunJob`; reachable via `--config-from-file` for the
  same reason.
- **570.0.0** — `network-management network-monitoring-providers
  monitoring-points` subgroup (agents that send probes). gcloud-go's
  `network-monitoring-providers` (see
  `internal/cli/network_management_network_monitoring_providers.go`) is served
  by a raw REST client (`netmgmtMonRest`) against the v1beta1 surface;
  it wires the provider-level commands (`create`, `delete`, `describe`,
  `generate-monitoring-point-config`, `generate-provider-access-token`,
  `list`) but not the nested `monitoring-points` sub-resource. Adding
  the subgroup is a distinct piece of work.
- **570.0.0** — Same story for the `network-paths` subgroup
  (hop-by-hop route and active delivery quality between a monitoring
  point and a destination).
- **570.0.0** — Same story for the `web-paths` subgroup (monitored web
  applications or URLs).
- **570.0.0** — `network-management network-monitoring-providers`
  top-level command group. Already implemented in gcloud-go at
  `internal/cli/network_management_network_monitoring_providers.go` (tracked
  under #954); only the three nested subgroups above remain.

## Network Connectivity 570.0.0–580.0.0 (#1812)

gcloud-go's `network-connectivity hubs` and `spokes` commands (see
`internal/cli/network_connectivity_hubs.go`) take the full `Hub` / `Spoke` body
via `--config-file`, and gcloud-go does not maintain separate
alpha/beta/GA tracks. That covers four of the five items:

- **580.0.0** —
  `--export-psc-published-services-and-regional-google-apis` and
  `--export-psc-global-google-apis` on `network-connectivity hubs
  create` and `update`. Both flags populate boolean fields on the
  `Hub.exportPsc*` surface (see
  `google.golang.org/api/networkconnectivity/v1.Hub`), settable via
  `--config-file` today.
- **573.0.0** — Updated `--region` help text on
  `network-connectivity transports create` (`registerNCTransports` in
  `internal/cli/network_connectivity_resources.go`) to list supported regions.
  gcloud-go's `--location` flag description does not enumerate valid
  values — that list is served by the API and changes over time; the
  Python help-text expansion is a Python-only refresh and adding a
  static enumeration in gcloud-go would go stale between releases.
- **570.0.0** — `network-connectivity spokes gateways` `create` / `update`
  GA promotion. gcloud-go's `spokes create` / `update` already accept
  the full `Spoke` body via `--config-file`; `Spoke.gateway`
  (`*Gateway`) is exposed by the Go client, so gateway spokes are
  creatable today by populating `gateway: {...}` in the YAML/JSON payload.
- **570.0.0** — `HYBRID_INSPECTION` preset topology on `hubs create`
  GA. `Hub.presetTopology` accepts `"HYBRID_INSPECTION"` via
  `--config-file`; no Go-side enum to update.

The remaining item is a legitimate new subgroup gcloud-go has not
implemented:

- **572.0.0** — `network-connectivity spokes gateways advertised-routes`
  subgroup GA (`create`, `delete`, `describe`, `list`). This is a
  distinct API surface
  (`ProjectsLocationsSpokesGatewayAdvertisedRoutesService` on the Go
  client), not a flag on an existing command. Adding the subgroup is a
  standalone piece of work (its own `registerNCSpokeGatewayAdvertisedRoutes`
  builder mirroring the existing `ncCRUD` pattern in
  `internal/cli/network_connectivity_hubs.go`) — tracked here for follow-up.

## Metastore 580.0.0 (#1811)

Both 580.0.0 items are on `gcloud beta metastore services migrations
start`, which is a subgroup that does not exist in gcloud-go. The
`metastore services` group in `internal/cli/metastore.go` currently wires
`create`, `delete`, `describe`, `list`, `update`, IAM, alter/move/query,
export, import, restore, and the nested `backups` subgroup — no
`migrations` subgroup — so both items land when the migrations subgroup
is added:

- **580.0.0** — Lakehouse runtime catalog support in
  `metastore services migrations start`. The `MigrationExecution` /
  `StartMigrationRequest` proto exposes the target-catalog fields the
  new flag populates; nothing to add until the migrations subgroup lands.
- **580.0.0** — Cloud SQL migration arguments deprecated in
  `metastore services migrations start`. gcloud-go never exposed the
  Cloud SQL migration flags, so there is no deprecation to mirror.

## Looker 576.0.0 (#1810)

Both 576.0.0 items are already reachable in gcloud-go without new flags
or output changes:

- **576.0.0** — `--release-channel` and
  `--accelerated-security-patch-enabled` GA promotion on
  `gcloud looker instances create` and `update`. In gcloud-go those
  commands take the full `looker.Instance` body via `--config-file` (see
  `internal/cli/looker.go`), and `google.golang.org/api/looker/v1` already
  exposes `Instance.releaseChannel` and
  `Instance.acceleratedSecurityPatchEnabled`, so both fields are
  settable today by populating them in the YAML/JSON payload.
  gcloud-go does not maintain separate alpha/beta/GA tracks, so the
  promotion has no track surface to sync.
- **576.0.0** — `RELEASE_CHANNEL` and `ACCELERATED_SECURITY_PATCH_ENABLED`
  columns added to `gcloud looker instances describe` output in GA.
  gcloud-python's describe uses a per-track projection that hides some
  fields on GA; gcloud-go's `runLKInstDescribe` (`internal/cli/looker.go`) calls
  `emitFormatted(got, flagLKFormat)` on the full `Instance` object, so
  users already see `releaseChannel` and
  `acceleratedSecurityPatchEnabled` (and every other resource field) in
  the default YAML output today.

## Cloud Functions 579.0.0 (#1779)

Both 579.0.0 items land in `gcloud functions deploy` / `gcloud functions
upgrade`, neither of which is implemented in gcloud-go (`deploy` is
registered as a `"Not yet implemented"` stub in `internal/cli/functions.go`, and
`upgrade` is not present at all, since only the IAM, event-types, logs,
regions, and runtimes subgroups are wired to real APIs today under
#860–#864 as part of #342). The two items should land alongside a real
implementation of `functions deploy` / `functions upgrade`:

- **579.0.0** — `all-traffic` added as an allowed value for
  `--direct-vpc-egress` on `functions deploy`. In the v2 Cloud Functions
  API this maps to `serviceConfig.vpcConnectorEgressSettings =
  "ALL_TRAFFIC"` — a value the Go client
  (`google.golang.org/api/cloudfunctions/v2`) already accepts on the
  `ServiceConfig` proto. Nothing to add until `functions deploy` gains a
  real create/update path.
- **579.0.0** — `functions upgrade` promoted to GA. gcloud-go has no
  `functions upgrade` command yet; the promotion is a Python-track
  change with no analogue in the Go binary.

## Cloud Firestore Emulator 577.0.0–579.0.0 (#1778)

gcloud-go's `emulators firestore` group is a stub (see `internal/cli/emulators.go`:
`registerStubGroup(emulatorsCmd, "firestore", ..., "start", "env-init")`)
because gcloud-go does not bundle the Java-based Cloud Firestore emulator
jar. Both upstream items are therefore not applicable to the current
gcloud-go binary and should land alongside a future implementation of
`emulators firestore start`:

- **579.0.0** — `--require-indexes` and `--index-file` flags on
  `gcloud emulators firestore start`. Both flags are Java-jar-side
  toggles that only make sense once gcloud-go actually launches the
  emulator process; they belong with the eventual `emulators firestore`
  implementation.
- **577.0.0** — Cloud Firestore emulator v1.22.0 bump (DML support for
  the Pipelines API, the same `--require-indexes`/`--index-file` flags,
  and a `<JRE 25` deprecation warning). Bundled-jar version bumps do
  not translate to gcloud-go, and the JRE-version warning is emitted by
  the jar at start-up — no CLI code to sync.

## Cloud Firestore 582.0.0 (#1777)

- **582.0.0** — Search shorthands on
  `gcloud beta firestore indexes composite create`. The Python change
  adds argparse convenience syntax (e.g. `--field=name,search=true`)
  that maps onto `GoogleFirestoreAdminV1IndexField.searchConfig` (a
  `GoogleFirestoreAdminV1SearchConfig`) inside the composite index body.
  gcloud-go's `firestore indexes composite create` command (see
  `internal/cli/firestore_fields_indexes.go`) takes the full
  `GoogleFirestoreAdminV1Index` via `--config-file`, and the Go client
  already exposes `IndexField.searchConfig` and
  `IndexField.vectorConfig`, so search-index configuration is settable
  today by populating `fields[i].searchConfig` in the YAML/JSON payload.
  gcloud-go also does not maintain a separate `beta` track — the
  gcloud-python beta-only surface lands under the single command in
  gcloud-go.

## Cloud Datastream 571.0.0–574.0.0 (#1776)

The `--sql-where-clause` flag on `gcloud datastream objects start-backfill`
(571.0.0) is implemented — it populates
`StartBackfillJobRequest.eventFilter.sqlWhereClause` on the outgoing
request; see `internal/cli/datastream_all.go`. The remaining three items don't
need CLI changes:

- **574.0.0** — Regional Endpoints (REP) support for all Datastream
  commands. gcloud-python routed its HTTP client through
  `<region>-datastream.googleapis.com` transparently for regional
  operations. gcloud-go relies on Google's global
  `datastream.googleapis.com` endpoint (fronted at the load-balancer
  layer for regional routing); the Go client library
  (`google.golang.org/api/datastream/v1`) does not require or benefit
  from per-region endpoint overrides for correctness. If future latency
  work calls for regional endpoints, `DatastreamService` in
  `internal/gcp/clients.go` can grow the same
  `option.WithEndpoint("https://<region>-datastream.googleapis.com/")`
  routing already used by `dataproc` and `aiplatform`.
- **573.0.0** — Dataverse, Salesforce Marketing Cloud, and ServiceNow
  connection-profile types on `datastream connection-profiles create`
  and `update`. gcloud-go's `connection-profiles create`/`update`
  commands take the full `ConnectionProfile` body via `--config-file`
  (see `internal/cli/datastream_all.go`), and
  `google.golang.org/api/datastream/v1` already exposes
  `ConnectionProfile.dataverseProfile`,
  `ConnectionProfile.salesforceMarketingCloudProfile`, and
  `ConnectionProfile.serviceNowProfile`, so all three source types are
  settable through the YAML/JSON payload today.
- **573.0.0** — Same three source types on `datastream streams create`
  and `update`. `Stream.sourceConfig.sourceConnectionProfile` references
  the connection-profile resource, and the corresponding source-specific
  fields on `SourceConfig` (`dataverseSourceConfig`,
  `salesforceMarketingCloudSourceConfig`, `serviceNowSourceConfig`) are
  exposed by the Go client; both `streams create` and `update` take the
  full `Stream` body via `--config-file`.

## Cloud Dataproc 569.0.0–579.0.0 (#1775)

gcloud-go's `dataproc clusters create/update`, `dataproc workflow-templates
set-managed-cluster`, and `dataproc batches submit` all take the full
`Cluster` / `ManagedCluster` / `Batch` body via `--config-file`
(`--source` for workflow templates — see `internal/cli/dataproc_clusters.go`,
`internal/cli/dataproc_workflow_templates.go`, `internal/cli/dataproc_batches.go`), so any
proto field exposed by `google.golang.org/api/dataproc/v1` is already
settable through the YAML/JSON payload. The five payload-reachable
items therefore don't need new CLI flags:

- **579.0.0** — GA promotion of `--master-instance-selection`,
  `--master-instance-flexibility-policy-file`, `--worker-instance-selection`,
  `--worker-instance-flexibility-policy-file`,
  `--secondary-worker-instance-selection`, and
  `--secondary-worker-instance-flexibility-policy-file` on `dataproc
  clusters create` and `dataproc workflow-templates set-managed-cluster`.
  All six populate `InstanceGroupConfig.instanceFlexibilityPolicy`
  (`instanceSelectionList` / `provisioningModelMix`) on the master,
  worker, or secondary-worker `InstanceGroupConfig` in the Cluster body.
  gcloud-go does not maintain separate alpha/beta/GA tracks and accepts
  the field directly from the payload today.
- **575.0.0** — `--master-machine-types` on `dataproc clusters create`.
  Populates `masterConfig.instanceFlexibilityPolicy.instanceSelectionList`
  entries (`{machineType, rank}`) — same field set as the flexibility
  policy above; reachable via `--config-file`.
- **571.0.0** — `--confidential-compute-type` on `dataproc clusters
  create`. Populates
  `gceClusterConfig.confidentialInstanceConfig.confidentialInstanceType`
  (`SEV` / `SEV_SNP` / `TDX`) which is exposed by the Go client's
  `ConfidentialInstanceConfig` struct.
- **571.0.0** — `--confidential-compute` deprecation on `dataproc
  clusters create`. gcloud-go never surfaced its own
  `--confidential-compute` flag; both the deprecated
  `enableConfidentialCompute` bool and the replacement
  `confidentialInstanceType` enum are set on the same
  `ConfidentialInstanceConfig` message and reached through `--config-file`.
  The deprecation is a Python-argparse warning with no Go analogue.
- **569.0.0** — `--resource-manager-tag` on `dataproc batches submit`.
  Populates `environmentConfig.executionConfig.resourceManagerTags` on
  the Batch body, which is already exposed by the Go client's
  `ExecutionConfig` struct.

The remaining two items don't map onto existing gcloud-go surfaces:

- **576.0.0** — GA promotion of `dataproc batches submit pyspark-notebook`.
  gcloud-go's `batches submit` takes the full `Batch` body via
  `--config-file`, and the Go client already exposes
  `Batch.pysparkNotebookBatch` (`*PySparkNotebookBatch`), so callers can
  submit a PySpark-notebook batch today by setting `pysparkNotebookBatch`
  in the YAML/JSON payload. gcloud-python's dedicated
  `submit pyspark-notebook` subcommand is a Python argparse convenience
  that maps a small set of positional/flag arguments to the same field;
  the GA promotion has no track distinction to mirror.
- **569.0.0** — `--resource-manager-tag` on `dataproc sessions create`.
  gcloud-go does not implement the `dataproc sessions` subgroup;
  `resourceManagerTags` on `Session.environmentConfig.executionConfig`
  should land as part of adding the sessions group.

## Cloud Backup DR 570.0.0–580.0.0 (#1769)

All four items add flags to `gcloud backup-dr backup-plans` and
`gcloud backup-dr backups restore` commands. gcloud-go's entire
`backup-dr` surface (all twelve sub-groups, including `backup-plans`,
`backups`, `management-servers`, etc.) is registered as `"not yet
implemented"` stubs in `internal/cli/backup_dr.go` (tracked under #303), so there
is no create-request/patch-request builder or restore surface for these
flags to hang off of yet:

- **580.0.0** — `boot-disk-only` and `disk-exclusion-labels` selective-disk
  backup properties under `--compute-instance-properties` in
  `backup-dr backup-plans create` / `update`.
- **580.0.0** — `--source-instance-boot-disk` and
  `--source-instance-disk-device-name` on `backup-dr backups restore disk`
  for individual disk restore from a compute instance backup.
- **578.0.0** — `--log-retention-days` across `backup-dr backup-plans
  create` / `update` for PITR log retention configuration.
- **570.0.0** — `--use-project-service-account` on
  `backup-dr backups restore compute` and
  `backup-dr backups restore disk`.

These four items should land alongside the eventual real implementation
of the `backup-dr` surface (#303); adding CLI flags to stubs that return
`"not yet implemented"` would only mislead callers.

## Cloud Auth 579.0.0–581.0.0 (#1768)

All three items add or enable Enterprise Certificate Proxy (ECP) HTTP
Proxy support in the Python auth stack. gcloud-go does not implement ECP
(the `auth enterprise-certificate-config` group is a stub — see
`registerStubGroup(authCmd, "enterprise-certificate-config", ...)` in
`internal/cli/auth.go`), and the Go binary uses the standard `crypto/tls` stack
plus `HTTP_PROXY`/`HTTPS_PROXY` environment variables for its transport,
so none of these translate to gcloud-go code today:

- **581.0.0** — ECP HTTP Proxy enabled by default for context-aware mTLS
  requests. gcloud-go has no ECP HTTP proxy toggle to flip.
- **579.0.0** — ECP HTTP Proxy support enabled for external users
  (disabled by default). Same reason: no ECP support to gate.
- **579.0.0** — `--ecp-http-proxy` flag on
  `gcloud auth enterprise-certificate-config create` to specify a custom
  ECP HTTP proxy binary path. `enterprise-certificate-config create` is a
  stub in gcloud-go, so the flag has no create-request builder to wire
  into. When ECP is implemented in gcloud-go, `--ecp-http-proxy` should be
  added alongside the rest of the create-request surface.

## Cloud Alerting 570.0.0 (#1767)

- **Fixing List Alerts `gcloud` CLI example commands** (570.0.0) — the
  upstream fix is entirely inside the Python argparse `examples` block of
  `surface/monitoring/policies/list.yaml`, refining the `--sort-by` and
  `--filter` snippets shown in `gcloud monitoring policies list --help`.
  gcloud-go's `monitoring policies list` command (see `internal/cli/monitoring.go`)
  provides its own short help text and does not carry the Python
  example strings, so there is nothing to sync into the Go binary. Users
  who want the refreshed example commands can consult the upstream
  [alerting policies filter/sort reference](https://cloud.google.com/monitoring/api/v3/sorting-and-filtering#alertpolicy).

## Access Context Manager 572.0.0–575.0.0 (#1766)

Both cloud-bindings items are already reachable through gcloud-go's
`--config-file` body and do not require new flags:

- **`--service-account` and `--service-account-project-number` exposed for
  `gcloud access-context-manager cloud-bindings` in the GA track**
  (575.0.0) — gcloud-python promoted two ALPHA-only argparse flags that map
  onto `GcpUserAccessBinding.principal.serviceAccount` and
  `GcpUserAccessBinding.principal.serviceAccountProjectNumber`. gcloud-go's
  `cloud-bindings create` and `update` commands (see `internal/cli/acm_cloud_bindings.go`)
  do not maintain separate alpha/beta/GA tracks and take the full
  `GcpUserAccessBinding` body via `--config-file`, so both fields are already
  settable today by populating `principal.serviceAccount` /
  `principal.serviceAccountProjectNumber` in the YAML or JSON payload.
- **`--group-key` on `gcloud access-context-manager cloud-bindings create`
  made optional in GA** (572.0.0) — Python dropped its argparse `required:
  true` marker so the GA track matches the alpha behaviour. gcloud-go never
  exposed `--group-key` as a flag; `groupKey` is one of the many
  `GcpUserAccessBinding` fields loaded from `--config-file`, so the field
  has always been optional in gcloud-go and no CLI change is required.

## BigLake 570.0.0–578.0.0 (#1761)

- **Track promotions (alpha→beta, beta→GA)** across 570.0.0–576.0.0 for
  `gcloud biglake hive catalogs/databases/tables`,
  `gcloud biglake delta-sharing <catalogs|shares|schemas|tables>`,
  `gcloud biglake data-product-sharing publish`,
  `gcloud biglake iceberg catalogs`, and the
  `--unity-service-principal-application-id` / federated unity catalog
  flags of `gcloud biglake iceberg catalogs`. gcloud-go does not maintain
  separate alpha/beta/GA tracks, so track-promotion release notes do not
  translate to code changes.
- **New flags/values on `gcloud biglake iceberg catalogs create/update`**
  across 570.0.0–576.0.0 (`--primary-location` promoted to GA, the
  `lakehouse` option on `--catalog=type`, and the federated unity catalog
  flags) — gcloud-go's `biglake iceberg catalogs create` and `update`
  accept the catalog body via `--config-file`, so setting
  `catalog-type: lakehouse`, `primary-location`, and the federated unity
  fields (including `unity-service-principal-application-id`) in the YAML
  or JSON payload is supported today.
- **`X-Iceberg-Access-Delegation: vended-credentials` header fix on
  `gcloud biglake iceberg tables`** (578.0.0),
  **`gcloud biglake hive tables create/update`** (575.0.0/576.0.0),
  **`gcloud biglake delta-sharing …`**, and
  **`gcloud biglake data-product-sharing publish`** — gcloud-go has not
  ported the `biglake iceberg tables`, `biglake iceberg namespaces`,
  `biglake hive`, `biglake delta-sharing`, or
  `biglake data-product-sharing` subgroups yet, so these upstream changes
  land automatically when those subgroups are added. The only BigLake
  surface gcloud-go currently exposes is `biglake iceberg catalogs`, which
  is unaffected by the header bug.
