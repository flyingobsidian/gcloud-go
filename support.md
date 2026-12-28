# gcloud-go Command Support

How gcloud-go supports the GA commands and flags of gcloud-python 596.0.2. Generated on 2026-12-26 by `scripts/support/generate.py` from gcloud-python's static completion tree (`data/cli/gcloud_completions.py`) and gcloud-go's command tree (`TestSupportTreeDump`); regenerate it after changing commands.

Status of each command:

- **Full**: implemented, with every gcloud-python flag.
- **Partial**: implemented, but some gcloud-python flags are missing. Many such commands take the request body from a file instead (`--config-file`, `--config-from-file`, `--source`, ...), listed under gcloud-go-only flags.
- **Stub**: registered, but fails with "not yet implemented".
- **Missing**: not registered.

Only names are compared: positional arguments, flag values and behaviour are not. The completion tree omits hidden commands and flags, and alpha, beta and preview commands are not listed (gcloud-go follows the GA track).

## Summary

| | Commands |
|---|---|
| gcloud-python GA commands | 5985 |
| Full | 1252 |
| Partial | 2036 |
| Stub | 470 |
| Missing | 2227 |
| Implemented (Full + Partial) | 54.9% |
| gcloud-go-only commands | 254 |

## Global flags

`--version` is a root flag in both (`gcloud --version`).

| Flag | gcloud-python | gcloud-go |
|---|---|---|
| `--access-token-file` | yes | yes |
| `--account` | yes | yes |
| `--billing-project` | yes | yes |
| `--configuration` | yes | yes |
| `--filter` | no | yes |
| `--flags-file` | yes | yes |
| `--flatten` | yes | yes |
| `--format` | yes | yes |
| `--help` | yes | yes |
| `--impersonate-service-account` | yes | yes |
| `--log-http` | yes | yes |
| `--project` | yes | yes |
| `--quiet` | yes | yes |
| `--trace-token` | yes | yes |
| `--user-output-enabled` | yes | yes |
| `--verbosity` | yes | yes |
| `--version` | yes | yes |
| `--zone` | no | yes |

## Command groups

| Group | Commands | Full | Partial | Stub | Missing |
|---|---|---|---|---|---|
| [`access-approval`](#gcloud-access-approval) | 9 | 6 | 2 | 0 | 1 |
| [`access-context-manager`](#gcloud-access-context-manager) | 45 | 11 | 30 | 0 | 4 |
| [`active-directory`](#gcloud-active-directory) | 29 | 8 | 19 | 0 | 2 |
| [`agent-identity`](#gcloud-agent-identity) | 27 | 15 | 9 | 0 | 3 |
| [`agent-registry`](#gcloud-agent-registry) | 45 | 32 | 13 | 0 | 0 |
| [`ai`](#gcloud-ai) | 81 | 24 | 53 | 0 | 4 |
| [`ai-platform`](#gcloud-ai-platform) | 29 | 1 | 26 | 0 | 2 |
| [`alloydb`](#gcloud-alloydb) | 36 | 12 | 21 | 0 | 3 |
| [`anthos`](#gcloud-anthos) | 10 | 0 | 0 | 2 | 8 |
| [`api-gateway`](#gcloud-api-gateway) | 25 | 8 | 11 | 0 | 6 |
| [`apigee`](#gcloud-apigee) | 19 | 6 | 9 | 0 | 4 |
| [`apihub`](#gcloud-apihub) | 84 | 25 | 26 | 0 | 33 |
| [`app`](#gcloud-app) | 49 | 32 | 9 | 6 | 2 |
| [`app-lifecycle-manager`](#gcloud-app-lifecycle-manager) | 40 | 40 | 0 | 0 | 0 |
| [`app-topology`](#gcloud-app-topology) | 6 | 6 | 0 | 0 | 0 |
| [`apphub`](#gcloud-apphub) | 37 | 17 | 15 | 0 | 5 |
| [`artifacts`](#gcloud-artifacts) | 83 | 30 | 48 | 0 | 5 |
| [`asset`](#gcloud-asset) | 24 | 11 | 13 | 0 | 0 |
| [`assured`](#gcloud-assured) | 11 | 3 | 4 | 0 | 4 |
| [`audit-manager`](#gcloud-audit-manager) | 8 | 3 | 2 | 0 | 3 |
| [`auth`](#gcloud-auth) | 14 | 4 | 7 | 0 | 3 |
| [`backup-dr`](#gcloud-backup-dr) | 69 | 0 | 0 | 33 | 36 |
| [`batch`](#gcloud-batch) | 7 | 3 | 4 | 0 | 0 |
| [`beyondcorp`](#gcloud-beyondcorp) | 20 | 4 | 14 | 0 | 2 |
| [`biglake`](#gcloud-biglake) | 54 | 3 | 5 | 0 | 46 |
| [`bigtable`](#gcloud-bigtable) | 86 | 22 | 43 | 0 | 21 |
| [`billing`](#gcloud-billing) | 15 | 9 | 6 | 0 | 0 |
| [`bms`](#gcloud-bms) | 38 | 0 | 22 | 0 | 16 |
| [`bq`](#gcloud-bq) | 4 | 0 | 4 | 0 | 0 |
| [`builds`](#gcloud-builds) | 54 | 10 | 11 | 5 | 28 |
| [`certificate-manager`](#gcloud-certificate-manager) | 34 | 12 | 20 | 0 | 2 |
| [`cheat-sheet`](#gcloud-cheat-sheet) | 1 | 1 | 0 | 0 | 0 |
| [`cloud-shell`](#gcloud-cloud-shell) | 3 | 0 | 0 | 3 | 0 |
| [`cloudlocationfinder`](#gcloud-cloudlocationfinder) | 3 | 1 | 2 | 0 | 0 |
| [`cluster-director`](#gcloud-cluster-director) | 10 | 4 | 6 | 0 | 0 |
| [`colab`](#gcloud-colab) | 26 | 8 | 18 | 0 | 0 |
| [`compliance-manager`](#gcloud-compliance-manager) | 21 | 0 | 0 | 18 | 3 |
| [`components`](#gcloud-components) | 8 | 1 | 2 | 5 | 0 |
| [`composer`](#gcloud-composer) | 41 | 23 | 18 | 0 | 0 |
| [`compute`](#gcloud-compute) | 912 | 32 | 48 | 115 | 717 |
| [`config`](#gcloud-config) | 10 | 3 | 6 | 0 | 1 |
| [`container`](#gcloud-container) | 423 | 6 | 36 | 27 | 354 |
| [`data-catalog`](#gcloud-data-catalog) | 14 | 10 | 4 | 0 | 0 |
| [`database-migration`](#gcloud-database-migration) | 51 | 0 | 45 | 0 | 6 |
| [`dataflow`](#gcloud-dataflow) | 22 | 9 | 5 | 0 | 8 |
| [`datalineage`](#gcloud-datalineage) | 16 | 4 | 12 | 0 | 0 |
| [`dataplex`](#gcloud-dataplex) | 140 | 14 | 7 | 21 | 98 |
| [`dataproc`](#gcloud-dataproc) | 80 | 28 | 28 | 0 | 24 |
| [`datastore`](#gcloud-datastore) | 10 | 3 | 4 | 2 | 1 |
| [`datastream`](#gcloud-datastream) | 31 | 0 | 30 | 0 | 1 |
| [`deploy`](#gcloud-deploy) | 59 | 22 | 34 | 3 | 0 |
| [`deployment-manager`](#gcloud-deployment-manager) | 15 | 8 | 7 | 0 | 0 |
| [`design-center`](#gcloud-design-center) | 73 | 9 | 6 | 0 | 58 |
| [`developer-connect`](#gcloud-developer-connect) | 28 | 6 | 9 | 0 | 13 |
| [`developer-knowledge`](#gcloud-developer-knowledge) | 3 | 3 | 0 | 0 | 0 |
| [`dns`](#gcloud-dns) | 42 | 9 | 33 | 0 | 0 |
| [`docker`](#gcloud-docker) | 1 | 0 | 0 | 0 | 1 |
| [`domains`](#gcloud-domains) | 21 | 2 | 9 | 0 | 10 |
| [`edge-cache`](#gcloud-edge-cache) | 23 | 7 | 16 | 0 | 0 |
| [`edge-cloud`](#gcloud-edge-cloud) | 72 | 0 | 0 | 28 | 44 |
| [`emulators`](#gcloud-emulators) | 4 | 0 | 0 | 3 | 1 |
| [`endpoints`](#gcloud-endpoints) | 14 | 9 | 4 | 0 | 1 |
| [`essential-contacts`](#gcloud-essential-contacts) | 6 | 0 | 0 | 6 | 0 |
| [`eventarc`](#gcloud-eventarc) | 43 | 16 | 27 | 0 | 0 |
| [`feedback`](#gcloud-feedback) | 1 | 1 | 0 | 0 | 0 |
| [`filestore`](#gcloud-filestore) | 27 | 4 | 15 | 0 | 8 |
| [`firebase`](#gcloud-firebase) | 18 | 1 | 9 | 0 | 8 |
| [`firestore`](#gcloud-firestore) | 45 | 15 | 26 | 3 | 1 |
| [`functions`](#gcloud-functions) | 17 | 4 | 5 | 7 | 1 |
| [`gemini`](#gcloud-gemini) | 87 | 0 | 0 | 44 | 43 |
| [`healthcare`](#gcloud-healthcare) | 64 | 16 | 22 | 0 | 26 |
| [`help`](#gcloud-help) | 1 | 0 | 0 | 0 | 1 |
| [`iam`](#gcloud-iam) | 164 | 34 | 30 | 16 | 84 |
| [`iap`](#gcloud-iap) | 25 | 4 | 15 | 6 | 0 |
| [`identity`](#gcloud-identity) | 14 | 5 | 9 | 0 | 0 |
| [`ids`](#gcloud-ids) | 5 | 1 | 4 | 0 | 0 |
| [`info`](#gcloud-info) | 1 | 0 | 1 | 0 | 0 |
| [`infra-manager`](#gcloud-infra-manager) | 28 | 14 | 14 | 0 | 0 |
| [`init`](#gcloud-init) | 1 | 1 | 0 | 0 | 0 |
| [`kms`](#gcloud-kms) | 86 | 28 | 40 | 0 | 18 |
| [`logging`](#gcloud-logging) | 53 | 21 | 28 | 0 | 4 |
| [`looker`](#gcloud-looker) | 17 | 7 | 10 | 0 | 0 |
| [`lustre`](#gcloud-lustre) | 17 | 0 | 0 | 10 | 7 |
| [`managed-kafka`](#gcloud-managed-kafka) | 37 | 16 | 21 | 0 | 0 |
| [`memcache`](#gcloud-memcache) | 13 | 5 | 6 | 0 | 2 |
| [`memorystore`](#gcloud-memorystore) | 38 | 16 | 20 | 0 | 2 |
| [`metastore`](#gcloud-metastore) | 44 | 21 | 17 | 0 | 6 |
| [`migration`](#gcloud-migration) | 9 | 4 | 5 | 0 | 0 |
| [`ml`](#gcloud-ml) | 27 | 0 | 0 | 20 | 7 |
| [`model-armor`](#gcloud-model-armor) | 9 | 2 | 7 | 0 | 0 |
| [`monitoring`](#gcloud-monitoring) | 28 | 11 | 10 | 0 | 7 |
| [`netapp`](#gcloud-netapp) | 77 | 14 | 52 | 0 | 11 |
| [`network-connectivity`](#gcloud-network-connectivity) | 86 | 9 | 36 | 0 | 41 |
| [`network-management`](#gcloud-network-management) | 30 | 4 | 15 | 0 | 11 |
| [`network-security`](#gcloud-network-security) | 178 | 40 | 76 | 0 | 62 |
| [`network-services`](#gcloud-network-services) | 110 | 25 | 41 | 29 | 15 |
| [`notebooks`](#gcloud-notebooks) | 1 | 0 | 1 | 0 | 0 |
| [`observability`](#gcloud-observability) | 22 | 6 | 5 | 0 | 11 |
| [`oracle-database`](#gcloud-oracle-database) | 114 | 36 | 65 | 0 | 13 |
| [`org-policies`](#gcloud-org-policies) | 9 | 0 | 0 | 9 | 0 |
| [`organizations`](#gcloud-organizations) | 6 | 2 | 4 | 0 | 0 |
| [`pam`](#gcloud-pam) | 19 | 3 | 16 | 0 | 0 |
| [`parametermanager`](#gcloud-parametermanager) | 12 | 3 | 8 | 0 | 1 |
| [`policy-intelligence`](#gcloud-policy-intelligence) | 3 | 0 | 2 | 0 | 1 |
| [`policy-troubleshoot`](#gcloud-policy-troubleshoot) | 1 | 0 | 1 | 0 | 0 |
| [`privateca`](#gcloud-privateca) | 47 | 15 | 32 | 0 | 0 |
| [`projects`](#gcloud-projects) | 12 | 7 | 5 | 0 | 0 |
| [`publicca`](#gcloud-publicca) | 1 | 0 | 1 | 0 | 0 |
| [`pubsub`](#gcloud-pubsub) | 65 | 32 | 33 | 0 | 0 |
| [`quotas`](#gcloud-quotas) | 8 | 0 | 0 | 0 | 8 |
| [`recaptcha`](#gcloud-recaptcha) | 15 | 10 | 5 | 0 | 0 |
| [`recommender`](#gcloud-recommender) | 13 | 0 | 13 | 0 | 0 |
| [`redis`](#gcloud-redis) | 52 | 21 | 21 | 0 | 10 |
| [`resource-manager`](#gcloud-resource-manager) | 58 | 12 | 20 | 0 | 26 |
| [`run`](#gcloud-run) | 63 | 9 | 46 | 0 | 8 |
| [`scc`](#gcloud-scc) | 83 | 15 | 41 | 0 | 27 |
| [`scheduler`](#gcloud-scheduler) | 17 | 7 | 8 | 0 | 2 |
| [`secrets`](#gcloud-secrets) | 23 | 10 | 13 | 0 | 0 |
| [`service-directory`](#gcloud-service-directory) | 26 | 11 | 11 | 0 | 4 |
| [`service-extensions`](#gcloud-service-extensions) | 25 | 5 | 18 | 0 | 2 |
| [`service-health`](#gcloud-service-health) | 6 | 0 | 0 | 6 | 0 |
| [`services`](#gcloud-services) | 25 | 5 | 18 | 0 | 2 |
| [`source`](#gcloud-source) | 10 | 4 | 5 | 0 | 1 |
| [`source-manager`](#gcloud-source-manager) | 58 | 0 | 54 | 0 | 4 |
| [`spanner`](#gcloud-spanner) | 71 | 20 | 42 | 3 | 6 |
| [`sql`](#gcloud-sql) | 87 | 25 | 33 | 0 | 29 |
| [`storage`](#gcloud-storage) | 86 | 10 | 30 | 6 | 40 |
| [`support`](#gcloud-support) | 7 | 0 | 0 | 0 | 7 |
| [`survey`](#gcloud-survey) | 1 | 1 | 0 | 0 | 0 |
| [`tasks`](#gcloud-tasks) | 24 | 10 | 6 | 0 | 8 |
| [`topic`](#gcloud-topic) | 18 | 0 | 0 | 18 | 0 |
| [`transcoder`](#gcloud-transcoder) | 8 | 4 | 4 | 0 | 0 |
| [`transfer`](#gcloud-transfer) | 21 | 13 | 7 | 0 | 1 |
| [`vector-search`](#gcloud-vector-search) | 28 | 5 | 7 | 0 | 16 |
| [`version`](#gcloud-version) | 1 | 1 | 0 | 0 | 0 |
| [`vmware`](#gcloud-vmware) | 88 | 9 | 31 | 0 | 48 |
| [`workbench`](#gcloud-workbench) | 30 | 15 | 15 | 0 | 0 |
| [`workflows`](#gcloud-workflows) | 12 | 3 | 3 | 4 | 2 |
| [`workload-identity`](#gcloud-workload-identity) | 1 | 0 | 0 | 0 | 1 |
| [`workspace-add-ons`](#gcloud-workspace-add-ons) | 9 | 5 | 4 | 0 | 0 |
| [`workstations`](#gcloud-workstations) | 24 | 0 | 12 | 12 | 0 |

## Commands

Per group: the implemented commands with their flags, then the stub and missing commands. Command names are relative to the group.

### gcloud access-approval

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `requests approve` | Full |  |  | `--expire-time`, `--folder`, `--organization` |
| `requests dismiss` | Full |  |  | `--folder`, `--organization`, `--reason` |
| `requests get` | Full |  |  | `--folder`, `--organization` |
| `requests invalidate` | Full |  |  | `--folder`, `--organization` |
| `requests list` | Partial | `--filter`, `--folder`, `--organization`, `--state` | `--limit`, `--page-size`, `--sort-by` |  |
| `service-account get` | Full | `--folder`, `--organization` |  |  |
| `settings delete` | Full | `--folder`, `--organization` |  |  |
| `settings update` | Partial | `--folder`, `--organization` | `--active_key_version`, `--approval_policy`, `--enrolled_services`, `--notification_emails`, `--notification_pubsub_topic`, `--prefer_no_broad_approval_requests`, `--preferred_request_expiration_days`, `--request_scope_max_width_preference`, `--require_customer_visible_justification` | `--config-file`, `--update-mask` |

**Missing:** `settings get`

### gcloud access-context-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `authorized-orgs create` | Partial | `--policy` | `--asset_type`, `--async`, `--authorization_direction`, `--authorization_type`, `--orgs` | `--config-file` |
| `authorized-orgs delete` | Partial | `--policy` | `--async` |  |
| `authorized-orgs describe` | Full | `--policy` |  |  |
| `authorized-orgs list` | Partial | `--filter`, `--page-size`, `--policy` | `--limit`, `--sort-by` |  |
| `authorized-orgs update` | Partial | `--policy` | `--add-orgs`, `--clear-orgs`, `--remove-orgs`, `--set-orgs` | `--config-file` |
| `cloud-bindings create` | Partial | `--organization` | `--binding-file`, `--dry-run-level`, `--federated-principal`, `--group-key`, `--level`, `--service-account`, `--service-account-project-number`, `--session-length`, `--session-reauth-method` | `--config-file` |
| `cloud-bindings delete` | Partial | `--organization` | `--binding` |  |
| `cloud-bindings describe` | Partial | `--organization` | `--binding` |  |
| `cloud-bindings list` | Partial | `--filter`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `cloud-bindings update` | Partial | `--organization` | `--append`, `--binding`, `--binding-file`, `--dry-run-level`, `--level`, `--session-length`, `--session-reauth-method` | `--config-file` |
| `levels conditions list` | Partial | `--policy` | `--level` |  |
| `levels create` | Partial | `--policy` | `--async`, `--basic-level-spec`, `--combine-function`, `--custom-level-spec`, `--description`, `--title` | `--config-file` |
| `levels delete` | Partial | `--policy` | `--async` |  |
| `levels describe` | Full | `--policy` |  |  |
| `levels list` | Partial | `--filter`, `--page-size`, `--policy` | `--limit`, `--sort-by` |  |
| `levels replace-all` | Full | `--etag`, `--source-file` |  | `--policy` |
| `levels update` | Partial | `--policy` | `--basic-level-spec`, `--combine-function`, `--custom-level-spec`, `--description`, `--title` | `--config-file` |
| `lookup-configured-perimeter` | Full | `--resource` |  |  |
| `perimeters create` | Partial | `--policy` | `--access-levels`, `--async`, `--description`, `--egress-policies`, `--enable-vpc-accessible-services`, `--ingress-policies`, `--perimeter-type`, `--resources`, `--restricted-services`, `--title`, `--vpc-accessible-services`, `--vpc-allowed-services` | `--config-file` |
| `perimeters delete` | Partial | `--policy` | `--async` |  |
| `perimeters describe` | Full | `--policy` |  |  |
| `perimeters dry-run create` | Partial | `--policy` | `--access-levels`, `--async`, `--egress-policies`, `--enable-vpc-accessible-services`, `--ingress-policies`, `--perimeter-access-levels`, `--perimeter-description`, `--perimeter-egress-policies`, `--perimeter-enable-vpc-accessible-services`, `--perimeter-ingress-policies`, `--perimeter-resources`, `--perimeter-restricted-services`, `--perimeter-title`, `--perimeter-type`, `--perimeter-vpc-accessible-services`, `--perimeter-vpc-allowed-services`, `--resources`, `--restricted-services`, `--vpc-accessible-services`, `--vpc-allowed-services` | `--config-file` |
| `perimeters dry-run describe` | Full | `--policy` |  |  |
| `perimeters dry-run drop` | Partial | `--policy` | `--async` |  |
| `perimeters dry-run enforce` | Partial | `--policy` | `--async` | `--etag` |
| `perimeters list` | Partial | `--filter`, `--page-size`, `--policy` | `--limit`, `--sort-by` |  |
| `perimeters replace-all` | Full | `--etag`, `--source-file` |  | `--policy` |
| `perimeters update` | Partial | `--policy` | `--add-access-levels`, `--add-resources`, `--add-restricted-services`, `--add-vpc-allowed-services`, `--clear-access-levels`, `--clear-egress-policies`, `--clear-ingress-policies`, `--clear-resources`, `--clear-restricted-services`, `--clear-vpc-accessible-services`, `--clear-vpc-allowed-services`, `--description`, `--enable-vpc-accessible-services`, `--etag`, `--remove-access-levels`, `--remove-resources`, `--remove-restricted-services`, `--remove-vpc-allowed-services`, `--set-access-levels`, `--set-egress-policies`, `--set-ingress-policies`, `--set-resources`, `--set-restricted-services`, `--set-vpc-accessible-services`, `--title`, `--type` | `--config-file` |
| `policies add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `policies create` | Partial | `--organization` | `--async`, `--scopes`, `--title` | `--config-file` |
| `policies delete` | Full |  |  |  |
| `policies describe` | Full |  |  |  |
| `policies get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `policies list` | Partial | `--filter`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `policies remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `policies set-iam-policy` | Full |  |  |  |
| `policies update` | Partial |  | `--title` | `--config-file` |
| `supported-permissions describe` | Partial |  | `--organization` |  |
| `supported-permissions list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `supported-services describe` | Full |  |  |  |
| `supported-services list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |

**Missing:** `perimeters dry-run delete`, `perimeters dry-run enforce-all`, `perimeters dry-run list`, `perimeters dry-run update`

### gcloud active-directory

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `domains backups create` | Partial | `--domain` | `--async`, `--labels` | `--config-file` |
| `domains backups delete` | Partial | `--domain` | `--async` |  |
| `domains backups describe` | Full | `--domain` |  |  |
| `domains backups list` | Partial | `--domain`, `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `domains backups update` | Partial | `--domain` | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `domains create` | Partial |  | `--admin-name`, `--async`, `--authorized-networks`, `--enable-audit-logs`, `--labels`, `--region`, `--reserved-ip-range` | `--config-file`, `--domain-name` |
| `domains delete` | Partial |  | `--async` |  |
| `domains describe` | Full |  |  |  |
| `domains describe-ldaps-settings` | Full |  |  |  |
| `domains extend-schema` | Partial |  | `--async`, `--description`, `--ldif-file` | `--config-file` |
| `domains get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `domains list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` | `--order-by` |
| `domains reset-admin-password` | Full |  |  |  |
| `domains restore` | Partial |  | `--async`, `--backup` | `--config-file` |
| `domains set-iam-policy` | Full |  |  |  |
| `domains trusts create` | Partial |  | `--async`, `--direction`, `--handshake-secret`, `--selective-authentication`, `--target-dns-ip-addresses`, `--target-domain-name`, `--type` | `--config-file`, `--domain` |
| `domains trusts delete` | Partial |  | `--async`, `--target-domain-name` | `--config-file`, `--domain` |
| `domains update` | Partial |  | `--add-authorized-networks`, `--add-region`, `--async`, `--clear-labels`, `--enable-audit-logs`, `--remove-authorized-networks`, `--remove-labels`, `--remove-region`, `--update-labels` | `--config-file`, `--update-mask` |
| `domains update-ldaps-settings` | Partial |  | `--async`, `--certificate-password`, `--certificate-pfx-file`, `--clear-certificates` | `--config-file`, `--update-mask` |
| `operations cancel` | Full |  |  |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `peerings create` | Partial |  | `--async`, `--authorized-network`, `--domain` | `--config-file` |
| `peerings delete` | Partial |  | `--async` |  |
| `peerings describe` | Full |  |  |  |
| `peerings list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `peerings update` | Partial |  | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |

**Missing:** `domains trusts update`, `domains trusts validate-state`

### gcloud agent-identity

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `access-summaries describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `access-summaries list` | Partial | `--endpoint-mode`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `auth-providers add-iam-policy-binding` | Full | `--endpoint-mode`, `--location`, `--member`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `auth-providers authorizations add-iam-policy-binding` | Full | `--auth-provider`, `--endpoint-mode`, `--location`, `--member`, `--role` |  |  |
| `auth-providers authorizations get-iam-policy` | Full | `--auth-provider`, `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by` |  |  |
| `auth-providers authorizations remove-iam-policy-binding` | Full | `--auth-provider`, `--endpoint-mode`, `--location`, `--member`, `--role` |  |  |
| `auth-providers authorizations set-iam-policy` | Full | `--auth-provider`, `--endpoint-mode`, `--location` |  |  |
| `auth-providers authorizations test-iam-permissions` | Full | `--auth-provider`, `--endpoint-mode`, `--location`, `--permissions` |  |  |
| `auth-providers create` | Partial | `--endpoint-mode`, `--location`, `--three-legged-oauth-default-continue-uri` | `--allowed-scopes`, `--api-key`, `--blocked-scopes`, `--connector-reference-auth-provider`, `--connector-reference-auth-provider-authorization-details`, `--description`, `--labels`, `--request-id`, `--three-legged-oauth-authorization-url`, `--three-legged-oauth-client-id`, `--three-legged-oauth-client-secret`, `--three-legged-oauth-enable-pkce`, `--three-legged-oauth-token-url`, `--two-legged-oauth-client-id`, `--two-legged-oauth-client-secret`, `--two-legged-oauth-token-url`, `--workload-ids`, `--xaa-auth-provider-additional-parameters`, `--xaa-auth-provider-client-assertion-jwt-id`, `--xaa-auth-provider-client-secret`, `--xaa-auth-provider-client-secret-id`, `--xaa-auth-provider-custom-issuer`, `--xaa-auth-provider-custom-issuer-token-url`, `--xaa-auth-provider-id-token-input-jag`, `--xaa-auth-provider-id-token-input-jag-additional-claims` | `--config-file` |
| `auth-providers delete` | Partial | `--endpoint-mode`, `--location` | `--request-id` |  |
| `auth-providers describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `auth-providers disable` | Partial | `--endpoint-mode`, `--location` | `--request-id` |  |
| `auth-providers enable` | Partial | `--endpoint-mode`, `--location` | `--request-id` |  |
| `auth-providers get-iam-policy` | Partial | `--endpoint-mode`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `auth-providers list` | Partial | `--endpoint-mode`, `--filter`, `--location` | `--limit`, `--page-size`, `--show-deleted`, `--sort-by`, `--uri` |  |
| `auth-providers query` | Full | `--endpoint-mode`, `--location`, `--workload-id` |  |  |
| `auth-providers query-workloads` | Full | `--endpoint-mode`, `--location` |  |  |
| `auth-providers remove-iam-policy-binding` | Full | `--endpoint-mode`, `--location`, `--member`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `auth-providers resolve-authorization` | Full | `--client-user-id`, `--endpoint-mode`, `--location` |  |  |
| `auth-providers revoke-authorization` | Full | `--endpoint-mode`, `--location`, `--user-id` |  |  |
| `auth-providers set-iam-policy` | Full | `--endpoint-mode`, `--location` |  |  |
| `auth-providers test-iam-permissions` | Full | `--endpoint-mode`, `--location`, `--permissions` |  |  |
| `auth-providers undelete` | Partial | `--endpoint-mode`, `--location` | `--request-id` |  |
| `auth-providers update` | Partial | `--endpoint-mode`, `--location`, `--three-legged-oauth-default-continue-uri` | `--add-allowed-scopes`, `--add-blocked-scopes`, `--add-workload-ids`, `--allowed-scopes`, `--api-key`, `--blocked-scopes`, `--clear-allowed-scopes`, `--clear-auth-provider-type-params`, `--clear-blocked-scopes`, `--clear-labels`, `--clear-workload-ids`, `--clear-xaa-auth-provider-additional-parameters`, `--clear-xaa-auth-provider-id-token-input-jag`, `--connector-reference-auth-provider`, `--connector-reference-auth-provider-authorization-details`, `--description`, `--labels`, `--remove-allowed-scopes`, `--remove-blocked-scopes`, `--remove-labels`, `--remove-workload-ids`, `--remove-xaa-auth-provider-additional-parameters`, `--request-id`, `--three-legged-oauth-authorization-url`, `--three-legged-oauth-client-id`, `--three-legged-oauth-client-secret`, `--three-legged-oauth-enable-pkce`, `--three-legged-oauth-token-url`, `--two-legged-oauth-client-id`, `--two-legged-oauth-client-secret`, `--two-legged-oauth-token-url`, `--update-labels`, `--update-xaa-auth-provider-additional-parameters`, `--workload-ids`, `--xaa-auth-provider-additional-parameters`, `--xaa-auth-provider-client-assertion-jwt-id`, `--xaa-auth-provider-client-secret`, `--xaa-auth-provider-client-secret-id`, `--xaa-auth-provider-custom-issuer`, `--xaa-auth-provider-custom-issuer-token-url`, `--xaa-auth-provider-id-token-input-jag`, `--xaa-auth-provider-id-token-input-jag-additional-claims` | `--config-file`, `--update-mask` |

**Missing:** `auth-providers authorizations delete`, `auth-providers authorizations describe`, `auth-providers authorizations list`

### gcloud agent-registry

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `agents describe` | Full | `--location` |  |  |
| `agents list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `agents search` | Partial | `--location` | `--page-size`, `--page-token`, `--search-string` |  |
| `bindings create` | Partial | `--async`, `--location`, `--request-id` | `--auth-provider-binding`, `--auth-provider-binding-continue-uri`, `--auth-provider-binding-scopes`, `--description`, `--display-name`, `--source-identifier`, `--target-identifier` | `--config-file` |
| `bindings delete` | Full | `--async`, `--location`, `--request-id` |  |  |
| `bindings describe` | Full | `--location` |  |  |
| `bindings fetch-available` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--source-identifier`, `--target-identifier` |  |
| `bindings list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `bindings update` | Partial | `--async`, `--location`, `--request-id` | `--add-auth-provider-binding-scopes`, `--auth-provider-binding`, `--auth-provider-binding-continue-uri`, `--auth-provider-binding-scopes`, `--clear-auth-provider-binding`, `--clear-auth-provider-binding-scopes`, `--clear-source`, `--clear-target`, `--description`, `--display-name`, `--remove-auth-provider-binding-scopes`, `--source-identifier`, `--target-identifier` | `--config-file`, `--update-mask` |
| `endpoints describe` | Full | `--location` |  |  |
| `endpoints list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `findings describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `findings list` | Full | `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `mcp-servers describe` | Full | `--location` |  |  |
| `mcp-servers list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `mcp-servers search` | Partial | `--location` | `--page-size`, `--page-token`, `--search-string` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  |  |
| `publishers describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `publishers list` | Full | `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `services create` | Partial | `--async`, `--location`, `--request-id` | `--agent-spec-content`, `--agent-spec-type`, `--description`, `--display-name`, `--endpoint-spec-content`, `--endpoint-spec-type`, `--interfaces`, `--mcp-server-spec-content`, `--mcp-server-spec-type` | `--config-file`, `--service-id` |
| `services delete` | Full | `--async`, `--location`, `--request-id` |  |  |
| `services describe` | Full | `--location` |  |  |
| `services list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services update` | Partial | `--async`, `--location`, `--request-id` | `--add-interfaces`, `--agent-spec-content`, `--clear-interfaces`, `--description`, `--display-name`, `--endpoint-spec-content`, `--interfaces`, `--mcp-server-spec-content`, `--remove-interfaces` | `--config-file`, `--update-mask` |
| `skill-encryption-spec describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `skill-encryption-spec update` | Full | `--async`, `--endpoint-mode`, `--kms-key`, `--location` |  |  |
| `skills add-iam-policy-binding` | Full | `--condition`, `--condition-from-file`, `--location`, `--member`, `--role` |  |  |
| `skills create` | Full | `--async`, `--default-revision`, `--description`, `--display-name`, `--endpoint-mode`, `--gcs-source-generation`, `--gcs-source-uri`, `--initial-revision-name`, `--location`, `--payload`, `--publisher`, `--request-id`, `--scanning-policy`, `--target-state`, `--type` |  |  |
| `skills delete` | Full | `--async`, `--endpoint-mode`, `--location`, `--request-id` |  |  |
| `skills describe` | Full | `--endpoint-mode`, `--location` |  |  |
| `skills get-iam-policy` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by` |  | `--uri` |
| `skills list` | Full | `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `skills remove-iam-policy-binding` | Full | `--all`, `--condition`, `--condition-from-file`, `--location`, `--member`, `--role` |  |  |
| `skills revisions create` | Full | `--async`, `--endpoint-mode`, `--gcs-source-generation`, `--gcs-source-uri`, `--location`, `--payload`, `--request-id`, `--skill` |  |  |
| `skills revisions delete` | Full | `--async`, `--endpoint-mode`, `--location`, `--request-id`, `--skill` |  |  |
| `skills revisions describe` | Full | `--endpoint-mode`, `--location`, `--skill` |  |  |
| `skills revisions download` | Full | `--allow-overwrite`, `--destination`, `--location`, `--skill` |  |  |
| `skills revisions list` | Full | `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--skill`, `--sort-by`, `--uri` |  |  |
| `skills search` | Full | `--endpoint-mode`, `--filter`, `--limit`, `--location`, `--page-size`, `--query`, `--search-type`, `--sort-by` |  | `--uri` |
| `skills set-iam-policy` | Full | `--location` |  |  |
| `skills update` | Full | `--async`, `--clear-default-revision`, `--clear-initial-revision`, `--default-revision`, `--description`, `--display-name`, `--endpoint-mode`, `--initial-revision-name`, `--location`, `--publisher`, `--request-id`, `--scanning-policy`, `--target-state`, `--type` |  |  |

### gcloud ai

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `custom-jobs cancel` | Full | `--region` |  |  |
| `custom-jobs create` | Partial | `--region` | `--args`, `--command`, `--config`, `--display-name`, `--enable-dashboard-access`, `--enable-web-access`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--network`, `--persistent-resource-id`, `--python-package-uris`, `--service-account`, `--worker-pool-spec` | `--config-file` |
| `custom-jobs describe` | Full | `--region` |  |  |
| `custom-jobs list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `custom-jobs local-run` | Partial |  | `--executor-image-uri`, `--extra-dirs`, `--extra-packages`, `--gpu`, `--local-package-path`, `--output-image-uri`, `--python-module`, `--requirements`, `--script`, `--service-account-key-file` |  |
| `custom-jobs stream-logs` | Partial | `--region` | `--allow-multiline-logs`, `--polling-interval`, `--task-name` | `--timeout` |
| `endpoints create` | Partial | `--endpoint-id`, `--region` | `--description`, `--display-name`, `--encryption-kms-key-name`, `--labels`, `--network`, `--request-response-logging-rate`, `--request-response-logging-table` | `--config-file` |
| `endpoints delete` | Full | `--region` |  |  |
| `endpoints deploy-model` | Partial | `--region` | `--accelerator`, `--autoscaling-metric-specs`, `--deployed-model-id`, `--disable-container-logging`, `--display-name`, `--enable-access-logging`, `--gpu-partition-size`, `--machine-type`, `--max-replica-count`, `--min-replica-count`, `--model`, `--required-replica-count`, `--reservation-affinity`, `--service-account`, `--spot`, `--traffic-split` | `--config-file` |
| `endpoints describe` | Full | `--region` |  |  |
| `endpoints direct-predict` | Partial | `--region` | `--json-request` | `--config-file` |
| `endpoints direct-raw-predict` | Partial | `--region` | `--json-request` | `--config-file` |
| `endpoints explain` | Partial | `--region` | `--deployed-model-id`, `--json-request` | `--config-file` |
| `endpoints list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--list-model-garden-endpoints-only`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `endpoints predict` | Partial | `--region` | `--json-request` | `--config-file` |
| `endpoints raw-predict` | Partial | `--region` | `--http-headers`, `--request` | `--config-file` |
| `endpoints stream-direct-predict` | Partial | `--region` | `--json-request` | `--config-file` |
| `endpoints stream-direct-raw-predict` | Partial | `--region` | `--json-request` | `--config-file` |
| `endpoints stream-raw-predict` | Partial | `--region` | `--http-headers`, `--request` | `--config-file` |
| `endpoints undeploy-model` | Partial | `--region` | `--deployed-model-id`, `--traffic-split` | `--config-file` |
| `endpoints update` | Partial | `--region` | `--clear-labels`, `--clear-traffic-split`, `--description`, `--disable-request-response-logging`, `--display-name`, `--remove-labels`, `--request-response-logging-rate`, `--request-response-logging-table`, `--traffic-split`, `--update-labels` | `--config-file`, `--update-mask` |
| `hp-tuning-jobs cancel` | Full | `--region` |  |  |
| `hp-tuning-jobs create` | Partial | `--region` | `--algorithm`, `--config`, `--display-name`, `--enable-dashboard-access`, `--enable-web-access`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--max-trial-count`, `--network`, `--parallel-trial-count`, `--service-account` | `--config-file` |
| `hp-tuning-jobs describe` | Full | `--region` |  |  |
| `hp-tuning-jobs list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--read-mask` |
| `hp-tuning-jobs stream-logs` | Partial | `--region` | `--allow-multiline-logs`, `--polling-interval`, `--task-name` | `--timeout` |
| `index-endpoints create` | Partial | `--region` | `--description`, `--display-name`, `--enable-private-service-connect`, `--encryption-kms-key-name`, `--labels`, `--network`, `--project-allowlist`, `--public-endpoint-enabled` | `--config-file` |
| `index-endpoints delete` | Full | `--region` |  |  |
| `index-endpoints deploy-index` | Partial | `--region` | `--allowed-issuers`, `--audiences`, `--deployed-index-id`, `--deployment-group`, `--deployment-tier`, `--display-name`, `--enable-access-logging`, `--index`, `--machine-type`, `--max-replica-count`, `--min-replica-count`, `--psc-automation-configs`, `--reserved-ip-ranges` | `--config-file` |
| `index-endpoints describe` | Full | `--region` |  |  |
| `index-endpoints list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--read-mask` |
| `index-endpoints mutate-deployed-index` | Partial | `--region` | `--allowed-issuers`, `--audiences`, `--deployed-index-id`, `--deployment-group`, `--enable-access-logging`, `--machine-type`, `--max-replica-count`, `--min-replica-count`, `--reserved-ip-ranges` | `--config-file` |
| `index-endpoints undeploy-index` | Partial | `--region` | `--deployed-index-id` | `--config-file` |
| `index-endpoints update` | Partial | `--region` | `--clear-labels`, `--description`, `--display-name`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `indexes create` | Partial | `--region` | `--description`, `--display-name`, `--encryption-kms-key-name`, `--index-update-method`, `--labels`, `--metadata-file`, `--metadata-schema-uri` | `--config-file` |
| `indexes delete` | Full | `--region` |  |  |
| `indexes describe` | Full | `--region` |  |  |
| `indexes list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--read-mask` |
| `indexes remove-datapoints` | Partial | `--region` | `--datapoint-ids`, `--datapoints-from-file` | `--config-file` |
| `indexes update` | Partial | `--region` | `--clear-labels`, `--description`, `--display-name`, `--metadata-file`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `indexes upsert-datapoints` | Partial | `--region` | `--datapoints-from-file`, `--update-mask` | `--config-file` |
| `model-garden models list` | Partial | `--filter`, `--page-size` | `--can-deploy-hugging-face-models`, `--full-resource-name`, `--limit`, `--model-filter`, `--sort-by` | `--language-code`, `--list-all-versions`, `--order-by`, `--publisher`, `--region`, `--view` |
| `model-monitoring-jobs create` | Partial | `--region` | `--analysis-instance-schema`, `--anomaly-cloud-logging`, `--bigquery-uri`, `--data-format`, `--dataset`, `--display-name`, `--emails`, `--endpoint`, `--feature-attribution-thresholds`, `--feature-thresholds`, `--gcs-uris`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--log-ttl`, `--monitoring-config-from-file`, `--monitoring-frequency`, `--notification-channels`, `--predict-instance-schema`, `--prediction-sampling-rate`, `--sample-predict-request`, `--target-field`, `--training-sampling-rate` | `--config-file` |
| `model-monitoring-jobs delete` | Full | `--region` |  |  |
| `model-monitoring-jobs describe` | Full | `--region` |  |  |
| `model-monitoring-jobs list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--read-mask` |
| `model-monitoring-jobs pause` | Full | `--region` |  |  |
| `model-monitoring-jobs resume` | Full | `--region` |  |  |
| `model-monitoring-jobs update` | Partial | `--region` | `--analysis-instance-schema`, `--anomaly-cloud-logging`, `--clear-labels`, `--display-name`, `--emails`, `--feature-attribution-thresholds`, `--feature-thresholds`, `--log-ttl`, `--monitoring-config-from-file`, `--monitoring-frequency`, `--notification-channels`, `--prediction-sampling-rate`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `models copy` | Partial | `--region` | `--destination-model-id`, `--destination-parent-model`, `--kms-key-name`, `--source-model` | `--config-file` |
| `models delete` | Full | `--region` |  |  |
| `models delete-version` | Full | `--region` |  | `--version` |
| `models describe` | Full | `--region` |  |  |
| `models list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `models list-version` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `models upload` | Partial | `--region` | `--artifact-uri`, `--container-args`, `--container-command`, `--container-deployment-timeout-seconds`, `--container-env-vars`, `--container-grpc-ports`, `--container-health-probe-exec`, `--container-health-probe-period-seconds`, `--container-health-probe-timeout-seconds`, `--container-health-route`, `--container-image-uri`, `--container-ports`, `--container-predict-route`, `--container-shared-memory-size-mb`, `--container-startup-probe-exec`, `--container-startup-probe-period-seconds`, `--container-startup-probe-timeout-seconds`, `--description`, `--display-name`, `--explanation-metadata-file`, `--explanation-method`, `--explanation-path-count`, `--explanation-step-count`, `--labels`, `--model-id`, `--parent-model`, `--smooth-grad-noise-sigma`, `--smooth-grad-noise-sigma-by-feature`, `--smooth-grad-noisy-sample-count`, `--version-aliases`, `--version-description` | `--config-file` |
| `operations describe` | Partial | `--region` | `--index`, `--index-endpoint` |  |
| `persistent-resources create` | Partial | `--persistent-resource-id`, `--region` | `--config`, `--display-name`, `--enable-custom-service-account`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--network`, `--resource-pool-spec` | `--config-file` |
| `persistent-resources delete` | Full | `--region` |  |  |
| `persistent-resources describe` | Full | `--region` |  |  |
| `persistent-resources list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `persistent-resources reboot` | Full | `--region` |  |  |
| `semantic-governance-policies create` | Partial | `--agent-response-denial-message`, `--ignore-conflicts` | `--agent`, `--async`, `--description`, `--display-name`, `--location`, `--mcp-tools`, `--natural-language-constraint` | `--config-file`, `--policy-id`, `--region` |
| `semantic-governance-policies delete` | Partial |  | `--async`, `--etag`, `--location` | `--region` |
| `semantic-governance-policies describe` | Partial |  | `--location` | `--region` |
| `semantic-governance-policies list` | Partial | `--filter`, `--page-size` | `--limit`, `--location`, `--sort-by` | `--region` |
| `semantic-governance-policies update` | Partial | `--agent-response-denial-message`, `--ignore-conflicts` | `--agent`, `--async`, `--description`, `--display-name`, `--etag`, `--location`, `--mcp-tools`, `--natural-language-constraint` | `--config-file`, `--region`, `--update-mask` |
| `semantic-governance-policy-engine deprovision` | Partial |  | `--async`, `--location` | `--region` |
| `tensorboards create` | Partial | `--region` | `--description`, `--display-name`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels` | `--config-file` |
| `tensorboards delete` | Full | `--region` |  |  |
| `tensorboards describe` | Full | `--region` |  |  |
| `tensorboards list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `tensorboards update` | Partial | `--region` | `--clear-labels`, `--description`, `--display-name`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `tuning-jobs cancel` | Full | `--region` |  |  |
| `tuning-jobs create` | Partial | `--region` | `--adapter-size`, `--description`, `--epoch-count`, `--export-last-checkpoint-only`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--learning-rate-multiplier`, `--service-account`, `--source-model`, `--training-dataset-uri`, `--tuned-model-display-name`, `--validation-dataset-uri` | `--config-file` |
| `tuning-jobs describe` | Full | `--region` |  |  |
| `tuning-jobs list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |

**Missing:** `model-garden models deploy`, `model-garden models list-deployment-config`, `semantic-governance-policy-engine describe`, `semantic-governance-policy-engine update`

### gcloud ai-platform

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `jobs cancel` | Full |  |  |  |
| `jobs describe` | Partial |  | `--summarize` |  |
| `jobs list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `jobs stream-logs` | Partial |  | `--allow-multiline-logs`, `--polling-interval`, `--task-name` | `--poll-interval`, `--timeout` |
| `jobs update` | Partial |  | `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `local predict` | Partial | `--framework`, `--json-instances`, `--model-dir`, `--signature-name`, `--text-instances` | `--json-request` |  |
| `local train` | Partial | `--distributed`, `--job-dir`, `--module-name`, `--package-path` | `--evaluator-count`, `--parameter-server-count`, `--start-port`, `--worker-count` |  |
| `models add-iam-policy-binding` | Partial | `--member`, `--role` | `--region` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `models create` | Partial |  | `--description`, `--enable-logging`, `--labels`, `--region`, `--regions` | `--config-file` |
| `models delete` | Partial |  | `--region` |  |
| `models describe` | Partial |  | `--region` |  |
| `models get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` |  |
| `models list` | Partial | `--filter`, `--page-size` | `--limit`, `--region`, `--sort-by`, `--uri` |  |
| `models remove-iam-policy-binding` | Partial | `--member`, `--role` | `--region` | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `models set-iam-policy` | Partial |  | `--region` |  |
| `models update` | Partial |  | `--clear-labels`, `--description`, `--region`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `operations cancel` | Partial |  | `--region` |  |
| `operations describe` | Partial |  | `--region` |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--region`, `--sort-by`, `--uri` |  |
| `operations wait` | Partial |  | `--region` | `--poll-interval`, `--timeout` |
| `predict` | Partial | `--json-request`, `--model` | `--json-instances`, `--region`, `--signature-name`, `--text-instances` | `--version` |
| `versions create` | Partial | `--model` | `--accelerator`, `--async`, `--config`, `--description`, `--framework`, `--labels`, `--machine-type`, `--max-nodes`, `--metric-targets`, `--min-nodes`, `--origin`, `--python-version`, `--region`, `--runtime-version`, `--staging-bucket` | `--config-file` |
| `versions delete` | Partial | `--model` | `--region` |  |
| `versions describe` | Partial | `--model` | `--region` |  |
| `versions list` | Partial | `--filter`, `--model`, `--page-size` | `--limit`, `--region`, `--sort-by`, `--uri` |  |
| `versions set-default` | Partial | `--model` | `--region` |  |
| `versions update` | Partial | `--model` | `--clear-labels`, `--config`, `--description`, `--region`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |

**Missing:** `jobs submit prediction`, `jobs submit training`

### gcloud alloydb

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backups create` | Partial | `--async`, `--region` | `--cluster`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--tags` | `--config-file` |
| `backups delete` | Full | `--async`, `--region` |  |  |
| `backups describe` | Full | `--region` |  |  |
| `backups list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters create` | Partial | `--async`, `--region` | `--allocated-ip-range-name`, `--automated-backup-days-of-week`, `--automated-backup-encryption-key`, `--automated-backup-encryption-key-keyring`, `--automated-backup-encryption-key-location`, `--automated-backup-encryption-key-project`, `--automated-backup-retention-count`, `--automated-backup-retention-period`, `--automated-backup-start-times`, `--automated-backup-window`, `--backupdr-backup-plan`, `--continuous-backup-encryption-key`, `--continuous-backup-encryption-key-keyring`, `--continuous-backup-encryption-key-location`, `--continuous-backup-encryption-key-project`, `--continuous-backup-recovery-window-days`, `--database-version`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--disable-automated-backup`, `--enable-continuous-backup`, `--enable-dataplex-integration`, `--enable-private-service-connect`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--maintenance-window-day`, `--maintenance-window-hour`, `--network`, `--password`, `--subscription-type`, `--tags` | `--config-file` |
| `clusters create-secondary` | Partial | `--async`, `--region` | `--allocated-ip-range-name`, `--automated-backup-days-of-week`, `--automated-backup-encryption-key`, `--automated-backup-encryption-key-keyring`, `--automated-backup-encryption-key-location`, `--automated-backup-encryption-key-project`, `--automated-backup-retention-count`, `--automated-backup-retention-period`, `--automated-backup-start-times`, `--automated-backup-window`, `--continuous-backup-encryption-key`, `--continuous-backup-encryption-key-keyring`, `--continuous-backup-encryption-key-location`, `--continuous-backup-encryption-key-project`, `--continuous-backup-recovery-window-days`, `--enable-automated-backup`, `--enable-continuous-backup`, `--enable-dataplex-integration`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--primary-cluster`, `--tags` | `--config-file` |
| `clusters delete` | Partial | `--async`, `--region` | `--force` |  |
| `clusters describe` | Full | `--region` |  |  |
| `clusters export` | Partial | `--async`, `--region` | `--clean-target-objects`, `--csv`, `--database`, `--escape-character`, `--field-delimiter`, `--gcs-uri`, `--if-exist-target-objects`, `--quote-character`, `--schema-only`, `--select-query`, `--sql`, `--tables` | `--config-file` |
| `clusters import` | Partial | `--async`, `--region` | `--columns`, `--csv`, `--database`, `--escape-character`, `--field-delimiter`, `--gcs-uri`, `--quote-character`, `--sql`, `--table`, `--user` | `--config-file` |
| `clusters list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters migrate-cloud-sql` | Partial | `--async`, `--region` | `--allocated-ip-range-name`, `--automated-backup-days-of-week`, `--automated-backup-encryption-key`, `--automated-backup-encryption-key-keyring`, `--automated-backup-encryption-key-location`, `--automated-backup-encryption-key-project`, `--automated-backup-retention-count`, `--automated-backup-retention-period`, `--automated-backup-start-times`, `--automated-backup-window`, `--cloud-sql-backup-id`, `--cloud-sql-instance-id`, `--cloud-sql-project-id`, `--continuous-backup-encryption-key`, `--continuous-backup-encryption-key-keyring`, `--continuous-backup-encryption-key-location`, `--continuous-backup-encryption-key-project`, `--continuous-backup-recovery-window-days`, `--database-version`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--disable-automated-backup`, `--enable-continuous-backup`, `--enable-dataplex-integration`, `--enable-private-service-connect`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--maintenance-window-day`, `--maintenance-window-hour`, `--network`, `--password`, `--subscription-type`, `--tags` | `--config-file` |
| `clusters promote` | Full | `--async`, `--region` |  |  |
| `clusters restore` | Partial | `--async`, `--backupdr-backup`, `--backupdr-data-source`, `--region` | `--allocated-ip-range-name`, `--backup`, `--enable-dataplex-integration`, `--enable-private-service-connect`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--network`, `--point-in-time`, `--source-cluster`, `--tags` | `--config-file` |
| `clusters switchover` | Full | `--async`, `--region` |  |  |
| `clusters update` | Partial | `--async`, `--region` | `--automated-backup-days-of-week`, `--automated-backup-encryption-key`, `--automated-backup-encryption-key-keyring`, `--automated-backup-encryption-key-location`, `--automated-backup-encryption-key-project`, `--automated-backup-retention-count`, `--automated-backup-retention-period`, `--automated-backup-start-times`, `--automated-backup-window`, `--clear-automated-backup`, `--clear-continuous-backup-encryption-key`, `--continuous-backup-encryption-key`, `--continuous-backup-encryption-key-keyring`, `--continuous-backup-encryption-key-location`, `--continuous-backup-encryption-key-project`, `--continuous-backup-recovery-window-days`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--disable-automated-backup`, `--enable-continuous-backup`, `--enable-dataplex-integration`, `--maintenance-version`, `--maintenance-window-any`, `--maintenance-window-day`, `--maintenance-window-hour`, `--remove-deny-maintenance-period`, `--subscription-type` | `--config-file`, `--update-mask` |
| `clusters upgrade` | Full | `--async`, `--region` |  | `--config-file` |
| `instances create` | Partial | `--async`, `--cluster`, `--labels`, `--region` | `--allocated-ip-range-override`, `--allowed-psc-projects`, `--assign-inbound-public-ip`, `--authorized-external-networks`, `--autoscaler-cool-down-period-seconds`, `--autoscaler-max-node-count`, `--autoscaler-schedule-cron-exp`, `--autoscaler-schedule-description`, `--autoscaler-schedule-duration-seconds`, `--autoscaler-schedule-min-node-count`, `--autoscaler-schedule-time-zone`, `--autoscaler-set-schedule`, `--autoscaler-target-connections-count`, `--autoscaler-target-cpu-usage`, `--availability-type`, `--connection-pooling-client-connection-idle-timeout`, `--connection-pooling-ignore-startup-parameters`, `--connection-pooling-max-client-connections`, `--connection-pooling-max-pool-size`, `--connection-pooling-max-prepared-statements`, `--connection-pooling-min-pool-size`, `--connection-pooling-pool-mode`, `--connection-pooling-query-wait-timeout`, `--connection-pooling-server-idle-timeout`, `--connection-pooling-server-lifetime`, `--connection-pooling-stats-users`, `--cpu-count`, `--database-flags`, `--enable-autoscaler`, `--enable-connection-pooling`, `--enable-psc-auto-connection-policy`, `--enable-psc-auto-dns`, `--insights-config-query-plans-per-minute`, `--insights-config-query-string-length`, `--insights-config-record-application-tags`, `--insights-config-record-client-address`, `--instance-type`, `--machine-type`, `--observability-config-enabled`, `--observability-config-max-query-string-length`, `--observability-config-preserve-comments`, `--observability-config-query-plans-per-minute`, `--observability-config-record-application-tags`, `--observability-config-track-active-queries`, `--observability-config-track-wait-events`, `--outbound-public-ip`, `--psc-auto-connections`, `--psc-network-attachment-uri`, `--read-pool-node-count`, `--require-connectors`, `--ssl-mode` | `--config-file` |
| `instances create-secondary` | Partial | `--async`, `--cluster`, `--labels`, `--region` | `--allocated-ip-range-override`, `--allowed-psc-projects`, `--assign-inbound-public-ip`, `--authorized-external-networks`, `--availability-type`, `--connection-pooling-client-connection-idle-timeout`, `--connection-pooling-ignore-startup-parameters`, `--connection-pooling-max-client-connections`, `--connection-pooling-max-pool-size`, `--connection-pooling-max-prepared-statements`, `--connection-pooling-min-pool-size`, `--connection-pooling-pool-mode`, `--connection-pooling-query-wait-timeout`, `--connection-pooling-server-idle-timeout`, `--connection-pooling-server-lifetime`, `--connection-pooling-stats-users`, `--database-flags`, `--enable-connection-pooling`, `--enable-psc-auto-connection-policy`, `--enable-psc-auto-dns`, `--outbound-public-ip`, `--psc-auto-connections`, `--psc-network-attachment-uri`, `--require-connectors`, `--ssl-mode` | `--config-file` |
| `instances delete` | Full | `--async`, `--cluster`, `--region` |  |  |
| `instances describe` | Partial | `--cluster`, `--region` | `--view` |  |
| `instances failover` | Full | `--async`, `--cluster`, `--region` |  |  |
| `instances inject-fault` | Partial | `--async`, `--cluster`, `--region` | `--fault-type` | `--config-file` |
| `instances list` | Partial | `--cluster`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances restart` | Partial | `--async`, `--cluster`, `--region` | `--node-ids` |  |
| `instances update` | Partial | `--async`, `--clear-labels`, `--cluster`, `--region`, `--remove-labels`, `--update-labels` | `--activation-policy`, `--allowed-psc-projects`, `--assign-inbound-public-ip`, `--authorized-external-networks`, `--autoscaler-cool-down-period-seconds`, `--autoscaler-delete-schedule`, `--autoscaler-disable-schedule`, `--autoscaler-enable-schedule`, `--autoscaler-max-node-count`, `--autoscaler-schedule-cron-exp`, `--autoscaler-schedule-description`, `--autoscaler-schedule-duration-seconds`, `--autoscaler-schedule-min-node-count`, `--autoscaler-schedule-time-zone`, `--autoscaler-set-schedule`, `--autoscaler-target-connections-count`, `--autoscaler-target-cpu-usage`, `--availability-type`, `--clear-psc-auto-connections`, `--clear-psc-network-attachment-uri`, `--connection-pooling-client-connection-idle-timeout`, `--connection-pooling-ignore-startup-parameters`, `--connection-pooling-max-client-connections`, `--connection-pooling-max-pool-size`, `--connection-pooling-max-prepared-statements`, `--connection-pooling-min-pool-size`, `--connection-pooling-pool-mode`, `--connection-pooling-query-wait-timeout`, `--connection-pooling-server-idle-timeout`, `--connection-pooling-server-lifetime`, `--connection-pooling-stats-users`, `--cpu-count`, `--database-flags`, `--enable-autoscaler`, `--enable-connection-pooling`, `--enable-psc-auto-connection-policy`, `--enable-psc-auto-dns`, `--insights-config-query-plans-per-minute`, `--insights-config-query-string-length`, `--insights-config-record-application-tags`, `--insights-config-record-client-address`, `--machine-type`, `--observability-config-enabled`, `--observability-config-max-query-string-length`, `--observability-config-preserve-comments`, `--observability-config-query-plans-per-minute`, `--observability-config-record-application-tags`, `--observability-config-track-active-queries`, `--observability-config-track-wait-events`, `--outbound-public-ip`, `--psc-auto-connections`, `--psc-network-attachment-uri`, `--read-pool-node-count`, `--require-connectors`, `--ssl-mode` | `--config-file`, `--update-mask` |
| `operations cancel` | Full | `--region` |  |  |
| `operations delete` | Full | `--region` |  |  |
| `operations describe` | Full | `--region` |  |  |
| `operations list` | Partial | `--filter`, `--region` | `--cluster`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `users create` | Partial | `--cluster`, `--region` | `--db-roles`, `--keep-extra-roles`, `--password`, `--superuser`, `--type` | `--config-file` |
| `users delete` | Full | `--cluster`, `--region` |  |  |
| `users list` | Partial | `--cluster`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

**Missing:** `users set-password`, `users set-roles`, `users set-superuser`

### gcloud anthos

**Stub:** `auth login`, `create-login-config`

**Missing:** `config controller create`, `config controller delete`, `config controller describe`, `config controller get-config-connector-identity`, `config controller get-credentials`, `config controller list`, `config operations describe`, `config operations list`

### gcloud api-gateway

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `api-configs create` | Partial | `--api`, `--async` | `--backend-auth-service-account`, `--display-name`, `--grpc-files`, `--labels`, `--openapi-spec` | `--config-file`, `--location` |
| `api-configs delete` | Full | `--api`, `--async` |  | `--location` |
| `api-configs describe` | Partial | `--api` | `--view` | `--location` |
| `api-configs list` | Partial | `--api`, `--filter` | `--limit`, `--page-size`, `--sort-by` | `--location` |
| `api-configs update` | Partial | `--api`, `--async` | `--clear-labels`, `--display-name`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `apis create` | Partial | `--async` | `--display-name`, `--labels`, `--managed-service` | `--config-file`, `--location` |
| `apis delete` | Full | `--async` |  | `--location` |
| `apis describe` | Full |  |  | `--location` |
| `apis list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` | `--location` |
| `apis update` | Partial | `--async` | `--clear-labels`, `--display-name`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `gateways create` | Partial | `--async`, `--enable-streaming`, `--location` | `--api`, `--api-config`, `--display-name`, `--labels` | `--config-file` |
| `gateways delete` | Full | `--async`, `--location` |  |  |
| `gateways describe` | Full | `--location` |  |  |
| `gateways list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `gateways update` | Partial | `--async`, `--location` | `--api`, `--api-config`, `--clear-labels`, `--display-name`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `operations cancel` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size` |  |
| `operations wait` | Full | `--location` |  |  |

**Missing:** `apis add-iam-policy-binding`, `apis get-iam-policy`, `apis remove-iam-policy-binding`, `gateways add-iam-policy-binding`, `gateways get-iam-policy`, `gateways remove-iam-policy-binding`

### gcloud apigee

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `apis delete` | Full | `--organization` |  |  |
| `apis describe` | Partial | `--organization` | `--verbose` |  |
| `apis import` | Full | `--from-bundle`, `--from-template`, `--organization` |  | `--space` |
| `apis list` | Partial | `--filter`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `applications describe` | Full | `--organization` |  |  |
| `applications list` | Partial | `--filter`, `--organization`, `--page-size` | `--developer`, `--limit`, `--sort-by`, `--uri` |  |
| `deployments list` | Partial | `--filter`, `--organization` | `--api`, `--environment`, `--limit`, `--page-size`, `--revision`, `--sort-by`, `--uri` |  |
| `developers describe` | Full | `--organization` |  |  |
| `developers list` | Partial | `--filter`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `organizations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `products create` | Partial | `--organization` | `--all-environments`, `--all-proxies`, `--apis`, `--attributes`, `--description`, `--display-name`, `--environments`, `--internal-access`, `--manual-approval`, `--oauth-scopes`, `--private-access`, `--public-access`, `--quota`, `--quota-interval`, `--quota-unit`, `--resources` | `--config-file` |
| `products delete` | Full | `--organization` |  |  |
| `products describe` | Full | `--organization` |  |  |
| `products list` | Partial | `--filter`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `products update` | Partial | `--organization` | `--add-api`, `--add-attribute`, `--add-environment`, `--add-oauth-scope`, `--add-resource`, `--all-apis`, `--all-environments`, `--all-resources`, `--automatic-approval`, `--clear-attributes`, `--clear-description`, `--clear-oauth-scopes`, `--clear-quota`, `--description`, `--display-name`, `--internal-access`, `--manual-approval`, `--private-access`, `--public-access`, `--quota`, `--quota-interval`, `--quota-unit`, `--remove-api`, `--remove-attribute`, `--remove-environment`, `--remove-oauth-scope`, `--remove-resource` | `--config-file` |

**Missing:** `apis deploy`, `apis undeploy`, `deployments describe`, `environments list`

### gcloud apihub

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `addons describe` | Full | `--location` |  |  |
| `addons list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `addons manage-config` | Partial | `--location` | `--all-data-addon-config-enabled`, `--async`, `--gateway-plugin-addon-config-configs` | `--config-file` |
| `api-hub-instances create` | Partial | `--config-cmek-key-name`, `--config-disable-search`, `--config-encryption-type`, `--config-vertex-location`, `--description`, `--labels`, `--location` | `--async` |  |
| `api-hub-instances delete` | Partial | `--location` | `--async` |  |
| `api-hub-instances describe` | Full | `--location` |  |  |
| `api-hub-instances lookup` | Full | `--location` |  |  |
| `apis delete` | Partial | `--location` | `--force` |  |
| `apis describe` | Full | `--location` |  |  |
| `apis list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `attributes delete` | Full | `--location` |  |  |
| `attributes describe` | Full | `--location` |  |  |
| `attributes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `curations delete` | Full | `--location` |  |  |
| `curations describe` | Full | `--location` |  |  |
| `curations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `dependencies delete` | Full | `--location` |  |  |
| `dependencies describe` | Full | `--location` |  |  |
| `dependencies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `deployments delete` | Full | `--location` |  |  |
| `deployments describe` | Full | `--location` |  |  |
| `deployments list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `discovered-api-observations describe` | Full | `--location` |  |  |
| `discovered-api-observations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `external-apis delete` | Full | `--location` |  |  |
| `external-apis describe` | Full | `--location` |  |  |
| `external-apis list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `host-project-registrations create` | Partial | `--location` | `--gcp-project` | `--config-file` |
| `host-project-registrations describe` | Full | `--location` |  |  |
| `host-project-registrations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `locations configure-and-deploy-server` | Partial | `--apigee-x-environment`, `--apigee-x-proxy`, `--apigee-x-proxy-description`, `--apigee-x-proxy-display-name`, `--apigee-x-target-project`, `--mcp-tools`, `--mcp-tools-from-file` | `--async` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `plugins create` | Partial | `--location` | `--actions-config`, `--auth-config-template-supported-types`, `--config-template-additional`, `--description`, `--display-name`, `--documentation-external-uri`, `--enum-values`, `--gateway-type`, `--hosting-service-uri`, `--json-values`, `--plugin-category`, `--string-values`, `--uri-values` | `--config-file` |
| `plugins delete` | Partial | `--location` | `--async` |  |
| `plugins describe` | Full | `--location` |  |  |
| `plugins disable` | Full | `--location` |  |  |
| `plugins enable` | Full | `--location` |  |  |
| `plugins instances create` | Partial | `--location`, `--plugin` | `--actions`, `--additional-config`, `--api-key-config-http-element-location`, `--api-key-config-name`, `--api-key-config-secret-version`, `--async`, `--auth-config-type`, `--display-name`, `--oauth2-client-credentials-config-id`, `--oauth2-client-credentials-config-secret-version`, `--source-environments-config`, `--source-project-id`, `--user-password-config-secret-version`, `--user-password-config-username` | `--config-file` |
| `plugins instances delete` | Partial | `--location`, `--plugin` | `--async` |  |
| `plugins instances describe` | Full | `--location`, `--plugin` |  |  |
| `plugins instances list` | Partial | `--filter`, `--location`, `--page-size`, `--plugin` | `--limit`, `--sort-by`, `--uri` |  |
| `plugins instances update` | Partial | `--location`, `--plugin` | `--actions`, `--add-actions`, `--additional-config`, `--api-key-config-http-element-location`, `--api-key-config-name`, `--api-key-config-secret-version`, `--auth-config-type`, `--clear-actions`, `--clear-additional-config`, `--clear-auth-config`, `--clear-source-environments-config`, `--display-name`, `--oauth2-client-credentials-config-id`, `--oauth2-client-credentials-config-secret-version`, `--remove-actions`, `--remove-additional-config`, `--remove-source-environments-config`, `--source-environments-config`, `--source-project-id`, `--update-additional-config`, `--update-source-environments-config`, `--user-password-config-secret-version`, `--user-password-config-username` | `--config-file`, `--update-mask` |
| `plugins list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `runtime-project-attachments create` | Partial | `--location` | `--runtime-project` | `--config-file` |
| `runtime-project-attachments delete` | Full | `--location` |  |  |
| `runtime-project-attachments describe` | Full | `--location` |  |  |
| `runtime-project-attachments list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `runtime-project-attachments lookup` | Partial | `--location` | `--service-project` | `--runtime-project` |

**Missing:** `apis create`, `apis update`, `apis versions create`, `apis versions delete`, `apis versions describe`, `apis versions list`, `apis versions operations create`, `apis versions operations delete`, `apis versions operations describe`, `apis versions operations list`, `apis versions operations update`, `apis versions specs create`, `apis versions specs delete`, `apis versions specs describe`, `apis versions specs get-contents`, `apis versions specs lint`, `apis versions specs list`, `apis versions specs update`, `apis versions update`, `attributes create`, `attributes update`, `curations create`, `curations update`, `dependencies create`, `dependencies update`, `deployments create`, `deployments update`, `discovered-api-observations discovered-api-operations describe`, `discovered-api-observations discovered-api-operations list`, `external-apis create`, `external-apis update`, `operations wait`, `plugins instances manage-source-data`

### gcloud app

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `domain-mappings create` | Full | `--certificate-id`, `--certificate-management` |  | `--async` |
| `domain-mappings delete` | Full |  |  | `--async` |
| `domain-mappings describe` | Full |  |  | `--async` |
| `domain-mappings list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--async` |
| `domain-mappings update` | Full | `--certificate-id`, `--certificate-management`, `--no-certificate-id` |  | `--async` |
| `firewall-rules create` | Full | `--action`, `--description`, `--source-range` |  |  |
| `firewall-rules delete` | Full |  |  |  |
| `firewall-rules describe` | Full |  |  |  |
| `firewall-rules list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--matching-address` |
| `firewall-rules test-ip` | Full |  |  |  |
| `firewall-rules update` | Full | `--action`, `--description`, `--source-range` |  |  |
| `instances delete` | Full | `--service` |  | `--async`, `--version` |
| `instances describe` | Full | `--service` |  | `--version` |
| `instances disable-debug` | Full | `--service` |  | `--async`, `--version` |
| `instances enable-debug` | Full | `--service` |  | `--async`, `--version` |
| `instances list` | Partial | `--filter`, `--service` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--version` |
| `logs read` | Full | `--level`, `--limit`, `--logs`, `--service` |  | `--version` |
| `logs tail` | Full | `--level`, `--logs`, `--service` |  | `--limit`, `--version` |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--pending` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations wait` | Full |  |  |  |
| `regions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `runtimes list` | Partial | `--environment`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services browse` | Full | `--launch-browser` |  | `--version` |
| `services delete` | Full |  |  | `--async`, `--version` |
| `services describe` | Full |  |  |  |
| `services list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services set-traffic` | Full | `--migrate`, `--split-by`, `--splits` |  | `--async` |
| `services update` | Full | `--ingress` |  | `--async` |
| `ssl-certificates create` | Full | `--certificate`, `--display-name`, `--private-key` |  |  |
| `ssl-certificates delete` | Full |  |  |  |
| `ssl-certificates describe` | Full |  |  |  |
| `ssl-certificates list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `ssl-certificates update` | Full | `--certificate`, `--display-name`, `--private-key` |  |  |
| `versions browse` | Full | `--launch-browser`, `--service` |  |  |
| `versions delete` | Full | `--service` |  | `--async` |
| `versions describe` | Full | `--service` |  |  |
| `versions list` | Partial | `--filter`, `--hide-no-traffic`, `--service` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `versions migrate` | Full | `--service` |  | `--async` |
| `versions start` | Full | `--service` |  | `--async` |
| `versions stop` | Full | `--service` |  | `--async` |

**Stub:** `browse`, `create`, `deploy`, `describe`, `open-console`, `update`

**Missing:** `instances scp`, `instances ssh`

### gcloud app-lifecycle-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `releases create` | Full | `--blueprint-package`, `--input-variable-defaults`, `--labels`, `--location`, `--unit-kind`, `--upgradeable-from-releases` |  |  |
| `releases delete` | Full | `--location` |  |  |
| `releases describe` | Full | `--location` |  |  |
| `releases list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `releases update` | Full | `--add-input-variable-defaults`, `--add-upgradeable-from-releases`, `--clear-input-variable-defaults`, `--clear-labels`, `--clear-upgradeable-from-releases`, `--input-variable-defaults`, `--labels`, `--location`, `--remove-input-variable-defaults`, `--remove-labels`, `--remove-upgradeable-from-releases`, `--update-labels`, `--upgradeable-from-releases` |  |  |
| `rollout-kinds create` | Full | `--error-budget-allowed-count`, `--error-budget-allowed-percentage`, `--labels`, `--location`, `--rollout-orchestration-strategy`, `--unit-filter`, `--unit-kind`, `--update-unit-kind-strategy` |  |  |
| `rollout-kinds delete` | Full | `--location` |  |  |
| `rollout-kinds describe` | Full | `--location` |  |  |
| `rollout-kinds list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `rollout-kinds update` | Full | `--clear-error-budget`, `--clear-labels`, `--error-budget-allowed-count`, `--error-budget-allowed-percentage`, `--labels`, `--location`, `--remove-labels`, `--rollout-orchestration-strategy`, `--unit-filter`, `--update-labels`, `--update-unit-kind-strategy` |  |  |
| `rollouts create` | Full | `--control-action`, `--labels`, `--location`, `--release`, `--retry-failed-operations`, `--rollout-kind`, `--rollout-orchestration-strategy`, `--unit-filter` |  | `--no-retry-failed-operations` |
| `rollouts delete` | Full | `--location` |  |  |
| `rollouts describe` | Full | `--location` |  |  |
| `rollouts list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `rollouts update` | Full | `--clear-control`, `--clear-labels`, `--control-action`, `--labels`, `--location`, `--remove-labels`, `--retry-failed-operations`, `--rollout-orchestration-strategy`, `--unit-filter`, `--update-labels` |  | `--no-retry-failed-operations` |
| `saas create` | Full | `--application-template`, `--application-template-revision`, `--labels`, `--location`, `--locations` |  |  |
| `saas delete` | Full | `--location` |  |  |
| `saas describe` | Full | `--location` |  |  |
| `saas list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `saas update` | Full | `--add-locations`, `--application-template`, `--application-template-revision`, `--clear-application-template`, `--clear-labels`, `--clear-locations`, `--labels`, `--location`, `--locations`, `--remove-labels`, `--remove-locations`, `--update-labels` |  |  |
| `tenants create` | Full | `--consumer-resource`, `--labels`, `--location`, `--saas` |  |  |
| `tenants delete` | Full | `--location` |  |  |
| `tenants describe` | Full | `--location` |  |  |
| `tenants list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `tenants update` | Full | `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--update-labels` |  |  |
| `unit-kinds create` | Full | `--app-params-group`, `--application-template-component`, `--application-template-component-revision`, `--composite-ref-application-template`, `--composite-ref-revision`, `--default-release`, `--dependencies`, `--input-variable-mappings`, `--labels`, `--location`, `--output-variable-mappings`, `--saas`, `--scope-type` |  |  |
| `unit-kinds delete` | Full | `--location` |  |  |
| `unit-kinds describe` | Full | `--location` |  |  |
| `unit-kinds list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `unit-kinds update` | Full | `--add-dependencies`, `--add-input-variable-mappings`, `--add-output-variable-mappings`, `--app-params-group`, `--application-template-component`, `--application-template-component-revision`, `--clear-app-params`, `--clear-application-template-component`, `--clear-default-release`, `--clear-dependencies`, `--clear-input-variable-mappings`, `--clear-labels`, `--clear-output-variable-mappings`, `--composite-ref-application-template`, `--composite-ref-revision`, `--default-release`, `--dependencies`, `--input-variable-mappings`, `--labels`, `--location`, `--output-variable-mappings`, `--remove-dependencies`, `--remove-input-variable-mappings`, `--remove-labels`, `--remove-output-variable-mappings`, `--saas`, `--scope-type`, `--update-labels` |  |  |
| `unit-operations create` | Full | `--cancel`, `--deprovision`, `--labels`, `--location`, `--parent-unit-operation`, `--provision`, `--provision-input-variables`, `--provision-release`, `--rollout`, `--schedule-start-time`, `--unit`, `--upgrade`, `--upgrade-input-variables`, `--upgrade-release` |  |  |
| `unit-operations delete` | Full | `--location` |  |  |
| `unit-operations describe` | Full | `--location` |  |  |
| `unit-operations list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `unit-operations update` | Full | `--add-provision-input-variables`, `--add-upgrade-input-variables`, `--cancel`, `--clear-labels`, `--clear-parent-unit-operation`, `--clear-provision-input-variables`, `--clear-provision-release`, `--clear-rollout`, `--clear-upgrade-input-variables`, `--clear-upgrade-release`, `--deprovision`, `--labels`, `--location`, `--parent-unit-operation`, `--provision`, `--provision-input-variables`, `--provision-release`, `--remove-labels`, `--remove-provision-input-variables`, `--remove-upgrade-input-variables`, `--rollout`, `--schedule-start-time`, `--update-labels`, `--upgrade`, `--upgrade-input-variables`, `--upgrade-release` |  |  |
| `units create` | Full | `--application`, `--labels`, `--location`, `--maintenance-pinned-until-time`, `--management-mode`, `--tenant`, `--unit-kind` |  |  |
| `units delete` | Full | `--location` |  |  |
| `units describe` | Full | `--location` |  |  |
| `units list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `units update` | Full | `--application`, `--clear-application`, `--clear-labels`, `--clear-tenant`, `--clear-unit-kind`, `--labels`, `--location`, `--maintenance-pinned-until-time`, `--remove-labels`, `--tenant`, `--unit-kind`, `--update-labels` |  |  |

### gcloud app-topology

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `domains describe` | Full | `--location` |  |  |
| `domains list` | Full | `--filter`, `--limit`, `--location`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `domains schema describe` | Full | `--location` |  |  |
| `locations describe` | Full |  |  |  |
| `locations list` | Full | `--filter`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `resources-graph generate` | Full | `--domains`, `--location`, `--pattern`, `--pattern-file` |  |  |

### gcloud apphub

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `applications create` | Partial | `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--display-name`, `--environment-type`, `--operator-owners`, `--scope-type` | `--config-file` |
| `applications delete` | Full | `--async`, `--location` |  |  |
| `applications describe` | Full | `--location` |  |  |
| `applications list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `applications services create` | Partial | `--application`, `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--discovered-service`, `--display-name`, `--environment-type`, `--operator-owners` | `--config-file` |
| `applications services delete` | Full | `--application`, `--async`, `--location` |  |  |
| `applications services describe` | Full | `--application`, `--location` |  |  |
| `applications services list` | Partial | `--application`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `applications services update` | Partial | `--application`, `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--display-name`, `--environment-type`, `--operator-owners` | `--config-file`, `--update-mask` |
| `applications update` | Partial | `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--display-name`, `--environment-type`, `--operator-owners` | `--config-file`, `--update-mask` |
| `applications workloads create` | Partial | `--application`, `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--discovered-workload`, `--display-name`, `--environment-type`, `--operator-owners` | `--config-file` |
| `applications workloads delete` | Full | `--application`, `--async`, `--location` |  |  |
| `applications workloads describe` | Full | `--application`, `--location` |  |  |
| `applications workloads list` | Partial | `--application`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `applications workloads update` | Partial | `--application`, `--async`, `--location` | `--business-owners`, `--criticality-type`, `--description`, `--developer-owners`, `--display-name`, `--environment-type`, `--operator-owners` | `--config-file`, `--update-mask` |
| `boundary describe` | Full | `--location` |  |  |
| `boundary update` | Partial | `--async`, `--location` | `--crm-node`, `--request-id` | `--config-file`, `--update-mask` |
| `discovered-services describe` | Full | `--location` |  |  |
| `discovered-services list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `discovered-services lookup` | Full | `--location`, `--uri` |  |  |
| `discovered-workloads describe` | Full | `--location` |  |  |
| `discovered-workloads list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `discovered-workloads lookup` | Full | `--location`, `--uri` |  |  |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `service-projects add` | Full | `--async`, `--location` |  |  |
| `service-projects describe` | Full | `--location` |  |  |
| `service-projects list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `service-projects lookup` | Full |  |  | `--location` |
| `service-projects remove` | Full | `--async`, `--location` |  |  |

**Missing:** `applications add-iam-policy-binding`, `applications get-iam-policy`, `applications remove-iam-policy-binding`, `applications set-iam-policy`, `service-projects detach`

### gcloud artifacts

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `apt import` | Partial | `--async`, `--location` | `--gcs-source` | `--config-file`, `--repository` |
| `apt upload` | Full | `--async`, `--location`, `--source` |  | `--repository` |
| `attachments create` | Partial | `--location`, `--repository`, `--target` | `--attachment-namespace`, `--attachment-type`, `--files` | `--async`, `--config-file`, `--type` |
| `attachments delete` | Full | `--location`, `--repository` |  | `--async` |
| `attachments describe` | Full | `--location`, `--repository` |  |  |
| `attachments download` | Partial | `--destination`, `--location`, `--repository` | `--chunk-size`, `--oci-version-name`, `--parallelism` |  |
| `attachments list` | Partial | `--filter`, `--location`, `--repository` | `--limit`, `--page-size`, `--sort-by`, `--target` |  |
| `docker images delete` | Partial |  | `--async`, `--delete-tags` |  |
| `docker images describe` | Partial |  | `--metadata-filter`, `--show-all-metadata`, `--show-build-details`, `--show-deployment`, `--show-image-basis`, `--show-package-vulnerability`, `--show-provenance`, `--show-sbom-references` |  |
| `docker images list` | Partial | `--filter`, `--include-tags`, `--limit`, `--page-size` | `--occurrence-filter`, `--show-occurrences`, `--show-occurrences-from`, `--sort-by` | `--uri` |
| `docker images list-vulnerabilities` | Partial |  | `--limit`, `--location`, `--page-size` |  |
| `docker images scan` | Partial | `--additional-package-types`, `--async`, `--location`, `--remote` | `--skip-package-types` |  |
| `files delete` | Full | `--async`, `--location`, `--repository` |  |  |
| `files describe` | Full | `--location`, `--repository` |  |  |
| `files download` | Partial | `--destination`, `--location`, `--repository` | `--allow-overwrite`, `--local-filename`, `--parallelism` |  |
| `files list` | Partial | `--filter`, `--location`, `--page-size`, `--repository` | `--limit`, `--package`, `--sort-by`, `--tag` |  |
| `files update` | Partial | `--location`, `--repository` | `--annotations` | `--config-file`, `--update-mask` |
| `files upload` | Full | `--async`, `--file`, `--file-type`, `--location`, `--repository`, `--skip-existing`, `--source`, `--source-directory` |  |  |
| `generic download` | Partial | `--destination`, `--location`, `--repository` | `--chunk-size`, `--name`, `--package`, `--parallelism` |  |
| `generic upload` | Partial | `--async`, `--location`, `--package`, `--repository`, `--source` | `--destination-path`, `--skip-existing`, `--source-directory` | `--version` |
| `go auth` | Partial | `--location` | `--json-key` | `--repository` |
| `go upload` | Partial | `--async`, `--location`, `--repository`, `--source` | `--module-path` | `--module`, `--version` |
| `image-streaming-cache create` | Partial | `--location` | `--force`, `--package`, `--repository`, `--retention-days`, `--stream-location`, `--tag` | `--config-file` |
| `image-streaming-cache delete` | Partial | `--location` | `--package`, `--repository`, `--stream-location`, `--tag` |  |
| `image-streaming-cache describe` | Partial | `--location` | `--package`, `--repository`, `--stream-location`, `--tag` |  |
| `image-streaming-cache list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--repository` |  |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `operations describe` | Full | `--location` |  |  |
| `packages delete` | Full | `--async`, `--location`, `--repository` |  |  |
| `packages describe` | Full | `--location`, `--repository` |  |  |
| `packages list` | Partial | `--filter`, `--location`, `--page-size`, `--repository` | `--limit`, `--sort-by` |  |
| `packages update` | Partial | `--location`, `--repository` | `--annotations` | `--config-file`, `--update-mask` |
| `print-settings gradle` | Full | `--json-key`, `--location`, `--repository` |  |  |
| `print-settings mvn` | Full | `--json-key`, `--location`, `--repository` |  |  |
| `print-settings npm` | Full | `--json-key`, `--location`, `--repository`, `--scope` |  |  |
| `print-settings python` | Full | `--json-key`, `--location`, `--repository` |  |  |
| `projects describe` | Partial |  | `--location` |  |
| `projects update` | Partial |  | `--clear-platform-logs`, `--disable-platform-logs`, `--enable-platform-logs`, `--location`, `--severity` | `--config-file`, `--update-mask` |
| `repositories add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `repositories create` | Partial | `--async`, `--location`, `--mode` | `--allow-snapshot-overwrites`, `--allow-vulnerability-scanning`, `--clear-platform-logs`, `--description`, `--disable-platform-logs`, `--disable-remote-validation`, `--disable-vulnerability-scanning`, `--enable-platform-logs`, `--immutable-tags`, `--kms-key`, `--labels`, `--remote-apt-repo`, `--remote-apt-repo-path`, `--remote-docker-repo`, `--remote-go-repo`, `--remote-mvn-repo`, `--remote-npm-repo`, `--remote-password-secret-version`, `--remote-python-repo`, `--remote-repo-config-desc`, `--remote-username`, `--remote-yum-repo`, `--remote-yum-repo-path`, `--repository-format`, `--severity`, `--upstream-policy-file`, `--version-policy` | `--config-file` |
| `repositories delete` | Full | `--async`, `--location` |  |  |
| `repositories delete-cleanup-policies` | Partial | `--location` | `--policynames` | `--policy-names` |
| `repositories describe` | Full | `--location` |  |  |
| `repositories get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `repositories list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by` |  |
| `repositories list-cleanup-policies` | Full | `--location` |  |  |
| `repositories remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `repositories set-cleanup-policies` | Partial | `--location` | `--dry-run`, `--policy` | `--config-file` |
| `repositories set-iam-policy` | Full | `--location` |  |  |
| `repositories update` | Partial | `--location` | `--allow-vulnerability-scanning`, `--clear-labels`, `--clear-platform-logs`, `--description`, `--disable-platform-logs`, `--disable-remote-validation`, `--disable-vulnerability-scanning`, `--enable-platform-logs`, `--immutable-tags`, `--remote-password-secret-version`, `--remote-username`, `--remove-labels`, `--severity`, `--update-labels`, `--upstream-policy-file` | `--config-file`, `--update-mask` |
| `rules create` | Partial | `--location`, `--repository` | `--action`, `--condition`, `--operation`, `--package` | `--config-file` |
| `rules delete` | Full | `--location`, `--repository` |  |  |
| `rules describe` | Full | `--location`, `--repository` |  |  |
| `rules list` | Partial | `--filter`, `--location`, `--repository` | `--limit`, `--page-size`, `--sort-by` |  |
| `rules update` | Partial | `--location`, `--repository` | `--action`, `--condition`, `--operation`, `--package` | `--config-file`, `--update-mask` |
| `sbom export` | Partial | `--location` | `--uri` | `--destination` |
| `sbom list` | Partial | `--filter`, `--location` | `--dependency`, `--limit`, `--page-size`, `--resource`, `--resource-prefix`, `--sort-by` | `--repository` |
| `sbom load` | Partial | `--location` | `--destination`, `--kms-key-version`, `--source`, `--uri` | `--config-file` |
| `settings describe` | Full |  |  | `--location` |
| `settings disable-upgrade-redirection` | Full |  |  | `--location` |
| `settings enable-upgrade-redirection` | Partial |  | `--dry-run` | `--location` |
| `tags create` | Full | `--location`, `--package`, `--repository` |  | `--version` |
| `tags delete` | Full | `--location`, `--package`, `--repository` |  |  |
| `tags export` | Partial | `--location`, `--package`, `--repository` | `--gcs-destination` | `--destination` |
| `tags list` | Partial | `--filter`, `--location`, `--package`, `--repository` | `--limit`, `--page-size`, `--sort-by` |  |
| `tags update` | Full | `--location`, `--package`, `--repository` |  | `--version` |
| `versions delete` | Partial | `--async`, `--location`, `--package`, `--repository` | `--delete-tags` |  |
| `versions describe` | Partial | `--location`, `--package`, `--repository` | `--show-package-vulnerability` |  |
| `versions export` | Partial | `--location`, `--package`, `--repository` | `--gcs-destination` | `--destination` |
| `versions list` | Partial | `--filter`, `--location`, `--package`, `--repository` | `--limit`, `--page-size`, `--sort-by` |  |
| `versions update` | Partial | `--location`, `--package`, `--repository` | `--annotations` | `--config-file`, `--update-mask` |
| `vpcsc-config allow` | Full | `--location` |  |  |
| `vpcsc-config deny` | Full | `--location` |  |  |
| `vpcsc-config describe` | Full | `--location` |  |  |
| `vulnerabilities list` | Full | `--filter`, `--limit`, `--location`, `--occurrence-filter`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `vulnerabilities load-vex` | Partial | `--location` | `--source`, `--uri` | `--config-file`, `--repository` |
| `yum import` | Full | `--async`, `--gcs-source`, `--location` |  |  |
| `yum upload` | Full | `--async`, `--location`, `--source` |  |  |

**Missing:** `docker images get-operation`, `docker tags add`, `docker tags delete`, `docker tags list`, `docker upgrade migrate`

### gcloud asset

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `analyze-iam-policy` | Partial | `--access-time`, `--analyze-service-account-impersonation`, `--execution-timeout`, `--expand-groups`, `--expand-resources`, `--expand-roles`, `--folder`, `--full-resource-name`, `--identity`, `--organization`, `--output-group-edges`, `--output-resource-edges`, `--permissions`, `--roles`, `--saved-analysis-query` | `--show-response` |  |
| `analyze-iam-policy-longrunning` | Full | `--access-time`, `--analyze-service-account-impersonation`, `--bigquery-dataset`, `--bigquery-partition-key`, `--bigquery-table-prefix`, `--bigquery-write-disposition`, `--expand-groups`, `--expand-resources`, `--expand-roles`, `--folder`, `--full-resource-name`, `--gcs-output-path`, `--identity`, `--organization`, `--output-group-edges`, `--output-resource-edges`, `--permissions`, `--roles` |  | `--saved-analysis-query` |
| `analyze-move` | Partial |  | `--blockers-only`, `--destination-folder`, `--destination-organization` | `--destination-parent`, `--view` |
| `analyze-org-policies` | Partial | `--constraint`, `--filter`, `--limit`, `--page-size`, `--scope` | `--sort-by` | `--folder`, `--organization` |
| `analyze-org-policy-governed-assets` | Partial | `--constraint`, `--filter`, `--limit`, `--page-size`, `--scope` | `--sort-by` | `--folder`, `--organization` |
| `analyze-org-policy-governed-containers` | Partial | `--constraint`, `--filter`, `--limit`, `--page-size`, `--scope` | `--sort-by` | `--folder`, `--organization` |
| `export` | Partial | `--asset-types`, `--bigquery-dataset`, `--bigquery-table`, `--content-type`, `--folder`, `--organization`, `--output-path`, `--output-path-prefix`, `--relationship-types`, `--snapshot-time` | `--output-bigquery-force`, `--partition-key`, `--per-asset-type` | `--force` |
| `feeds create` | Full | `--asset-names`, `--asset-types`, `--condition-description`, `--condition-expression`, `--condition-title`, `--content-type`, `--folder`, `--organization`, `--pubsub-topic`, `--relationship-types` |  |  |
| `feeds delete` | Full | `--folder`, `--organization` |  |  |
| `feeds describe` | Full | `--folder`, `--organization` |  |  |
| `feeds list` | Full | `--folder`, `--organization` |  |  |
| `feeds update` | Partial | `--condition-description`, `--condition-expression`, `--condition-title`, `--content-type`, `--folder`, `--organization`, `--pubsub-topic` | `--add-asset-names`, `--add-asset-types`, `--add-relationship-types`, `--clear-asset-names`, `--clear-asset-types`, `--clear-condition-description`, `--clear-condition-expression`, `--clear-condition-title`, `--clear-content-type`, `--clear-relationship-types`, `--remove-asset-names`, `--remove-asset-types`, `--remove-relationship-types` | `--asset-names`, `--asset-types`, `--relationship-types` |
| `get-effective-iam-policy` | Partial | `--names` | `--scope` | `--folder`, `--organization` |
| `get-history` | Full | `--asset-names`, `--content-type`, `--end-time`, `--organization`, `--relationship-types`, `--start-time` |  | `--folder` |
| `list` | Partial | `--asset-types`, `--content-type`, `--filter`, `--folder`, `--limit`, `--organization`, `--page-size`, `--relationship-types`, `--snapshot-time` | `--sort-by` |  |
| `operations describe` | Full |  |  |  |
| `query` | Partial | `--folder`, `--job-reference`, `--organization`, `--page-size`, `--page-token`, `--statement`, `--timeout` | `--bigquery-dataset`, `--bigquery-table`, `--end-time`, `--snapshot-time`, `--start-time`, `--write-disposition` |  |
| `saved-queries create` | Full | `--description`, `--folder`, `--labels`, `--organization`, `--query-file-path` |  |  |
| `saved-queries delete` | Full | `--folder`, `--organization` |  |  |
| `saved-queries describe` | Full | `--folder`, `--organization` |  |  |
| `saved-queries list` | Full | `--folder`, `--organization` |  |  |
| `saved-queries update` | Partial | `--description`, `--folder`, `--organization`, `--query-file-path` | `--clear-labels`, `--remove-labels`, `--update-labels` | `--labels` |
| `search-all-iam-policies` | Partial | `--asset-types`, `--filter`, `--limit`, `--order-by`, `--page-size`, `--query`, `--scope` | `--sort-by` | `--folder`, `--organization` |
| `search-all-resources` | Partial | `--asset-types`, `--filter`, `--limit`, `--order-by`, `--page-size`, `--query`, `--read-mask`, `--scope` | `--sort-by` | `--folder`, `--organization` |

### gcloud assured

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `operations describe` | Full | `--location`, `--organization` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `workloads create` | Partial | `--async`, `--billing-account`, `--cloud-control-config`, `--cloud-control-configs-from-file`, `--cmek-dedicated-project-config`, `--cmek-key-ring`, `--compliance-regime`, `--description`, `--display-name`, `--external-identifier`, `--framework`, `--framework-major-revision`, `--kaj-enrollment-type`, `--location`, `--new-folder-config`, `--new-project-config`, `--organization`, `--target-folder`, `--target-project`, `--workload-id` | `--enable-sovereign-controls`, `--labels`, `--next-rotation-time`, `--partner`, `--partner-permissions`, `--partner-services-billing-account`, `--provisioned-resources-parent`, `--resource-settings`, `--rotation-period` | `--version` |
| `workloads delete` | Full | `--async`, `--etag`, `--location`, `--organization` |  | `--version` |
| `workloads describe` | Full | `--location`, `--organization` |  | `--version` |
| `workloads list` | Partial | `--filter`, `--limit`, `--location`, `--organization`, `--page-size` | `--sort-by`, `--uri` | `--version` |
| `workloads update` | Partial | `--async`, `--cloud-control-config`, `--cloud-control-configs-from-file`, `--display-name`, `--etag`, `--framework-major-revision`, `--kaj-enrollment-type`, `--location`, `--organization` | `--labels`, `--violation-notifications-enabled` | `--version` |

**Missing:** `workloads enable-resource-monitoring`, `workloads violations acknowledge`, `workloads violations describe`, `workloads violations list`

### gcloud audit-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `audit-schedules create` | Full | `--audit-schedule-id`, `--compliance-framework`, `--display-name`, `--end-time`, `--endpoint-mode`, `--folder`, `--frequency`, `--gcs-uri`, `--location`, `--organization`, `--parameter-overrides`, `--report-export-formats`, `--report-format`, `--start-time`, `--time-zone` |  |  |
| `audit-schedules describe` | Partial | `--folder`, `--location`, `--organization` | `--endpoint-mode` |  |
| `audit-schedules list` | Partial | `--endpoint-mode`, `--filter`, `--folder`, `--limit`, `--location`, `--organization`, `--page-size` | `--sort-by`, `--uri` |  |
| `audit-schedules update` | Full | `--endpoint-mode`, `--folder`, `--location`, `--organization`, `--state` |  |  |
| `operations describe` | Full | `--endpoint-mode`, `--folder`, `--location`, `--organization` |  |  |

**Missing:** `audit-reports generate`, `audit-scopes generate`, `enrollments add`

### gcloud auth

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `activate-service-account` | Partial | `--key-file` | `--password-file`, `--prompt-for-password` |  |
| `application-default login` | Partial |  | `--browser`, `--client-id-file`, `--disable-quota-project`, `--launch-browser`, `--login-config`, `--scopes` | `--cred-file` |
| `application-default print-access-token` | Partial |  | `--lifetime`, `--scopes` |  |
| `application-default revoke` | Full |  |  |  |
| `application-default set-quota-project` | Full |  |  |  |
| `configure-docker` | Full |  |  | `--include-artifact-registry` |
| `list` | Partial | `--filter`, `--filter-account` | `--limit`, `--page-size`, `--sort-by` |  |
| `login` | Partial | `--brief`, `--cred-file`, `--update-adc` | `--activate`, `--browser`, `--enable-gdrive-access`, `--force`, `--launch-browser`, `--login-config` |  |
| `print-access-token` | Partial |  | `--lifetime` |  |
| `print-identity-token` | Partial | `--audiences`, `--include-email`, `--token-format` | `--include-license` |  |
| `revoke` | Full | `--all` |  |  |

**Missing:** `enterprise-certificate-config create linux`, `enterprise-certificate-config create macos`, `enterprise-certificate-config create windows`

### gcloud backup-dr

**Stub:** `backup-plan-associations create`, `backup-plan-associations delete`, `backup-plan-associations describe`, `backup-plan-associations list`, `backup-plan-associations trigger-backup`, `backup-plan-revisions describe`, `backup-plan-revisions list`, `backup-plans create`, `backup-plans delete`, `backup-plans describe`, `backup-plans list`, `backup-plans update`, `backup-vaults create`, `backup-vaults delete`, `backup-vaults describe`, `backup-vaults list`, `backup-vaults update`, `backups delete`, `backups describe`, `backups list`, `backups update`, `data-source-references describe`, `data-source-references list`, `data-sources describe`, `data-sources list`, `locations list`, `management-servers create`, `management-servers delete`, `management-servers describe`, `management-servers list`, `operations describe`, `operations list`, `resource-backup-config list`

**Missing:** `applied-auto-protection-policies list`, `auto-protection-bindings create`, `auto-protection-bindings delete`, `auto-protection-bindings describe`, `auto-protection-bindings list`, `auto-protection-policies create`, `auto-protection-policies delete`, `auto-protection-policies describe`, `auto-protection-policies list`, `auto-protection-policies update`, `backup-plan-associations fetch-for-resource-type`, `backup-plan-associations update`, `backups fetch-for-resource-type`, `backups restore compute`, `backups restore disk`, `binding-matching-resources list`, `data-source-references fetch-for-resource-type`, `restore-template-executions describe`, `restore-template-executions list`, `restore-template-executions trigger-restore-cleanup`, `restore-templates create`, `restore-templates delete`, `restore-templates describe`, `restore-templates list`, `restore-templates run`, `restore-templates update`, `restore-verification-plan-associations create`, `restore-verification-plan-associations delete`, `restore-verification-plan-associations describe`, `restore-verification-plan-associations list`, `restore-verification-plan-associations trigger-restore-verification`, `restore-verification-plans create`, `restore-verification-plans delete`, `restore-verification-plans describe`, `restore-verification-plans list`, `service-config init`

### gcloud batch

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `jobs cancel` | Full | `--location` |  |  |
| `jobs delete` | Full | `--location` |  |  |
| `jobs describe` | Full | `--location` |  |  |
| `jobs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `jobs submit` | Partial | `--location` | `--config`, `--container-commands-file`, `--container-entrypoint`, `--container-image-uri`, `--job-prefix`, `--machine-type`, `--network`, `--no-external-ip-address`, `--priority`, `--provisioning-model`, `--script-file-path`, `--script-text`, `--subnetwork` | `--config-file` |
| `tasks describe` | Partial | `--job`, `--location` | `--task_group` | `--task-group` |
| `tasks list` | Partial | `--filter`, `--job`, `--location` | `--limit`, `--page-size`, `--sort-by` | `--task-group` |

### gcloud beyondcorp

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `security-gateways add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `security-gateways applications add-iam-policy-binding` | Partial | `--location`, `--member`, `--role`, `--security-gateway` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `security-gateways applications create` | Partial | `--async`, `--location`, `--security-gateway` | `--display-name`, `--endpoint-matchers`, `--request-id`, `--schema`, `--upstreams` | `--config-file` |
| `security-gateways applications delete` | Partial | `--async`, `--location`, `--security-gateway` | `--request-id`, `--validate-only` |  |
| `security-gateways applications describe` | Full | `--location`, `--security-gateway` |  |  |
| `security-gateways applications list` | Partial | `--filter`, `--location`, `--security-gateway` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `security-gateways applications remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role`, `--security-gateway` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `security-gateways applications update` | Partial | `--async`, `--location`, `--security-gateway` | `--add-endpoint-matchers`, `--add-upstreams`, `--clear-endpoint-matchers`, `--clear-upstreams`, `--display-name`, `--endpoint-matchers`, `--remove-endpoint-matchers`, `--remove-upstreams`, `--request-id`, `--schema`, `--upstreams` | `--config-file`, `--update-mask` |
| `security-gateways create` | Partial | `--async`, `--location` | `--contextual-headers-output-type`, `--device-info-output-type`, `--dispatch-info-output-type`, `--display-name`, `--group-info-output-type`, `--hubs`, `--proxy-protocol-config-allowed-client-headers`, `--proxy-protocol-config-client-ip`, `--proxy-protocol-config-gateway-identity`, `--proxy-protocol-config-metadata-headers`, `--request-id`, `--resource-override-path`, `--service-discovery`, `--user-info-output-type` | `--config-file` |
| `security-gateways delete` | Partial | `--async`, `--location` | `--request-id`, `--validate-only` |  |
| `security-gateways describe` | Full | `--location` |  |  |
| `security-gateways get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `security-gateways list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `security-gateways remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `security-gateways set-iam-policy` | Full | `--location` |  |  |
| `security-gateways update` | Partial | `--async`, `--location` | `--add-proxy-protocol-config-allowed-client-headers`, `--clear-hubs`, `--clear-proxy-protocol-config`, `--clear-proxy-protocol-config-allowed-client-headers`, `--clear-proxy-protocol-config-metadata-headers`, `--clear-service-discovery`, `--contextual-headers-output-type`, `--device-info-output-type`, `--dispatch-info-output-type`, `--display-name`, `--group-info-output-type`, `--hubs`, `--proxy-protocol-config-allowed-client-headers`, `--proxy-protocol-config-client-ip`, `--proxy-protocol-config-gateway-identity`, `--proxy-protocol-config-metadata-headers`, `--remove-hubs`, `--remove-proxy-protocol-config-allowed-client-headers`, `--remove-proxy-protocol-config-metadata-headers`, `--request-id`, `--resource-override-path`, `--service-discovery`, `--update-hubs`, `--update-proxy-protocol-config-metadata-headers`, `--user-info-output-type` | `--config-file`, `--update-mask` |

**Missing:** `security-gateways applications get-iam-policy`, `security-gateways applications set-iam-policy`

### gcloud biglake

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `iceberg catalogs create` | Partial |  | `--catalog-type`, `--credential-mode`, `--cross-cloud-cache`, `--default-location`, `--description`, `--federated-catalog-identity-mode`, `--federated-catalog-type`, `--glue-aws-region`, `--glue-aws-role-arn`, `--glue-warehouse`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--metadata-service-directory-name`, `--namespace-filters`, `--primary-location`, `--refresh-interval`, `--restricted-locations`, `--secret-name`, `--service-directory-name`, `--snowflake-account-identifier`, `--snowflake-role`, `--snowflake-warehouse`, `--unity-catalog-name`, `--unity-instance-name`, `--unity-service-principal-application-id`, `--workday-base-url`, `--workday-tenant` | `--config-file`, `--location` |
| `iceberg catalogs delete` | Full |  |  | `--location` |
| `iceberg catalogs describe` | Full |  |  | `--location` |
| `iceberg catalogs failover` | Partial |  | `--conditional-failover-replication-time`, `--primary-replica`, `--validate-only` | `--config-file`, `--location` |
| `iceberg catalogs get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` | `--location` |
| `iceberg catalogs list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--location` |
| `iceberg catalogs set-iam-policy` | Full |  |  | `--location` |
| `iceberg catalogs update` | Partial |  | `--catalog-type`, `--clear-kms-key`, `--credential-mode`, `--cross-cloud-cache`, `--description`, `--federated-catalog-identity-mode`, `--glue-aws-role-arn`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--metadata-service-directory-name`, `--namespace-filters`, `--refresh-interval`, `--restricted-locations`, `--secret-name`, `--service-directory-name`, `--snowflake-role`, `--unity-service-principal-application-id` | `--config-file`, `--location`, `--update-mask` |

**Missing:** `data-product-sharing publish`, `data-product-sharing unpublish`, `delta-sharing catalogs create`, `delta-sharing catalogs delete`, `delta-sharing catalogs describe`, `delta-sharing catalogs list`, `delta-sharing catalogs update`, `delta-sharing schemas list`, `delta-sharing shares list`, `delta-sharing tables list`, `hive catalogs create`, `hive catalogs delete`, `hive catalogs describe`, `hive catalogs get-iam-policy`, `hive catalogs list`, `hive catalogs set-iam-policy`, `hive catalogs update`, `hive databases create`, `hive databases delete`, `hive databases describe`, `hive databases get-iam-policy`, `hive databases list`, `hive databases set-iam-policy`, `hive databases update`, `hive tables create`, `hive tables delete`, `hive tables describe`, `hive tables get-iam-policy`, `hive tables list`, `hive tables set-iam-policy`, `hive tables update`, `iceberg namespaces create`, `iceberg namespaces delete`, `iceberg namespaces describe`, `iceberg namespaces get-iam-policy`, `iceberg namespaces list`, `iceberg namespaces set-iam-policy`, `iceberg namespaces update`, `iceberg tables create`, `iceberg tables delete`, `iceberg tables describe`, `iceberg tables get-iam-policy`, `iceberg tables list`, `iceberg tables register`, `iceberg tables set-iam-policy`, `iceberg tables update`

### gcloud bigtable

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `app-profiles create` | Partial | `--instance` | `--data-boost`, `--data-boost-compute-billing-owner`, `--description`, `--force`, `--priority`, `--restrict-to`, `--route-any`, `--route-to`, `--row-affinity`, `--standard`, `--transactional-writes`, `--use-memory-layer` | `--config-file` |
| `app-profiles delete` | Partial | `--instance` | `--force` |  |
| `app-profiles describe` | Full | `--instance` |  |  |
| `app-profiles list` | Partial | `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `app-profiles update` | Partial | `--instance` | `--async`, `--data-boost`, `--data-boost-compute-billing-owner`, `--description`, `--force`, `--priority`, `--restrict-to`, `--route-any`, `--route-to`, `--row-affinity`, `--standard`, `--transactional-writes`, `--use-memory-layer` | `--config-file`, `--update-mask` |
| `authorized-views create` | Partial | `--instance`, `--table` | `--async`, `--definition-file`, `--pre-encoded` | `--config-file` |
| `authorized-views delete` | Full | `--instance`, `--table` |  |  |
| `authorized-views describe` | Full | `--instance`, `--table` |  |  |
| `authorized-views list` | Partial | `--filter`, `--instance`, `--page-size`, `--table` | `--limit`, `--sort-by`, `--uri` |  |
| `authorized-views update` | Partial | `--instance`, `--table` | `--async`, `--definition-file`, `--ignore-warnings`, `--interactive`, `--pre-encoded` | `--config-file`, `--update-mask` |
| `backups create` | Partial | `--cluster`, `--instance` | `--async`, `--backup-type`, `--expiration-date`, `--hot-to-standard-time`, `--retention-period`, `--table` | `--config-file` |
| `backups delete` | Full | `--cluster`, `--instance` |  |  |
| `backups describe` | Full | `--cluster`, `--instance` |  |  |
| `backups list` | Partial | `--cluster`, `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `backups update` | Partial | `--cluster`, `--instance` | `--expiration-date`, `--hot-to-standard-time`, `--retention-period` | `--config-file`, `--update-mask` |
| `clusters create` | Partial | `--instance`, `--zone` | `--async`, `--autoscaling-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-min-nodes`, `--autoscaling-storage-target`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--node-scaling-factor`, `--num-nodes` | `--config-file` |
| `clusters delete` | Full | `--instance` |  |  |
| `clusters describe` | Full | `--instance` |  |  |
| `clusters list` | Partial | `--filter` | `--instances`, `--limit`, `--page-size`, `--sort-by`, `--uri` | `--instance` |
| `clusters update` | Partial | `--instance` | `--async`, `--autoscaling-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-min-nodes`, `--autoscaling-storage-target`, `--disable-autoscaling`, `--num-nodes` | `--config-file` |
| `hot-tablets list` | Partial | `--end-time`, `--filter`, `--instance`, `--page-size`, `--start-time` | `--limit`, `--sort-by`, `--uri` | `--cluster` |
| `instances add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `instances create` | Partial | `--tags` | `--async`, `--cluster`, `--cluster-config`, `--cluster-num-nodes`, `--cluster-storage-type`, `--cluster-zone`, `--display-name`, `--edition`, `--instance-type` | `--config-file` |
| `instances delete` | Full |  |  |  |
| `instances describe` | Full |  |  |  |
| `instances get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `instances list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `instances set-iam-policy` | Full |  |  |  |
| `instances update` | Partial |  | `--display-name`, `--edition` | `--config-file` |
| `logical-views create` | Partial | `--instance` | `--async`, `--deletion-protection`, `--query` | `--config-file` |
| `logical-views delete` | Full | `--instance` |  |  |
| `logical-views describe` | Full | `--instance` |  |  |
| `logical-views list` | Partial | `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `logical-views update` | Partial | `--instance` | `--async`, `--deletion-protection`, `--query` | `--config-file`, `--update-mask` |
| `materialized-views create` | Partial | `--ignore-warnings`, `--instance` | `--async`, `--deletion-protection`, `--query` | `--config-file` |
| `materialized-views delete` | Full | `--instance` |  |  |
| `materialized-views describe` | Partial | `--instance` | `--view` |  |
| `materialized-views list` | Partial | `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri`, `--view` |  |
| `materialized-views update` | Partial | `--instance` | `--async`, `--deletion-protection` | `--config-file`, `--update-mask` |
| `memory-layers describe` | Full | `--instance` |  |  |
| `memory-layers list` | Partial | `--cluster`, `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `memory-layers update` | Full | `--async`, `--disable`, `--enable`, `--instance` |  |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--instance`, `--limit`, `--return-partial-success`, `--sort-by`, `--uri` |  |
| `schema-bundles add-iam-policy-binding` | Partial | `--instance`, `--member`, `--role`, `--table` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `schema-bundles create` | Partial | `--instance`, `--table` | `--async`, `--avro-schema-path`, `--proto-descriptors-file` | `--config-file` |
| `schema-bundles delete` | Full | `--instance`, `--table` |  |  |
| `schema-bundles describe` | Full | `--instance`, `--table` |  |  |
| `schema-bundles get-iam-policy` | Partial | `--filter`, `--instance`, `--table` | `--limit`, `--page-size`, `--sort-by` |  |
| `schema-bundles list` | Partial | `--filter`, `--instance`, `--page-size`, `--table` | `--limit`, `--sort-by`, `--uri` |  |
| `schema-bundles remove-iam-policy-binding` | Partial | `--all`, `--instance`, `--member`, `--role`, `--table` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `schema-bundles set-iam-policy` | Full | `--instance`, `--table` |  |  |
| `schema-bundles update` | Partial | `--instance`, `--table` | `--async`, `--avro-schema-path`, `--ignore-warnings`, `--proto-descriptors-file` | `--config-file`, `--update-mask` |
| `tables add-iam-policy-binding` | Partial | `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `tables create` | Partial | `--instance` | `--automated-backup-keep-hot-duration`, `--automated-backup-locations`, `--automated-backup-retention-period`, `--change-stream-retention-period`, `--column-families`, `--deletion-protection`, `--enable-automated-backup`, `--row-key-schema-definition-file`, `--row-key-schema-pre-encoded-bytes`, `--splits`, `--timestamp-granularity` | `--config-file` |
| `tables delete` | Full | `--instance` |  |  |
| `tables describe` | Full | `--instance`, `--view` |  |  |
| `tables get-iam-policy` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by` |  |
| `tables list` | Partial | `--filter`, `--page-size` | `--instances`, `--limit`, `--sort-by`, `--uri` | `--instance`, `--view` |
| `tables remove-iam-policy-binding` | Partial | `--all`, `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `tables restore` | Partial | `--automated-backup-keep-hot-duration`, `--automated-backup-locations`, `--automated-backup-retention-period`, `--deletion-protection`, `--enable-automated-backup` | `--async`, `--destination`, `--destination-instance`, `--source`, `--source-cluster`, `--source-instance` | `--backup`, `--instance`, `--no-deletion-protection` |
| `tables set-iam-policy` | Full | `--instance` |  |  |
| `tables undelete` | Partial | `--instance` | `--async` |  |
| `tables update` | Partial | `--ignore-warnings`, `--instance` | `--async`, `--automated-backup-keep-hot-duration`, `--automated-backup-locations`, `--automated-backup-retention-period`, `--change-stream-retention-period`, `--clear-automated-backup-keep-hot-duration`, `--clear-automated-backup-locations`, `--clear-change-stream-retention-period`, `--clear-row-key-schema`, `--deletion-protection`, `--disable-automated-backup`, `--enable-automated-backup`, `--row-key-schema-definition-file`, `--row-key-schema-pre-encoded-bytes` | `--config-file`, `--update-mask` |

**Missing:** `authorized-views add-iam-policy-binding`, `authorized-views get-iam-policy`, `authorized-views remove-iam-policy-binding`, `authorized-views set-iam-policy`, `backups add-iam-policy-binding`, `backups copy`, `backups get-iam-policy`, `backups remove-iam-policy-binding`, `backups set-iam-policy`, `instances tables add-iam-policy-binding`, `instances tables create`, `instances tables delete`, `instances tables describe`, `instances tables get-iam-policy`, `instances tables list`, `instances tables remove-iam-policy-binding`, `instances tables restore`, `instances tables set-iam-policy`, `instances tables undelete`, `instances tables update`, `instances upgrade`

### gcloud billing

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `accounts add-iam-policy-binding` | Full | `--member`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `accounts describe` | Full |  |  |  |
| `accounts get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `accounts list` | Partial | `--filter`, `--limit`, `--uri` | `--page-size`, `--sort-by` |  |
| `accounts remove-iam-policy-binding` | Full | `--member`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `accounts set-iam-policy` | Full |  |  |  |
| `budgets create` | Partial | `--billing-account`, `--budget-amount`, `--calendar-period`, `--credit-types-treatment`, `--disable-default-iam-recipients`, `--display-name`, `--filter-credit-types`, `--filter-projects`, `--filter-services`, `--last-period-amount`, `--notifications-rule-monitoring-notification-channels`, `--notifications-rule-pubsub-topic`, `--ownership-scope`, `--threshold-rule` | `--end-date`, `--filter-labels`, `--filter-resource-ancestors`, `--filter-subaccounts`, `--start-date` |  |
| `budgets delete` | Full | `--billing-account` |  |  |
| `budgets describe` | Full | `--billing-account` |  |  |
| `budgets list` | Partial | `--billing-account`, `--filter`, `--limit`, `--page-size` | `--sort-by` |  |
| `budgets update` | Partial | `--billing-account`, `--budget-amount`, `--calendar-period`, `--credit-types-treatment`, `--disable-default-iam-recipients`, `--filter-credit-types`, `--filter-projects`, `--filter-services`, `--last-period-amount`, `--notifications-rule-monitoring-notification-channels`, `--notifications-rule-pubsub-topic`, `--ownership-scope` | `--add-threshold-rule`, `--clear-threshold-rules`, `--display-name`, `--end-date`, `--filter-labels`, `--filter-resource-ancestors`, `--filter-subaccounts`, `--start-date`, `--threshold-rules-from-file` | `--threshold-rule` |
| `projects describe` | Full |  |  |  |
| `projects link` | Full | `--billing-account` |  |  |
| `projects list` | Partial | `--billing-account`, `--filter`, `--limit`, `--page-size` | `--sort-by` |  |
| `projects unlink` | Full |  |  |  |

### gcloud bms

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `instances describe` | Partial |  | `--region` | `--location` |
| `instances list` | Partial | `--filter` | `--limit`, `--region` | `--location`, `--page-size` |
| `instances rename` | Partial | `--new-name` | `--region` | `--location` |
| `instances reset` | Partial |  | `--async`, `--region` | `--location` |
| `instances start` | Partial |  | `--async`, `--region` | `--location` |
| `instances stop` | Partial |  | `--async`, `--region` | `--location` |
| `instances update` | Partial |  | `--async`, `--clear-labels`, `--enable-hyperthreading`, `--os-image`, `--region`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `networks describe` | Partial |  | `--region` | `--location` |
| `networks list` | Partial | `--filter` | `--limit`, `--region` | `--location`, `--page-size` |
| `networks rename` | Partial | `--new-name` | `--region` | `--location` |
| `networks update` | Partial |  | `--add-ip-range-reservation`, `--async`, `--clear-ip-range-reservations`, `--clear-labels`, `--region`, `--remove-ip-range-reservation`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `nfs-shares describe` | Partial |  | `--region` | `--location` |
| `nfs-shares list` | Partial | `--filter` | `--limit`, `--region` | `--location`, `--page-size` |
| `nfs-shares rename` | Partial | `--new-name` | `--region` | `--location` |
| `nfs-shares update` | Partial |  | `--add-allowed-client`, `--async`, `--clear-allowed-clients`, `--clear-labels`, `--region`, `--remove-allowed-client`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `operations describe` | Partial |  | `--region` | `--location` |
| `os-images list` | Partial | `--filter` | `--limit` | `--location`, `--page-size` |
| `ssh-keys list` | Partial | `--filter` | `--limit` | `--location`, `--page-size` |
| `volumes describe` | Partial |  | `--region` | `--location` |
| `volumes list` | Partial | `--filter` | `--limit`, `--region` | `--location`, `--page-size` |
| `volumes rename` | Partial | `--new-name` | `--region` | `--location` |
| `volumes update` | Partial |  | `--async`, `--clear-labels`, `--region`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |

**Missing:** `instances disable-serial-console`, `instances enable-serial-console`, `networks list-ip-reservations`, `nfs-shares create`, `nfs-shares delete`, `operations wait`, `os-images describe`, `ssh-keys add`, `ssh-keys remove`, `volumes luns describe`, `volumes luns list`, `volumes restore`, `volumes snapshot`, `volumes snapshots delete`, `volumes snapshots describe`, `volumes snapshots list`

### gcloud bq

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `migration-workflows create` | Partial | `--location` | `--async`, `--config-file` | `--config-from-file` |
| `migration-workflows delete` | Partial | `--location` | `--endpoint-mode` |  |
| `migration-workflows describe` | Partial | `--location` | `--endpoint-mode` | `--read-mask` |
| `migration-workflows list` | Partial | `--filter`, `--location`, `--page-size` | `--endpoint-mode`, `--limit`, `--sort-by`, `--uri` | `--read-mask` |

### gcloud builds

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `connections add-iam-policy-binding` | Full | `--member`, `--region`, `--role` |  |  |
| `connections delete` | Full | `--async`, `--region` |  |  |
| `connections describe` | Full | `--region` |  |  |
| `connections get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `connections list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `connections set-iam-policy` | Full | `--region` |  |  |
| `list` | Partial | `--filter`, `--limit`, `--ongoing`, `--page-size`, `--region` | `--sort-by`, `--uri` |  |
| `repositories create` | Partial | `--async`, `--connection`, `--region` | `--remote-uri` | `--config-file` |
| `repositories delete` | Full | `--async`, `--connection`, `--region` |  |  |
| `repositories describe` | Full | `--connection`, `--region` |  |  |
| `repositories list` | Partial | `--connection`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `triggers delete` | Full | `--region` |  |  |
| `triggers describe` | Full | `--region` |  |  |
| `triggers import` | Partial | `--region` | `--source` | `--source-file` |
| `triggers list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `triggers run` | Partial | `--branch`, `--region`, `--tag` | `--sha`, `--substitutions` | `--async`, `--commit-sha`, `--dir`, `--repo-name` |
| `worker-pools create` | Partial | `--region`, `--worker-ranked-machine-series`, `--worker-release` | `--config-from-file`, `--no-public-egress`, `--peered-network`, `--peered-network-ip-range`, `--worker-disk-size`, `--worker-machine-type` | `--async`, `--config-file` |
| `worker-pools delete` | Full | `--region` |  | `--async` |
| `worker-pools describe` | Full | `--region` |  |  |
| `worker-pools list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `worker-pools update` | Partial | `--clear-worker-ranked-machine-series`, `--region`, `--worker-ranked-machine-series`, `--worker-release` | `--config-from-file`, `--public-egress`, `--worker-disk-size`, `--worker-machine-type` | `--async`, `--config-file`, `--update-mask` |

**Stub:** `cancel`, `describe`, `get-default-service-account`, `log`, `submit`

**Missing:** `connections create bitbucket-cloud`, `connections create bitbucket-data-center`, `connections create github`, `connections create github-enterprise`, `connections create gitlab`, `connections update bitbucket-cloud`, `connections update bitbucket-data-center`, `connections update github`, `connections update github-enterprise`, `connections update gitlab`, `triggers create bitbucket-cloud`, `triggers create bitbucket-data-center`, `triggers create bitbucketserver`, `triggers create cloud-source-repositories`, `triggers create github`, `triggers create gitlab`, `triggers create manual`, `triggers create pubsub`, `triggers create webhook`, `triggers update bitbucket-cloud`, `triggers update bitbucket-data-center`, `triggers update bitbucketserver`, `triggers update cloud-source-repositories`, `triggers update github`, `triggers update gitlab`, `triggers update manual`, `triggers update pubsub`, `triggers update webhook`

### gcloud certificate-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `certificates create` | Partial | `--async`, `--location`, `--tags` | `--certificate-file`, `--description`, `--dns-authorizations`, `--domains`, `--issuance-config`, `--labels`, `--private-key-file`, `--scope` | `--config-file` |
| `certificates delete` | Full | `--async`, `--location` |  |  |
| `certificates describe` | Full | `--location` |  |  |
| `certificates list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `certificates update` | Partial | `--async`, `--location` | `--certificate-file`, `--clear-labels`, `--description`, `--private-key-file`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `dns-authorizations create` | Partial | `--async`, `--location`, `--tags` | `--description`, `--domain`, `--labels`, `--type` | `--config-file` |
| `dns-authorizations delete` | Full | `--async`, `--location` |  |  |
| `dns-authorizations describe` | Full | `--location` |  |  |
| `dns-authorizations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `dns-authorizations update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `issuance-configs create` | Partial | `--async`, `--location`, `--tags` | `--ca-pool`, `--description`, `--key-algorithm`, `--labels`, `--lifetime`, `--rotation-window-percentage` | `--config-file` |
| `issuance-configs delete` | Full | `--async`, `--location` |  |  |
| `issuance-configs describe` | Full | `--location` |  |  |
| `issuance-configs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `issuance-configs update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `maps create` | Partial | `--async`, `--location`, `--tags` | `--description`, `--labels` | `--config-file` |
| `maps delete` | Full | `--async`, `--location` |  |  |
| `maps describe` | Full | `--location` |  |  |
| `maps entries create` | Partial | `--async`, `--location`, `--map` | `--certificates`, `--description`, `--hostname`, `--labels`, `--set-primary` | `--config-file` |
| `maps entries delete` | Full | `--async`, `--location`, `--map` |  |  |
| `maps entries describe` | Full | `--location`, `--map` |  |  |
| `maps entries list` | Partial | `--filter`, `--location`, `--map` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `maps entries update` | Partial | `--async`, `--location`, `--map` | `--certificates`, `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `maps list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `maps update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `trust-configs create` | Partial | `--async`, `--location`, `--tags` | `--allowlisted-certificates`, `--description`, `--labels`, `--trust-store` | `--config-file` |
| `trust-configs delete` | Partial | `--async`, `--location` | `--etag` |  |
| `trust-configs describe` | Full | `--location` |  |  |
| `trust-configs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `trust-configs update` | Partial | `--async`, `--location` | `--add-allowlisted-certificates`, `--clear-allowlisted-certificates`, `--clear-labels`, `--description`, `--remove-allowlisted-certificates`, `--remove-labels`, `--trust-store`, `--update-labels` | `--config-file`, `--update-mask` |

**Missing:** `trust-configs export`, `trust-configs import`

### gcloud cheat-sheet

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `cheat-sheet` | Full |  |  |  |

### gcloud cloud-shell

**Stub:** `get-mount-command`, `scp`, `ssh`

### gcloud cloudlocationfinder

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `cloud-locations describe` | Full | `--location` |  |  |
| `cloud-locations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--uri` |  |
| `cloud-locations search` | Partial | `--location`, `--page-size`, `--query`, `--source-cloud-location` | `--limit` |  |

### gcloud cluster-director

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `clusters create` | Partial | `--async`, `--location` | `--buckets`, `--create-buckets`, `--create-filestores`, `--create-lustres`, `--create-network`, `--description`, `--filestores`, `--flex-start-instances`, `--labels`, `--lustres`, `--network`, `--network-project`, `--on-demand-instances`, `--reference-architecture`, `--reserved-instances`, `--slurm-default-partition`, `--slurm-epilog-scripts`, `--slurm-login-node`, `--slurm-node-sets`, `--slurm-partitions`, `--slurm-prolog-scripts`, `--spot-instances`, `--subnet` | `--config` |
| `clusters delete` | Full | `--async`, `--location` |  |  |
| `clusters describe` | Full | `--location` |  |  |
| `clusters export` | Partial | `--destination`, `--location` | `--endpoint-mode` |  |
| `clusters import` | Partial | `--async`, `--location`, `--source` | `--endpoint-mode` |  |
| `clusters list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by`, `--uri` |  |
| `clusters update` | Partial | `--async`, `--location` | `--add-filestore-instances`, `--add-flex-start-instances`, `--add-labels`, `--add-lustre-instances`, `--add-new-filestore-instances`, `--add-new-lustre-instances`, `--add-new-storage-buckets`, `--add-on-demand-instances`, `--add-reserved-instances`, `--add-slurm-epilog-scripts`, `--add-slurm-node-sets`, `--add-slurm-partitions`, `--add-slurm-prolog-scripts`, `--add-spot-instances`, `--add-storage-buckets`, `--description`, `--remove-filestore-instances`, `--remove-flex-start-instances`, `--remove-labels`, `--remove-lustre-instances`, `--remove-on-demand-instances`, `--remove-reserved-instances`, `--remove-slurm-epilog-scripts`, `--remove-slurm-node-sets`, `--remove-slurm-partitions`, `--remove-slurm-prolog-scripts`, `--remove-spot-instances`, `--remove-storage-buckets`, `--slurm-default-partition`, `--update-slurm-login-node`, `--update-slurm-node-sets`, `--update-slurm-partitions` | `--config`, `--update-mask` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by` |  |
| `operations describe` | Full | `--location` |  |  |

### gcloud colab

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `executions create` | Partial | `--region` | `--async`, `--commit-sha`, `--dataform-repository-name`, `--direct-content`, `--display-name`, `--execution-timeout`, `--gcs-notebook-uri`, `--gcs-output-uri`, `--generation`, `--notebook-runtime-template`, `--service-account`, `--user-email` | `--config-file` |
| `executions delete` | Partial | `--region` | `--async` |  |
| `executions describe` | Full | `--region` |  |  |
| `executions list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--view` |
| `runtime-templates add-iam-policy-binding` | Full | `--member`, `--region`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `runtime-templates create` | Partial | `--region` | `--accelerator-count`, `--accelerator-type`, `--async`, `--description`, `--disk-size-gb`, `--disk-type`, `--display-name`, `--enable-euc`, `--enable-internet-access`, `--enable-secure-boot`, `--idle-shutdown-timeout`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--machine-type`, `--network`, `--network-tags`, `--runtime-template-id`, `--subnetwork`, `--subnetwork-region` | `--config-file` |
| `runtime-templates delete` | Partial | `--region` | `--async` |  |
| `runtime-templates describe` | Full | `--region` |  |  |
| `runtime-templates get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `runtime-templates list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `runtime-templates remove-iam-policy-binding` | Full | `--member`, `--region`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `runtime-templates set-iam-policy` | Full | `--region` |  |  |
| `runtimes create` | Partial | `--region` | `--async`, `--description`, `--display-name`, `--labels`, `--runtime-id`, `--runtime-template`, `--runtime-user` | `--config-file` |
| `runtimes delete` | Partial | `--region` | `--async` |  |
| `runtimes describe` | Full | `--region` |  |  |
| `runtimes list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by`, `--read-mask` |
| `runtimes start` | Partial | `--region` | `--async` |  |
| `runtimes stop` | Partial | `--region` | `--async` |  |
| `runtimes upgrade` | Partial | `--region` | `--async` | `--version-id` |
| `schedules create` | Partial | `--region` | `--commit-sha`, `--cron-schedule`, `--dataform-repository-name`, `--display-name`, `--enable-queueing`, `--end-time`, `--execution-display-name`, `--execution-timeout`, `--gcs-notebook-uri`, `--gcs-output-uri`, `--generation`, `--max-concurrent-runs`, `--max-runs`, `--notebook-runtime-template`, `--service-account`, `--start-time`, `--user-email` | `--config-file` |
| `schedules delete` | Partial | `--region` | `--async` |  |
| `schedules describe` | Full | `--region` |  |  |
| `schedules list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `schedules pause` | Full | `--region` |  |  |
| `schedules resume` | Partial | `--region` | `--enable-catch-up` |  |
| `schedules update` | Partial | `--region` | `--cron-schedule`, `--display-name`, `--enable-queueing`, `--end-time`, `--max-concurrent-runs`, `--max-runs`, `--start-time` | `--config-file`, `--update-mask` |

### gcloud compliance-manager

**Stub:** `cloud-control-deployments describe`, `cloud-control-deployments list`, `cloud-controls create`, `cloud-controls delete`, `cloud-controls describe`, `cloud-controls list`, `framework-deployments create`, `framework-deployments delete`, `framework-deployments describe`, `framework-deployments list`, `framework-deployments update`, `frameworks create`, `frameworks delete`, `frameworks describe`, `frameworks list`, `frameworks update`, `operations describe`, `operations list`

**Missing:** `operations cancel`, `operations delete`, `operations wait`

### gcloud components

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `repositories add` | Full |  |  |  |
| `repositories list` | Partial | `--filter` | `--limit`, `--sort-by` |  |
| `repositories remove` | Partial |  | `--all` |  |

**Stub:** `install`, `list`, `reinstall`, `remove`, `update`

### gcloud composer

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `environments check-upgrade` | Partial | `--image-version`, `--location` | `--airflow-version`, `--async` |  |
| `environments create` | Partial | `--location`, `--zone` | `--airflow-configs`, `--airflow-database-retention-days`, `--airflow-version`, `--async`, `--cloud-sql-ipv4-cidr`, `--cloud-sql-machine-type`, `--cloud-sql-preferred-zone`, `--cluster-ipv4-cidr`, `--cluster-secondary-range-name`, `--composer-internal-ipv4-cidr-block`, `--composer-network-ipv4-cidr`, `--connection-subnetwork`, `--connection-type`, `--dag-processor-count`, `--dag-processor-cpu`, `--dag-processor-memory`, `--dag-processor-storage`, `--disable-cloud-data-lineage-integration`, `--disable-logs-in-cloud-logging-only`, `--disable-private-builds-only`, `--disable-private-environment`, `--disk-size`, `--enable-cloud-data-lineage-integration`, `--enable-high-resilience`, `--enable-ip-alias`, `--enable-ip-masq-agent`, `--enable-logs-in-cloud-logging-only`, `--enable-master-authorized-networks`, `--enable-private-builds-only`, `--enable-private-endpoint`, `--enable-private-environment`, `--enable-privately-used-public-ips`, `--enable-scheduled-snapshot-creation`, `--enable-triggerer`, `--env-variables`, `--environment-size`, `--image-version`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--machine-type`, `--maintenance-window-end`, `--maintenance-window-recurrence`, `--maintenance-window-start`, `--master-authorized-networks`, `--master-ipv4-cidr`, `--max-workers`, `--min-workers`, `--network`, `--network-attachment`, `--node-count`, `--oauth-scopes`, `--python-version`, `--scheduler-count`, `--scheduler-cpu`, `--scheduler-memory`, `--scheduler-storage`, `--service-account`, `--services-ipv4-cidr`, `--services-secondary-range-name`, `--snapshot-creation-schedule`, `--snapshot-location`, `--snapshot-schedule-timezone`, `--storage-bucket`, `--subnetwork`, `--support-web-server-plugins`, `--tags`, `--triggerer-count`, `--triggerer-cpu`, `--triggerer-memory`, `--web-server-allow-all`, `--web-server-allow-ip`, `--web-server-cpu`, `--web-server-deny-all`, `--web-server-ipv4-cidr`, `--web-server-machine-type`, `--web-server-memory`, `--web-server-storage`, `--worker-cpu`, `--worker-memory`, `--worker-storage` | `--config-file`, `--enable-development-mode` |
| `environments database-failover` | Partial | `--location` | `--async` |  |
| `environments delete` | Partial | `--location` | `--async` |  |
| `environments describe` | Full | `--location` |  |  |
| `environments fetch-database-properties` | Full | `--location` |  |  |
| `environments list` | Partial | `--filter`, `--limit`, `--locations`, `--page-size` | `--sort-by`, `--uri` |  |
| `environments list-packages` | Full | `--location`, `--tree` |  | `--timeout` |
| `environments list-upgrades` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `environments list-workloads` | Full | `--location` |  | `--page-size` |
| `environments restart-web-server` | Partial | `--location` | `--async` |  |
| `environments run` | Full | `--location` |  | `--parameters`, `--timeout` |
| `environments snapshots load` | Partial | `--location`, `--skip-gcs-data-copying`, `--skip-pypi-packages-installation`, `--snapshot-path` | `--async`, `--skip-airflow-overrides-setting`, `--skip-environment-variables-setting` | `--skip-airflow-overrides`, `--skip-environment-variables` |
| `environments snapshots save` | Partial | `--location`, `--snapshot-location` | `--async` |  |
| `environments storage dags delete` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments storage dags export` | Partial | `--destination`, `--environment`, `--location` | `--source` | `--subdir` |
| `environments storage dags import` | Full | `--destination`, `--environment`, `--location`, `--source` |  | `--subdir` |
| `environments storage dags list` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments storage data delete` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments storage data export` | Partial | `--destination`, `--environment`, `--location` | `--source` | `--subdir` |
| `environments storage data import` | Full | `--destination`, `--environment`, `--location`, `--source` |  | `--subdir` |
| `environments storage data list` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments storage plugins delete` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments storage plugins export` | Partial | `--destination`, `--environment`, `--location` | `--source` | `--subdir` |
| `environments storage plugins import` | Full | `--destination`, `--environment`, `--location`, `--source` |  | `--subdir` |
| `environments storage plugins list` | Full | `--environment`, `--location` |  | `--subdir` |
| `environments update` | Partial | `--location`, `--rollback-image-version` | `--airflow-database-retention-days`, `--airflow-version`, `--async`, `--clear-airflow-configs`, `--clear-env-variables`, `--clear-labels`, `--clear-maintenance-window`, `--clear-pypi-packages`, `--cloud-sql-machine-type`, `--dag-processor-count`, `--dag-processor-cpu`, `--dag-processor-memory`, `--dag-processor-storage`, `--disable-cloud-data-lineage-integration`, `--disable-high-resilience`, `--disable-logs-in-cloud-logging-only`, `--disable-master-authorized-networks`, `--disable-private-builds-only`, `--disable-private-environment`, `--disable-scheduled-snapshot-creation`, `--disable-triggerer`, `--disable-vpc-connectivity`, `--enable-cloud-data-lineage-integration`, `--enable-high-resilience`, `--enable-logs-in-cloud-logging-only`, `--enable-master-authorized-networks`, `--enable-private-builds-only`, `--enable-private-environment`, `--enable-scheduled-snapshot-creation`, `--enable-triggerer`, `--environment-size`, `--image-version`, `--maintenance-window-end`, `--maintenance-window-recurrence`, `--maintenance-window-start`, `--master-authorized-networks`, `--max-workers`, `--min-workers`, `--network`, `--network-attachment`, `--node-count`, `--remove-airflow-configs`, `--remove-env-variables`, `--remove-labels`, `--remove-pypi-packages`, `--scheduler-count`, `--scheduler-cpu`, `--scheduler-memory`, `--scheduler-storage`, `--snapshot-creation-schedule`, `--snapshot-location`, `--snapshot-schedule-timezone`, `--subnetwork`, `--support-web-server-plugins`, `--triggerer-count`, `--triggerer-cpu`, `--triggerer-memory`, `--update-airflow-configs`, `--update-env-variables`, `--update-labels`, `--update-pypi-package`, `--update-pypi-packages-from-file`, `--update-web-server-allow-ip`, `--web-server-allow-all`, `--web-server-cpu`, `--web-server-deny-all`, `--web-server-machine-type`, `--web-server-memory`, `--web-server-storage`, `--worker-cpu`, `--worker-memory`, `--worker-storage` | `--config-file`, `--update-mask` |
| `environments user-workloads-config-maps create` | Partial | `--environment`, `--location` | `--config-map-file-path` | `--config-file` |
| `environments user-workloads-config-maps delete` | Full | `--environment`, `--location` |  |  |
| `environments user-workloads-config-maps describe` | Full | `--environment`, `--location` |  |  |
| `environments user-workloads-config-maps list` | Full | `--environment`, `--location` |  | `--page-size` |
| `environments user-workloads-config-maps update` | Partial | `--environment`, `--location` | `--config-map-file-path` | `--config-file` |
| `environments user-workloads-secrets create` | Partial | `--environment`, `--location` | `--secret-file-path` | `--config-file` |
| `environments user-workloads-secrets delete` | Full | `--environment`, `--location` |  |  |
| `environments user-workloads-secrets describe` | Full | `--environment`, `--location` |  |  |
| `environments user-workloads-secrets list` | Full | `--environment`, `--location` |  | `--page-size` |
| `environments user-workloads-secrets update` | Partial | `--environment`, `--location` | `--secret-file-path` | `--config-file` |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--locations`, `--sort-by`, `--uri` | `--location` |
| `operations wait` | Full | `--location` |  | `--timeout` |

### gcloud compute

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `addresses create` | Partial | `--addresses`, `--description`, `--global`, `--network`, `--network-tier`, `--purpose`, `--region`, `--subnet` | `--endpoint-type`, `--internal-range`, `--ip-collection`, `--ip-version`, `--network-attachment`, `--prefix-length`, `--service-class-id` | `--address-type`, `--async` |
| `addresses delete` | Partial | `--region` | `--global` |  |
| `addresses describe` | Partial | `--region` | `--global` |  |
| `addresses list` | Partial | `--filter`, `--uri` | `--global`, `--limit`, `--page-size`, `--regexp`, `--regions`, `--sort-by` |  |
| `backend-services list` | Partial | `--filter`, `--global`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `disks describe` | Full | `--region`, `--zone` |  |  |
| `disks list` | Partial | `--filter`, `--regions`, `--uri`, `--zones` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `disks resize` | Full | `--region`, `--size`, `--zone` |  | `--async` |
| `firewall-rules describe` | Full |  |  |  |
| `firewall-rules list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `forwarding-rules create` | Partial | `--address`, `--ip-protocol`, `--port-range`, `--region`, `--target-pool` | `--address-region`, `--allow-global-access`, `--allow-psc-global-access`, `--backend-service`, `--backend-service-region`, `--description`, `--disable-automate-dns-zone`, `--global`, `--global-address`, `--global-backend-service`, `--global-ip-collection`, `--global-target-http-proxy`, `--global-target-https-proxy`, `--global-target-tcp-proxy`, `--ip-addresses`, `--ip-collection`, `--ip-collection-region`, `--ip-version`, `--is-mirroring-collector`, `--load-balancing-scheme`, `--metadata-filter`, `--network`, `--network-tier`, `--ports`, `--service-directory-registration`, `--service-label`, `--source-ip-ranges`, `--subnet`, `--subnet-region`, `--target-google-apis-bundle`, `--target-grpc-proxy`, `--target-http-proxy`, `--target-http-proxy-region`, `--target-https-proxy`, `--target-https-proxy-region`, `--target-instance`, `--target-instance-zone`, `--target-pool-region`, `--target-service-attachment`, `--target-service-attachment-region`, `--target-ssl-proxy`, `--target-tcp-proxy`, `--target-tcp-proxy-region`, `--target-vpn-gateway`, `--target-vpn-gateway-region` |  |
| `forwarding-rules delete` | Partial | `--region` | `--global` |  |
| `forwarding-rules describe` | Partial | `--region` | `--global`, `--view` |  |
| `forwarding-rules list` | Partial | `--filter`, `--uri` | `--global`, `--limit`, `--page-size`, `--regexp`, `--regions`, `--sort-by` |  |
| `health-checks list` | Partial | `--filter`, `--global`, `--regions`, `--uri` | `--limit`, `--page-size`, `--protocol`, `--regexp`, `--sort-by` |  |
| `image-views describe` | Full | `--region` |  |  |
| `image-views list` | Partial | `--filter`, `--preview-images`, `--region`, `--show-deprecated`, `--standard-images`, `--uri` | `--endpoint-mode`, `--limit`, `--page-size`, `--regexp`, `--sort-by` | `--no-standard-images` |
| `images list` | Partial | `--filter`, `--preview-images`, `--show-deprecated`, `--standard-images`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` | `--no-standard-images` |
| `instance-groups managed create` | Partial | `--region`, `--size`, `--template`, `--zone` | `--action-on-vm-failed-health-check`, `--base-instance-name`, `--default-action-on-vm-failure`, `--description`, `--force-update-on-repair`, `--health-check`, `--http-health-check`, `--https-health-check`, `--initial-delay`, `--instance-flexibility-policy`, `--instance-redistribution-type`, `--instance-selection`, `--instance-selection-machine-types`, `--list-managed-instances-results`, `--on-repair-allow-changing-zone`, `--standby-policy-initial-delay`, `--standby-policy-mode`, `--stateful-disk`, `--stateful-external-ip`, `--stateful-internal-ip`, `--stopped-size`, `--suspended-size`, `--target-distribution-shape`, `--target-pool`, `--target-size-policy-mode`, `--update-policy-max-surge`, `--update-policy-max-unavailable`, `--update-policy-minimal-action`, `--update-policy-most-disruptive-action`, `--update-policy-replacement-method`, `--update-policy-type`, `--workload-policy`, `--zones` |  |
| `instance-groups managed delete` | Partial | `--no-graceful-shutdown`, `--region`, `--zone` | `--async` |  |
| `instance-groups managed describe` | Full | `--region`, `--zone` |  |  |
| `instance-groups managed list` | Partial | `--filter`, `--regions`, `--uri`, `--zones` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `instance-groups managed list-instances` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--zone` | `--no-color`, `--sort-by`, `--uri` |  |
| `instance-groups managed recreate-instances` | Full | `--instances`, `--no-graceful-shutdown`, `--region`, `--zone` |  |  |
| `instance-groups managed resize` | Full | `--region`, `--size`, `--zone` |  |  |
| `instance-groups managed set-autoscaling` | Partial | `--max-num-replicas`, `--min-num-replicas`, `--region`, `--target-cpu-utilization`, `--zone` | `--cool-down-period`, `--cpu-utilization-predictive-method`, `--custom-metric-utilization`, `--description`, `--mode`, `--remove-stackdriver-metric`, `--scale-based-on-cpu`, `--scale-based-on-load-balancing`, `--scale-in-control`, `--schedule-cron`, `--schedule-description`, `--schedule-duration-sec`, `--schedule-min-required-replicas`, `--schedule-time-zone`, `--set-schedule`, `--stabilization-period`, `--stackdriver-metric-filter`, `--stackdriver-metric-single-instance-assignment`, `--stackdriver-metric-utilization-target`, `--stackdriver-metric-utilization-target-type`, `--target-load-balancing-utilization`, `--update-stackdriver-metric` |  |
| `instance-groups managed set-instance-template` | Full | `--region`, `--template`, `--zone` |  |  |
| `instance-groups managed stop-autoscaling` | Full | `--region`, `--zone` |  |  |
| `instance-groups managed update` | Partial | `--region`, `--template`, `--zone` | `--action-on-vm-failed-health-check`, `--clear-autohealing`, `--default-action-on-vm-failure`, `--description`, `--force-update-on-repair`, `--health-check`, `--http-health-check`, `--https-health-check`, `--initial-delay`, `--instance-flexibility-policy`, `--instance-redistribution-type`, `--instance-selection`, `--instance-selection-machine-types`, `--list-managed-instances-results`, `--on-repair-allow-changing-zone`, `--remove-instance-selections`, `--remove-instance-selections-all`, `--remove-stateful-disks`, `--remove-stateful-external-ips`, `--remove-stateful-internal-ips`, `--remove-workload-policy`, `--size`, `--standby-policy-initial-delay`, `--standby-policy-mode`, `--stateful-disk`, `--stateful-external-ip`, `--stateful-internal-ip`, `--stopped-size`, `--suspended-size`, `--target-distribution-shape`, `--update-policy-max-surge`, `--update-policy-max-unavailable`, `--update-policy-minimal-action`, `--update-policy-most-disruptive-action`, `--update-policy-replacement-method`, `--update-policy-type`, `--workload-policy` |  |
| `instance-groups unmanaged add-instances` | Full | `--instances`, `--zone` |  |  |
| `instance-groups unmanaged create` | Full | `--description`, `--zone` |  |  |
| `instance-groups unmanaged delete` | Full | `--zone` |  |  |
| `instance-groups unmanaged describe` | Full | `--zone` |  |  |
| `instance-groups unmanaged get-named-ports` | Partial | `--filter`, `--zone` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instance-groups unmanaged list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by`, `--zones` |  |
| `instance-groups unmanaged list-instances` | Partial | `--filter`, `--zone` | `--limit`, `--page-size`, `--regexp`, `--sort-by`, `--uri` |  |
| `instance-groups unmanaged remove-instances` | Full | `--instances`, `--zone` |  |  |
| `instance-groups unmanaged set-named-ports` | Full | `--named-ports`, `--zone` |  |  |
| `instance-templates describe` | Partial | `--region` | `--global` |  |
| `instance-templates export` | Partial | `--destination`, `--global`, `--region` | `--endpoint-mode` |  |
| `instance-templates import` | Partial | `--global`, `--region`, `--source` | `--endpoint-mode` |  |
| `instance-templates list` | Partial | `--filter`, `--global`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `instances add-labels` | Full | `--labels`, `--zone` |  |  |
| `instances add-metadata` | Full | `--metadata`, `--metadata-from-file`, `--zone` |  |  |
| `instances add-tags` | Full | `--tags`, `--zone` |  |  |
| `instances attach-disk` | Partial | `--device-name`, `--disk`, `--mode`, `--zone` | `--boot`, `--csek-key-file`, `--disk-scope`, `--force-attach`, `--interface` |  |
| `instances create` | Partial | `--accelerator`, `--address`, `--async`, `--boot-disk-size`, `--boot-disk-type`, `--can-ip-forward`, `--create-disk`, `--deletion-protection`, `--disk`, `--image-family`, `--image-project`, `--labels`, `--machine-type`, `--metadata`, `--metadata-from-file`, `--min-cpu-platform`, `--network`, `--no-address`, `--preemptible`, `--private-network-ip`, `--provisioning-model`, `--scopes`, `--service-account`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--subnet`, `--tags`, `--zone` | `--availability-domain`, `--boot-disk-auto-delete`, `--boot-disk-device-name`, `--boot-disk-interface`, `--boot-disk-kms-key`, `--boot-disk-kms-keyring`, `--boot-disk-kms-location`, `--boot-disk-kms-project`, `--boot-disk-provisioned-iops`, `--boot-disk-provisioned-throughput`, `--confidential-compute`, `--confidential-compute-type`, `--csek-key-file`, `--custom-cpu`, `--custom-extensions`, `--custom-memory`, `--custom-vm-type`, `--description`, `--discard-local-ssds-at-termination-timestamp`, `--enable-display-device`, `--enable-nested-virtualization`, `--enable-uefi-networking`, `--erase-windows-vss-signature`, `--expose-host-topology`, `--external-ipv6-address`, `--external-ipv6-prefix-length`, `--graceful-shutdown`, `--graceful-shutdown-max-duration`, `--host-error-timeout-seconds`, `--hostname`, `--identity`, `--identity-certificate`, `--identity-type`, `--image`, `--image-family-scope`, `--instance-kms-key`, `--instance-kms-keyring`, `--instance-kms-location`, `--instance-kms-project`, `--instance-termination-action`, `--internal-ipv6-address`, `--internal-ipv6-prefix-length`, `--ipv6-network-tier`, `--ipv6-public-ptr-domain`, `--key-revocation-action-type`, `--local-ssd`, `--local-ssd-encryption-mode`, `--local-ssd-recovery-timeout`, `--maintenance-policy`, `--max-run-duration`, `--min-node-cpu`, `--network-interface`, `--network-performance-configs`, `--network-tier`, `--no-public-ptr`, `--no-public-ptr-domain`, `--no-scopes`, `--no-service-account`, `--node`, `--node-affinity-file`, `--node-group`, `--node-project`, `--performance-monitoring-unit`, `--preemption-notice-duration`, `--private-ipv6-google-access-type`, `--public-ptr`, `--public-ptr-domain`, `--request-valid-for-duration`, `--require-csek-key-create`, `--reservation`, `--reservation-affinity`, `--resource-manager-tags`, `--resource-policies`, `--restart-on-failure`, `--skip-guest-os-shutdown`, `--source-instance-template`, `--source-machine-image`, `--source-machine-image-csek-key-file`, `--source-snapshot`, `--stack-type`, `--svsm-config`, `--termination-time`, `--threads-per-core`, `--turbo-mode`, `--visible-core-count` |  |
| `instances delete` | Partial | `--delete-disks`, `--keep-disks`, `--zone` | `--no-graceful-shutdown` | `--async` |
| `instances describe` | Full | `--zone` |  |  |
| `instances detach-disk` | Partial | `--disk`, `--zone` | `--device-name`, `--disk-scope` |  |
| `instances get-serial-port-output` | Full | `--port`, `--start`, `--zone` |  |  |
| `instances list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by`, `--zones` |  |
| `instances remove-labels` | Full | `--all`, `--labels`, `--zone` |  |  |
| `instances remove-metadata` | Full | `--all`, `--keys`, `--zone` |  |  |
| `instances remove-tags` | Full | `--all`, `--tags`, `--zone` |  |  |
| `instances reset` | Full | `--zone` |  | `--async` |
| `instances resume` | Full | `--async`, `--zone` |  |  |
| `instances set-disk-auto-delete` | Partial | `--auto-delete`, `--disk`, `--zone` | `--device-name` | `--no-auto-delete` |
| `instances set-machine-type` | Partial | `--machine-type`, `--zone` | `--custom-cpu`, `--custom-extensions`, `--custom-memory`, `--custom-vm-type` |  |
| `instances set-scheduling` | Partial | `--maintenance-policy`, `--restart-on-failure`, `--zone` | `--clear-discard-local-ssds-at-termination-timestamp`, `--clear-instance-termination-action`, `--clear-max-run-duration`, `--clear-min-node-cpu`, `--clear-node-affinities`, `--clear-termination-time`, `--discard-local-ssds-at-termination-timestamp`, `--graceful-shutdown`, `--graceful-shutdown-max-duration`, `--host-error-timeout-seconds`, `--instance-termination-action`, `--local-ssd-recovery-timeout`, `--max-run-duration`, `--min-node-cpu`, `--node`, `--node-affinity-file`, `--node-group`, `--preemptible`, `--preemption-notice-duration`, `--provisioning-model`, `--skip-guest-os-shutdown`, `--termination-time` | `--no-restart-on-failure` |
| `instances start` | Partial | `--async`, `--zone` | `--csek-key-file` |  |
| `instances stop` | Partial | `--async`, `--discard-local-ssd`, `--zone` | `--no-graceful-shutdown` |  |
| `instances suspend` | Partial | `--async`, `--zone` | `--discard-local-ssd` |  |
| `instances update` | Partial | `--deletion-protection`, `--remove-labels`, `--update-labels`, `--zone` | `--clear-labels`, `--clear-node-affinities`, `--enable-display-device`, `--expose-host-topology`, `--graceful-shutdown`, `--graceful-shutdown-max-duration`, `--identity`, `--identity-certificate`, `--identity-type`, `--min-cpu-platform`, `--most-disruptive-allowed-action`, `--node`, `--node-affinity-file`, `--node-group`, `--shielded-integrity-monitoring`, `--shielded-learn-integrity-policy`, `--shielded-secure-boot`, `--shielded-vtpm` | `--no-deletion-protection` |
| `machine-types describe` | Full | `--zone` |  |  |
| `machine-types list` | Partial | `--filter`, `--uri`, `--zones` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `networks describe` | Full |  |  |  |
| `networks list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `networks subnets describe` | Full | `--region`, `--view` |  |  |
| `networks subnets list` | Partial | `--filter`, `--network`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by`, `--view` |  |
| `project-info add-metadata` | Full | `--metadata`, `--metadata-from-file` |  |  |
| `project-info describe` | Full |  |  |  |
| `project-info remove-metadata` | Full | `--all`, `--keys` |  |  |
| `project-views describe` | Full | `--region` |  |  |
| `routers list` | Partial | `--filter`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `scp` | Partial | `--compress`, `--dry-run`, `--internal-ip`, `--plain`, `--port`, `--recurse`, `--scp-flag`, `--ssh-key-file`, `--strict-host-key-checking`, `--tunnel-through-iap`, `--zone` | `--dest-group`, `--force-key-file-overwrite`, `--network`, `--region`, `--ssh-key-expiration`, `--ssh-key-expire-after` |  |
| `snapshots list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `ssh` | Partial | `--command`, `--container`, `--dry-run`, `--force-key-file-overwrite`, `--internal-ip`, `--plain`, `--ssh-flag`, `--ssh-key-expiration`, `--ssh-key-expire-after`, `--ssh-key-file`, `--strict-host-key-checking`, `--troubleshoot`, `--tunnel-through-iap`, `--zone` | `--dest-group`, `--network`, `--region` |  |
| `ssl-certificates list` | Partial | `--filter`, `--global`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |
| `url-maps list` | Partial | `--filter`, `--global`, `--regions`, `--uri` | `--limit`, `--page-size`, `--regexp`, `--sort-by` |  |

**Stub:** `accelerator-types describe`, `accelerator-types list`, `backend-buckets describe`, `backend-buckets list`, `backend-services describe`, `commitments describe`, `commitments list`, `composite-health-checks describe`, `composite-health-checks list`, `config-ssh`, `disk-types describe`, `disk-types list`, `external-vpn-gateways describe`, `external-vpn-gateways list`, `firewall-policies describe`, `firewall-policies list`, `future-reservations describe`, `future-reservations list`, `global-vm-extension-policies describe`, `global-vm-extension-policies list`, `health-aggregation-policies describe`, `health-aggregation-policies list`, `health-checks describe`, `health-sources describe`, `health-sources list`, `http-health-checks describe`, `http-health-checks list`, `https-health-checks describe`, `https-health-checks list`, `images describe`, `instant-snapshot-groups describe`, `instant-snapshot-groups list`, `instant-snapshots describe`, `instant-snapshots list`, `interconnects describe`, `interconnects list`, `machine-images describe`, `machine-images list`, `network-attachments describe`, `network-attachments list`, `network-edge-security-services describe`, `network-edge-security-services list`, `network-endpoint-groups describe`, `network-endpoint-groups list`, `network-firewall-policies describe`, `network-firewall-policies list`, `network-profiles describe`, `network-profiles list`, `operations describe`, `operations list`, `org-security-policies describe`, `org-security-policies list`, `packet-mirrorings describe`, `packet-mirrorings list`, `preview-features describe`, `preview-features list`, `project-zonal-metadata describe`, `public-advertised-prefixes describe`, `public-advertised-prefixes list`, `public-delegated-prefixes describe`, `public-delegated-prefixes list`, `regions describe`, `regions list`, `reservations describe`, `reservations list`, `reset-windows-password`, `resource-policies describe`, `resource-policies list`, `rollout-plans describe`, `rollout-plans list`, `rollouts describe`, `rollouts list`, `routers describe`, `routes describe`, `routes list`, `security-policies describe`, `security-policies list`, `service-attachments describe`, `service-attachments list`, `sign-url`, `snapshot-settings describe`, `snapshots describe`, `ssl-certificates describe`, `ssl-policies describe`, `ssl-policies list`, `start-iap-tunnel`, `storage-pool-types describe`, `storage-pool-types list`, `storage-pools describe`, `storage-pools list`, `target-grpc-proxies describe`, `target-grpc-proxies list`, `target-http-proxies describe`, `target-http-proxies list`, `target-https-proxies describe`, `target-https-proxies list`, `target-instances describe`, `target-instances list`, `target-pools describe`, `target-pools list`, `target-ssl-proxies describe`, `target-ssl-proxies list`, `target-tcp-proxies describe`, `target-tcp-proxies list`, `target-vpn-gateways describe`, `target-vpn-gateways list`, `url-maps describe`, `vpn-gateways describe`, `vpn-gateways list`, `vpn-tunnels describe`, `vpn-tunnels list`, `zone-vm-extension-policies describe`, `zone-vm-extension-policies list`, `zones describe`, `zones list`

**Missing:** `addresses move`, `addresses update`, `advice calendar-mode`, `advice capacity`, `advice capacity-history`, `backend-buckets add-iam-policy-binding`, `backend-buckets add-signed-url-key`, `backend-buckets create`, `backend-buckets delete`, `backend-buckets delete-signed-url-key`, `backend-buckets get-iam-policy`, `backend-buckets remove-iam-policy-binding`, `backend-buckets set-iam-policy`, `backend-buckets test-iam-permissions`, `backend-buckets update`, `backend-services add-backend`, `backend-services add-iam-policy-binding`, `backend-services add-service-bindings`, `backend-services add-signed-url-key`, `backend-services create`, `backend-services delete`, `backend-services delete-signed-url-key`, `backend-services edit`, `backend-services export`, `backend-services get-health`, `backend-services get-iam-policy`, `backend-services import`, `backend-services list-usable`, `backend-services remove-backend`, `backend-services remove-iam-policy-binding`, `backend-services remove-service-bindings`, `backend-services set-iam-policy`, `backend-services test-iam-permissions`, `backend-services update`, `backend-services update-backend`, `commitments create`, `commitments create-license`, `commitments update`, `composite-health-checks create`, `composite-health-checks delete`, `composite-health-checks get-health`, `composite-health-checks test-iam-permissions`, `composite-health-checks update`, `connect-to-serial-port`, `copy-files`, `diagnose export-logs`, `diagnose routes`, `disks add-iam-policy-binding`, `disks add-labels`, `disks add-resource-policies`, `disks bulk create`, `disks bulk set-labels`, `disks convert`, `disks create`, `disks delete`, `disks get-iam-policy`, `disks move`, `disks remove-iam-policy-binding`, `disks remove-labels`, `disks remove-resource-policies`, `disks set-iam-policy`, `disks snapshot`, `disks start-async-replication`, `disks stop-async-replication`, `disks stop-group-async-replication`, `disks test-iam-permissions`, `disks update`, `disks update-kms-key`, `external-vpn-gateways create`, `external-vpn-gateways delete`, `external-vpn-gateways test-iam-permissions`, `external-vpn-gateways update`, `firewall-policies associations create`, `firewall-policies associations delete`, `firewall-policies associations list`, `firewall-policies clone-rules`, `firewall-policies create`, `firewall-policies delete`, `firewall-policies export-rules`, `firewall-policies get-iam-policy`, `firewall-policies import-rules`, `firewall-policies list-rules`, `firewall-policies move`, `firewall-policies rules create`, `firewall-policies rules delete`, `firewall-policies rules describe`, `firewall-policies rules update`, `firewall-policies set-iam-policy`, `firewall-policies test-iam-permissions`, `firewall-policies update`, `firewall-rules create`, `firewall-rules delete`, `firewall-rules update`, `forwarding-rules export`, `forwarding-rules import`, `forwarding-rules set-target`, `forwarding-rules update`, `future-reservations cancel`, `future-reservations create`, `future-reservations delete`, `future-reservations update`, `global-vm-extension-policies create`, `global-vm-extension-policies delete`, `global-vm-extension-policies update`, `health-aggregation-policies create`, `health-aggregation-policies delete`, `health-aggregation-policies update`, `health-checks create grpc`, `health-checks create grpc-with-tls`, `health-checks create http`, `health-checks create http2`, `health-checks create https`, `health-checks create ssl`, `health-checks create tcp`, `health-checks delete`, `health-checks test-iam-permissions`, `health-checks update grpc`, `health-checks update grpc-with-tls`, `health-checks update http`, `health-checks update http2`, `health-checks update https`, `health-checks update ssl`, `health-checks update tcp`, `health-sources create`, `health-sources delete`, `health-sources get-health`, `health-sources test-iam-permissions`, `health-sources update`, `hosts describe`, `hosts get-version`, `hosts list`, `http-health-checks create`, `http-health-checks delete`, `http-health-checks test-iam-permissions`, `http-health-checks update`, `https-health-checks create`, `https-health-checks delete`, `https-health-checks update`, `images add-iam-policy-binding`, `images add-labels`, `images create`, `images delete`, `images deprecate`, `images describe-from-family`, `images export`, `images get-iam-policy`, `images import`, `images remove-iam-policy-binding`, `images remove-labels`, `images set-iam-policy`, `images test-iam-permissions`, `images update`, `instance-groups describe`, `instance-groups get-named-ports`, `instance-groups list`, `instance-groups list-instances`, `instance-groups managed abandon-instances`, `instance-groups managed all-instances-config delete`, `instance-groups managed all-instances-config update`, `instance-groups managed create-instance`, `instance-groups managed delete-instances`, `instance-groups managed describe-instance`, `instance-groups managed get-named-ports`, `instance-groups managed instance-configs create`, `instance-groups managed instance-configs delete`, `instance-groups managed instance-configs list`, `instance-groups managed instance-configs update`, `instance-groups managed list-errors`, `instance-groups managed resize-requests cancel`, `instance-groups managed resize-requests create`, `instance-groups managed resize-requests delete`, `instance-groups managed resize-requests describe`, `instance-groups managed resize-requests list`, `instance-groups managed resume-instances`, `instance-groups managed rolling-action replace`, `instance-groups managed rolling-action restart`, `instance-groups managed rolling-action start-update`, `instance-groups managed rolling-action stop-proactive-update`, `instance-groups managed set-named-ports`, `instance-groups managed set-target-pools`, `instance-groups managed start-instances`, `instance-groups managed stop-instances`, `instance-groups managed suspend-instances`, `instance-groups managed update-autoscaling`, `instance-groups managed update-instances`, `instance-groups managed wait-until`, `instance-groups managed wait-until-stable`, `instance-groups set-named-ports`, `instance-templates add-iam-policy-binding`, `instance-templates create`, `instance-templates create-with-container`, `instance-templates delete`, `instance-templates get-iam-policy`, `instance-templates remove-iam-policy-binding`, `instance-templates set-iam-policy`, `instance-templates test-iam-permissions`, `instances add-access-config`, `instances add-iam-policy-binding`, `instances add-resource-policies`, `instances bulk create`, `instances create-with-container`, `instances delete-access-config`, `instances export`, `instances get-guest-attributes`, `instances get-iam-policy`, `instances get-screenshot`, `instances get-shielded-identity`, `instances import`, `instances list-referrers`, `instances network-interfaces add`, `instances network-interfaces delete`, `instances network-interfaces get-effective-firewalls`, `instances network-interfaces update`, `instances ops-agents policies create`, `instances ops-agents policies delete`, `instances ops-agents policies describe`, `instances ops-agents policies list`, `instances ops-agents policies update`, `instances os-inventory describe`, `instances os-inventory list-instances`, `instances perform-maintenance`, `instances remove-iam-policy-binding`, `instances remove-resource-policies`, `instances report-host-as-faulty`, `instances send-diagnostic-interrupt`, `instances set-iam-policy`, `instances set-machine-resources`, `instances set-name`, `instances set-service-account`, `instances simulate-maintenance-event`, `instances tail-serial-port-output`, `instances test-iam-permissions`, `instances update-access-config`, `instances update-container`, `instances update-from-file`, `instant-snapshot-groups create`, `instant-snapshot-groups delete`, `instant-snapshot-groups set-iam-policy`, `instant-snapshot-groups test-iam-permissions`, `instant-snapshots add-labels`, `instant-snapshots create`, `instant-snapshots delete`, `instant-snapshots set-iam-policy`, `interconnects application-awareness configure-bandwidth-percentage-policy`, `interconnects application-awareness configure-shaper-average-percentage`, `interconnects application-awareness configure-strict-priority-policy`, `interconnects application-awareness delete`, `interconnects application-awareness get-config`, `interconnects application-awareness update`, `interconnects attachments dedicated create`, `interconnects attachments dedicated update`, `interconnects attachments delete`, `interconnects attachments describe`, `interconnects attachments groups add-members`, `interconnects attachments groups create`, `interconnects attachments groups delete`, `interconnects attachments groups describe`, `interconnects attachments groups get-operational-status`, `interconnects attachments groups list`, `interconnects attachments groups remove-members`, `interconnects attachments groups set-iam-policy`, `interconnects attachments groups test-iam-permissions`, `interconnects attachments groups update`, `interconnects attachments l2-forwarding add-mapping`, `interconnects attachments l2-forwarding create`, `interconnects attachments l2-forwarding describe-mapping`, `interconnects attachments l2-forwarding list-mapping`, `interconnects attachments l2-forwarding remove-mapping`, `interconnects attachments l2-forwarding update`, `interconnects attachments l2-forwarding update-mapping`, `interconnects attachments list`, `interconnects attachments partner create`, `interconnects attachments partner update`, `interconnects create`, `interconnects cross-site-networks create`, `interconnects cross-site-networks delete`, `interconnects cross-site-networks describe`, `interconnects cross-site-networks list`, `interconnects cross-site-networks update`, `interconnects delete`, `interconnects get-diagnostics`, `interconnects groups add-members`, `interconnects groups create`, `interconnects groups create-members`, `interconnects groups delete`, `interconnects groups describe`, `interconnects groups get-operational-status`, `interconnects groups list`, `interconnects groups remove-members`, `interconnects groups set-iam-policy`, `interconnects groups test-iam-permissions`, `interconnects groups update`, `interconnects locations describe`, `interconnects locations list`, `interconnects macsec add-key`, `interconnects macsec get-config`, `interconnects macsec remove-key`, `interconnects macsec update`, `interconnects macsec update-key`, `interconnects remote-locations describe`, `interconnects remote-locations list`, `interconnects set-name`, `interconnects update`, `interconnects wire-groups add-endpoint`, `interconnects wire-groups add-interconnect`, `interconnects wire-groups create`, `interconnects wire-groups delete`, `interconnects wire-groups describe`, `interconnects wire-groups list`, `interconnects wire-groups remove-endpoint`, `interconnects wire-groups remove-interconnect`, `interconnects wire-groups update`, `machine-images add-iam-policy-binding`, `machine-images create`, `machine-images delete`, `machine-images get-iam-policy`, `machine-images import`, `machine-images remove-iam-policy-binding`, `machine-images set-iam-policy`, `machine-images test-iam-permissions`, `managed-rulesets describe`, `managed-rulesets list`, `migration image-imports create`, `migration image-imports delete`, `migration image-imports describe`, `migration image-imports list`, `migration machine-image-imports create`, `migration machine-image-imports delete`, `migration machine-image-imports describe`, `migration machine-image-imports list`, `migration target-projects list`, `network-attachments create`, `network-attachments delete`, `network-attachments set-iam-policy`, `network-attachments test-iam-permissions`, `network-attachments update`, `network-edge-security-services create`, `network-edge-security-services delete`, `network-edge-security-services update`, `network-endpoint-groups create`, `network-endpoint-groups delete`, `network-endpoint-groups list-network-endpoints`, `network-endpoint-groups update`, `network-firewall-policies associations create`, `network-firewall-policies associations delete`, `network-firewall-policies associations update`, `network-firewall-policies clone-rules`, `network-firewall-policies create`, `network-firewall-policies delete`, `network-firewall-policies export-rules`, `network-firewall-policies get-effective-firewalls`, `network-firewall-policies get-iam-policy`, `network-firewall-policies import-rules`, `network-firewall-policies mirroring-rules create`, `network-firewall-policies mirroring-rules delete`, `network-firewall-policies mirroring-rules describe`, `network-firewall-policies mirroring-rules update`, `network-firewall-policies rules create`, `network-firewall-policies rules delete`, `network-firewall-policies rules describe`, `network-firewall-policies rules update`, `network-firewall-policies set-iam-policy`, `network-firewall-policies test-iam-permissions`, `network-firewall-policies update`, `networks create`, `networks delete`, `networks get-effective-firewalls`, `networks peerings cancel-request-delete`, `networks peerings create`, `networks peerings delete`, `networks peerings list`, `networks peerings list-routes`, `networks peerings request-delete`, `networks peerings update`, `networks subnets add-iam-policy-binding`, `networks subnets create`, `networks subnets delete`, `networks subnets expand-ip-range`, `networks subnets get-iam-policy`, `networks subnets list-usable`, `networks subnets remove-iam-policy-binding`, `networks subnets set-iam-policy`, `networks subnets test-iam-permissions`, `networks subnets update`, `networks update`, `networks vpc-access connectors create`, `networks vpc-access connectors delete`, `networks vpc-access connectors describe`, `networks vpc-access connectors list`, `networks vpc-access connectors update`, `networks vpc-access locations list`, `networks vpc-access operations describe`, `networks vpc-access operations list`, `org-security-policies associations create`, `org-security-policies associations delete`, `org-security-policies associations list`, `org-security-policies copy-rules`, `org-security-policies create`, `org-security-policies delete`, `org-security-policies list-rules`, `org-security-policies move`, `org-security-policies rules add-preconfig-waf-exclusion`, `org-security-policies rules create`, `org-security-policies rules delete`, `org-security-policies rules describe`, `org-security-policies rules remove-preconfig-waf-exclusion`, `org-security-policies rules update`, `org-security-policies update`, `os-config inventories describe`, `os-config inventories list`, `os-config os-policy-assignment-reports describe`, `os-config os-policy-assignment-reports list`, `os-config os-policy-assignments create`, `os-config os-policy-assignments delete`, `os-config os-policy-assignments describe`, `os-config os-policy-assignments list`, `os-config os-policy-assignments list-revisions`, `os-config os-policy-assignments operations cancel`, `os-config os-policy-assignments operations describe`, `os-config os-policy-assignments update`, `os-config patch-deployments create`, `os-config patch-deployments delete`, `os-config patch-deployments describe`, `os-config patch-deployments list`, `os-config patch-deployments pause`, `os-config patch-deployments resume`, `os-config patch-deployments update`, `os-config patch-jobs cancel`, `os-config patch-jobs describe`, `os-config patch-jobs execute`, `os-config patch-jobs list`, `os-config patch-jobs list-instance-details`, `os-config policy-orchestrators create`, `os-config policy-orchestrators delete`, `os-config policy-orchestrators describe`, `os-config policy-orchestrators list`, `os-config policy-orchestrators update`, `os-config project-feature-settings describe`, `os-config project-feature-settings update`, `os-config troubleshoot`, `os-config vulnerability-reports describe`, `os-config vulnerability-reports list`, `os-login describe-profile`, `os-login remove-profile`, `os-login ssh-keys add`, `os-login ssh-keys describe`, `os-login ssh-keys list`, `os-login ssh-keys remove`, `os-login ssh-keys update`, `packet-mirrorings create`, `packet-mirrorings delete`, `packet-mirrorings test-iam-permissions`, `packet-mirrorings update`, `preview-features update`, `project-info update`, `project-zonal-metadata add`, `project-zonal-metadata remove`, `public-advertised-prefixes create`, `public-advertised-prefixes delete`, `public-advertised-prefixes update`, `public-delegated-prefixes create`, `public-delegated-prefixes delegated-sub-prefixes create`, `public-delegated-prefixes delegated-sub-prefixes delete`, `public-delegated-prefixes delete`, `public-delegated-prefixes update`, `reservations add-iam-policy-binding`, `reservations blocks describe`, `reservations blocks list`, `reservations blocks perform-maintenance`, `reservations blocks set-iam-policy`, `reservations create`, `reservations delete`, `reservations get-iam-policy`, `reservations hosts describe`, `reservations hosts get-version`, `reservations hosts list`, `reservations perform-maintenance`, `reservations remove-iam-policy-binding`, `reservations set-iam-policy`, `reservations slots describe`, `reservations slots get-health`, `reservations slots get-version`, `reservations slots list`, `reservations sub-blocks describe`, `reservations sub-blocks get-version`, `reservations sub-blocks list`, `reservations sub-blocks perform-maintenance`, `reservations sub-blocks report-subblock-as-faulty`, `reservations sub-blocks set-iam-policy`, `reservations sub-blocks test-iam-permissions`, `reservations test-iam-permissions`, `reservations update`, `resource-policies create disk-consistency-group`, `resource-policies create group-placement`, `resource-policies create instance-schedule`, `resource-policies create snapshot-schedule`, `resource-policies create workload-policy`, `resource-policies delete`, `resource-policies get-iam-policy`, `resource-policies set-iam-policy`, `resource-policies test-iam-permissions`, `resource-policies update instance-schedule`, `resource-policies update snapshot-schedule`, `rollout-plans create`, `rollout-plans delete`, `rollouts cancel`, `rollouts delete`, `routers add-bgp-peer`, `routers add-interface`, `routers add-named-set`, `routers add-named-set-element`, `routers add-route-policy`, `routers add-route-policy-term`, `routers create`, `routers delete`, `routers download-named-set`, `routers download-route-policy`, `routers get-named-set`, `routers get-nat-ip-info`, `routers get-nat-mapping-info`, `routers get-route-policy`, `routers get-status`, `routers list-bgp-routes`, `routers list-named-sets`, `routers list-route-policies`, `routers nats create`, `routers nats delete`, `routers nats describe`, `routers nats list`, `routers nats rules create`, `routers nats rules delete`, `routers nats rules describe`, `routers nats rules list`, `routers nats rules update`, `routers nats update`, `routers remove-bgp-peer`, `routers remove-interface`, `routers remove-named-set`, `routers remove-named-set-element`, `routers remove-route-policy`, `routers remove-route-policy-term`, `routers update`, `routers update-bgp-peer`, `routers update-interface`, `routers update-route-policy-term`, `routers upload-named-set`, `routers upload-route-policy`, `routes create`, `routes delete`, `security-policies add-layer7-ddos-defense-threshold-config`, `security-policies add-user-defined-field`, `security-policies create`, `security-policies delete`, `security-policies export`, `security-policies import`, `security-policies list-preconfigured-expression-sets`, `security-policies remove-layer7-ddos-defense-threshold-config`, `security-policies remove-user-defined-field`, `security-policies rules add-preconfig-waf-exclusion`, `security-policies rules create`, `security-policies rules delete`, `security-policies rules describe`, `security-policies rules remove-preconfig-waf-exclusion`, `security-policies rules update`, `security-policies update`, `service-attachments create`, `service-attachments delete`, `service-attachments set-iam-policy`, `service-attachments update`, `shared-vpc associated-projects add`, `shared-vpc associated-projects list`, `shared-vpc associated-projects remove`, `shared-vpc disable`, `shared-vpc enable`, `shared-vpc get-host-project`, `shared-vpc list-associated-resources`, `shared-vpc organizations list-host-projects`, `snapshot-settings update`, `snapshots add-iam-policy-binding`, `snapshots add-labels`, `snapshots create`, `snapshots delete`, `snapshots get-iam-policy`, `snapshots remove-iam-policy-binding`, `snapshots remove-labels`, `snapshots set-iam-policy`, `snapshots test-iam-permissions`, `snapshots update`, `snapshots update-kms-key`, `sole-tenancy node-groups add-iam-policy-binding`, `sole-tenancy node-groups create`, `sole-tenancy node-groups delete`, `sole-tenancy node-groups describe`, `sole-tenancy node-groups get-iam-policy`, `sole-tenancy node-groups list`, `sole-tenancy node-groups list-nodes`, `sole-tenancy node-groups perform-maintenance`, `sole-tenancy node-groups remove-iam-policy-binding`, `sole-tenancy node-groups set-iam-policy`, `sole-tenancy node-groups simulate-maintenance-event`, `sole-tenancy node-groups test-iam-permissions`, `sole-tenancy node-groups update`, `sole-tenancy node-templates add-iam-policy-binding`, `sole-tenancy node-templates create`, `sole-tenancy node-templates delete`, `sole-tenancy node-templates describe`, `sole-tenancy node-templates get-iam-policy`, `sole-tenancy node-templates list`, `sole-tenancy node-templates remove-iam-policy-binding`, `sole-tenancy node-templates set-iam-policy`, `sole-tenancy node-templates test-iam-permissions`, `sole-tenancy node-types describe`, `sole-tenancy node-types list`, `ssl-certificates create`, `ssl-certificates delete`, `ssl-policies add-iam-policy-binding`, `ssl-policies create`, `ssl-policies delete`, `ssl-policies get-iam-policy`, `ssl-policies list-available-features`, `ssl-policies remove-iam-policy-binding`, `ssl-policies set-iam-policy`, `ssl-policies update`, `storage-pools create`, `storage-pools delete`, `storage-pools get-iam-policy`, `storage-pools list-disks`, `storage-pools set-iam-policy`, `storage-pools update`, `target-grpc-proxies create`, `target-grpc-proxies delete`, `target-http-proxies create`, `target-http-proxies delete`, `target-http-proxies export`, `target-http-proxies import`, `target-http-proxies update`, `target-https-proxies create`, `target-https-proxies delete`, `target-https-proxies export`, `target-https-proxies import`, `target-https-proxies set-quic-override`, `target-https-proxies update`, `target-instances create`, `target-instances delete`, `target-instances update`, `target-pools add-health-checks`, `target-pools add-instances`, `target-pools create`, `target-pools delete`, `target-pools get-health`, `target-pools remove-health-checks`, `target-pools remove-instances`, `target-pools set-backup`, `target-pools update`, `target-ssl-proxies create`, `target-ssl-proxies delete`, `target-ssl-proxies test-iam-permissions`, `target-ssl-proxies update`, `target-tcp-proxies create`, `target-tcp-proxies delete`, `target-tcp-proxies test-iam-permissions`, `target-tcp-proxies update`, `target-vpn-gateways create`, `target-vpn-gateways delete`, `tpus accelerator-types describe`, `tpus accelerator-types list`, `tpus locations describe`, `tpus locations list`, `tpus queued-resources create`, `tpus queued-resources delete`, `tpus queued-resources describe`, `tpus queued-resources list`, `tpus queued-resources reset`, `tpus queued-resources scp`, `tpus queued-resources ssh`, `tpus topologies list`, `tpus tpu-vm accelerator-types describe`, `tpus tpu-vm accelerator-types list`, `tpus tpu-vm create`, `tpus tpu-vm delete`, `tpus tpu-vm describe`, `tpus tpu-vm get-guest-attributes`, `tpus tpu-vm list`, `tpus tpu-vm scp`, `tpus tpu-vm service-identity create`, `tpus tpu-vm ssh`, `tpus tpu-vm start`, `tpus tpu-vm stop`, `tpus tpu-vm update`, `tpus tpu-vm versions describe`, `tpus tpu-vm versions list`, `tpus versions describe`, `tpus versions list`, `url-maps add-host-rule`, `url-maps add-path-matcher`, `url-maps create`, `url-maps delete`, `url-maps edit`, `url-maps export`, `url-maps import`, `url-maps invalidate-cdn-cache`, `url-maps list-cdn-cache-invalidations`, `url-maps remove-host-rule`, `url-maps remove-path-matcher`, `url-maps set-default-service`, `url-maps test-iam-permissions`, `url-maps validate`, `vpn-gateways create`, `vpn-gateways delete`, `vpn-gateways get-status`, `vpn-gateways test-iam-permissions`, `vpn-gateways update`, `vpn-tunnels create`, `vpn-tunnels delete`, `zone-vm-extension-policies create`, `zone-vm-extension-policies delete`, `zone-vm-extension-policies update`

### gcloud config

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `configurations activate` | Full |  |  |  |
| `configurations create` | Partial |  | `--activate` |  |
| `configurations delete` | Full |  |  |  |
| `configurations describe` | Partial |  | `--all` |  |
| `configurations list` | Partial | `--filter` | `--limit`, `--sort-by` |  |
| `get` | Full |  |  |  |
| `list` | Partial | `--all`, `--filter` | `--limit`, `--sort-by` |  |
| `set` | Partial |  | `--installation` |  |
| `unset` | Partial |  | `--installation` |  |

**Missing:** `configurations rename`

### gcloud container

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `bare-metal clusters create` | Partial | `--location` | `--admin-cluster-membership`, `--admin-cluster-membership-location`, `--admin-cluster-membership-project`, `--admin-users`, `--annotations`, `--api-server-args`, `--async`, `--bgp-address-pools`, `--bgp-asn`, `--bgp-load-balancer-node-configs`, `--bgp-load-balancer-node-labels`, `--bgp-load-balancer-node-taints`, `--bgp-load-balancer-registry-burst`, `--bgp-load-balancer-registry-pull-qps`, `--bgp-peer-configs`, `--binauthz-evaluation-mode`, `--container-runtime`, `--control-plane-load-balancer-port`, `--control-plane-node-configs`, `--control-plane-node-labels`, `--control-plane-node-taints`, `--control-plane-registry-burst`, `--control-plane-registry-pull-qps`, `--control-plane-vip`, `--description`, `--disable-bgp-load-balancer-serialize-image-pulls`, `--disable-control-plane-serialize-image-pulls`, `--disable-metal-lb-load-balancer-serialize-image-pulls`, `--enable-advanced-networking`, `--enable-application-logs`, `--enable-manual-lb`, `--enable-multi-nic-config`, `--enable-sr-iov-config`, `--ingress-vip`, `--island-mode-pod-address-cidr-blocks`, `--island-mode-service-address-cidr-blocks`, `--login-user`, `--lvp-node-mounts-config-path`, `--lvp-node-mounts-config-storage-class`, `--lvp-share-path`, `--lvp-share-storage-class`, `--maintenance-address-cidr-blocks`, `--max-pods-per-node`, `--metal-lb-address-pools`, `--metal-lb-load-balancer-node-configs`, `--metal-lb-load-balancer-node-labels`, `--metal-lb-load-balancer-node-taints`, `--metal-lb-load-balancer-registry-burst`, `--metal-lb-load-balancer-registry-pull-qps`, `--no-proxy`, `--shared-path-pv-count`, `--uri`, `--validate-only` | `--config-file` |
| `bare-metal clusters delete` | Partial | `--location` | `--allow-missing`, `--async`, `--force`, `--ignore-errors`, `--validate-only` |  |
| `bare-metal clusters describe` | Full | `--location` |  |  |
| `bare-metal clusters list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `bare-metal clusters update` | Partial | `--location` | `--add-annotations`, `--admin-users`, `--allow-missing`, `--api-server-args`, `--async`, `--bgp-address-pools`, `--bgp-asn`, `--bgp-load-balancer-node-configs`, `--bgp-load-balancer-node-labels`, `--bgp-load-balancer-node-taints`, `--bgp-load-balancer-registry-burst`, `--bgp-load-balancer-registry-pull-qps`, `--bgp-peer-configs`, `--binauthz-evaluation-mode`, `--control-plane-node-configs`, `--control-plane-node-labels`, `--control-plane-node-taints`, `--control-plane-registry-burst`, `--control-plane-registry-pull-qps`, `--description`, `--disable-bgp-load-balancer-serialize-image-pulls`, `--disable-control-plane-serialize-image-pulls`, `--disable-metal-lb-load-balancer-serialize-image-pulls`, `--disable-sr-iov-config`, `--enable-application-logs`, `--enable-bgp-load-balancer-serialize-image-pulls`, `--enable-control-plane-serialize-image-pulls`, `--enable-metal-lb-load-balancer-serialize-image-pulls`, `--enable-sr-iov-config`, `--island-mode-service-address-cidr-blocks`, `--login-user`, `--maintenance-address-cidr-blocks`, `--metal-lb-address-pools`, `--metal-lb-load-balancer-node-configs`, `--metal-lb-load-balancer-node-labels`, `--metal-lb-load-balancer-node-taints`, `--metal-lb-load-balancer-registry-burst`, `--metal-lb-load-balancer-registry-pull-qps`, `--remove-annotations`, `--validate-only` | `--config-file`, `--update-mask` |
| `binauthz attestors create` | Partial |  | `--attestation-authority-note`, `--attestation-authority-note-project`, `--description` | `--config-file` |
| `binauthz attestors delete` | Full |  |  |  |
| `binauthz attestors describe` | Full |  |  |  |
| `binauthz attestors list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `binauthz attestors update` | Partial |  | `--description` | `--config-file` |
| `clusters complete-control-plane-upgrade` | Partial | `--location`, `--zone` | `--region` |  |
| `clusters create` | Partial | `--location`, `--zone` | `--accelerator`, `--additional-zones`, `--additive-vpc-scope-dns-domain`, `--addons`, `--aggregation-ca`, `--alpha-cluster-feature-gates`, `--anonymous-authentication-config`, `--async`, `--auto-monitoring-scope`, `--autopilot-cluster-policies`, `--autopilot-general-profile`, `--autopilot-privileged-admission`, `--autopilot-workload-policies`, `--autoprovisioning-config-file`, `--autoprovisioning-enable-insecure-kubelet-readonly-port`, `--autoprovisioning-image-type`, `--autoprovisioning-locations`, `--autoprovisioning-max-surge-upgrade`, `--autoprovisioning-max-unavailable-upgrade`, `--autoprovisioning-min-cpu-platform`, `--autoprovisioning-network-tags`, `--autoprovisioning-node-pool-soak-duration`, `--autoprovisioning-resource-manager-tags`, `--autoprovisioning-scopes`, `--autoprovisioning-service-account`, `--autoprovisioning-standard-rollout-policy`, `--autoscaling-profile`, `--binauthz-evaluation-mode`, `--boot-disk-kms-key`, `--boot-disk-provisioned-iops`, `--boot-disk-provisioned-throughput`, `--cloud-run-config`, `--cluster-ca`, `--cluster-dns`, `--cluster-dns-domain`, `--cluster-dns-scope`, `--cluster-ipv4-cidr`, `--cluster-scale-to-zero-delay`, `--cluster-secondary-range-name`, `--cluster-version`, `--confidential-node-type`, `--containerd-config-from-file`, `--control-plane-disk-encryption-key`, `--control-plane-egress`, `--create-subnetwork`, `--data-cache-count`, `--database-encryption-key`, `--dataplane-optimization-mode`, `--dataplane-v2-observability-mode`, `--default-compute-class`, `--default-max-pods-per-node`, `--disable-additive-vpc-scope`, `--disable-dataplane-v2-flow-observability`, `--disable-dataplane-v2-metrics`, `--disable-default-snat`, `--disable-l4-lb-firewall-reconciliation`, `--disable-multi-nic-lustre`, `--disable-pod-snapshots`, `--disk-size`, `--disk-type`, `--enable-agent-sandbox`, `--enable-ambient-networking`, `--enable-authorized-networks-on-private-endpoint`, `--enable-auto-ipam`, `--enable-autoprovisioning`, `--enable-autoprovisioning-autorepair`, `--enable-autoprovisioning-autoupgrade`, `--enable-autoprovisioning-blue-green-upgrade`, `--enable-autoprovisioning-surge-upgrade`, `--enable-autorepair`, `--enable-autoscaling`, `--enable-autoupgrade`, `--enable-basic-auth`, `--enable-binauthz`, `--enable-cilium-clusterwide-network-policy`, `--enable-cloud-logging`, `--enable-cloud-monitoring`, `--enable-cloud-run-alpha`, `--enable-cluster-scale-to-zero`, `--enable-confidential-nodes`, `--enable-confidential-storage`, `--enable-cost-allocation`, `--enable-dataplane-v2`, `--enable-dataplane-v2-flow-observability`, `--enable-dataplane-v2-metrics`, `--enable-default-compute-class`, `--enable-dns-access`, `--enable-fleet`, `--enable-fqdn-network-policy`, `--enable-google-cloud-access`, `--enable-granular-nat`, `--enable-gvnic`, `--enable-identity-service`, `--enable-image-streaming`, `--enable-insecure-binding-system-authenticated`, `--enable-insecure-binding-system-unauthenticated`, `--enable-insecure-kubelet-readonly-port`, `--enable-intra-node-visibility`, `--enable-ip-access`, `--enable-ip-alias`, `--enable-k8s-certs-via-dns`, `--enable-k8s-tokens-via-dns`, `--enable-kernel-module-signature-enforcement`, `--enable-kubernetes-alpha`, `--enable-kubernetes-unstable-apis`, `--enable-l4-ilb-subsetting`, `--enable-legacy-authorization`, `--enable-legacy-lustre-port`, `--enable-managed-prometheus`, `--enable-master-authorized-networks`, `--enable-master-global-access`, `--enable-multi-networking`, `--enable-nested-virtualization`, `--enable-network-egress-metering`, `--enable-network-policy`, `--enable-pod-snapshots`, `--enable-private-endpoint`, `--enable-private-nodes`, `--enable-ray-cluster-logging`, `--enable-ray-cluster-monitoring`, `--enable-resource-consumption-metering`, `--enable-secret-manager`, `--enable-secret-manager-rotation`, `--enable-secret-sync`, `--enable-secret-sync-rotation`, `--enable-service-externalips`, `--enable-shielded-nodes`, `--enable-slice-controller`, `--enable-stackdriver-kubernetes`, `--enable-vertical-pod-autoscaling`, `--ephemeral-storage-local-ssd`, `--etcd-api-ca`, `--etcd-peer-ca`, `--fleet-project`, `--gateway-api`, `--gkeops-etcd-backup-encryption-key`, `--hpa-profile`, `--image`, `--image-project`, `--image-type`, `--in-transit-encryption`, `--ipv6-access-type`, `--issue-client-certificate`, `--labels`, `--local-nvme-ssd-block`, `--local-ssd-count`, `--location-policy`, `--logging`, `--logging-variant`, `--machine-type`, `--maintenance-minor-version-disruption-interval`, `--maintenance-patch-version-disruption-interval`, `--maintenance-window`, `--maintenance-window-duration`, `--maintenance-window-end`, `--maintenance-window-recurrence`, `--maintenance-window-start`, `--managed-otel-scope`, `--master-authorized-networks`, `--master-ipv4-cidr`, `--max-accelerator`, `--max-cpu`, `--max-memory`, `--max-nodes`, `--max-nodes-per-pool`, `--max-pods-per-node`, `--max-surge-upgrade`, `--max-unavailable-upgrade`, `--membership-type`, `--metadata`, `--metadata-from-file`, `--min-accelerator`, `--min-cpu`, `--min-cpu-platform`, `--min-memory`, `--min-nodes`, `--monitoring`, `--network`, `--network-performance-configs`, `--network-suite`, `--node-architecture-taint-behavior`, `--node-creation-mode`, `--node-labels`, `--node-locations`, `--node-taints`, `--node-version`, `--notification-config`, `--num-nodes`, `--password`, `--patch-update`, `--performance-monitoring-unit`, `--placement-policy`, `--placement-type`, `--preemptible`, `--private-endpoint-subnetwork`, `--private-ipv6-google-access-type`, `--region`, `--release-channel`, `--reservation`, `--reservation-affinity`, `--resource-manager-tags`, `--resource-usage-bigquery-dataset`, `--scopes`, `--secret-manager-rotation-interval`, `--secret-sync-rotation-interval`, `--security-group`, `--security-posture`, `--service-account`, `--service-account-signing-keys`, `--service-account-verification-keys`, `--services-ipv4-cidr`, `--services-secondary-range-name`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--spot`, `--stack-type`, `--storage-pools`, `--subnetwork`, `--system-config-from-file`, `--tags`, `--threads-per-core`, `--tier`, `--total-max-nodes`, `--total-min-nodes`, `--username`, `--wiz-sensor-api-key-secret-uri`, `--wiz-sensor-proxy-secret-uri`, `--wiz-sensor-registry-secret-uri`, `--workload-metadata`, `--workload-pool`, `--workload-vulnerability-scanning` | `--config-file` |
| `clusters delete` | Partial | `--location`, `--zone` | `--async`, `--region` |  |
| `clusters describe` | Partial | `--location`, `--zone` | `--region` |  |
| `clusters list` | Partial | `--filter`, `--location`, `--region`, `--zone` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters update` | Partial | `--location`, `--zone` | `--add-maintenance-exclusion-end`, `--add-maintenance-exclusion-name`, `--add-maintenance-exclusion-scope`, `--add-maintenance-exclusion-start`, `--add-maintenance-exclusion-until-end-of-support`, `--additional-ip-ranges`, `--additional-pod-ipv4-ranges`, `--additive-vpc-scope-dns-domain`, `--anonymous-authentication-config`, `--async`, `--auto-monitoring-scope`, `--autopilot-cluster-policies`, `--autopilot-general-profile`, `--autopilot-privileged-admission`, `--autopilot-workload-policies`, `--autoprovisioning-cgroup-mode`, `--autoprovisioning-config-file`, `--autoprovisioning-enable-insecure-kubelet-readonly-port`, `--autoprovisioning-image-type`, `--autoprovisioning-locations`, `--autoprovisioning-max-surge-upgrade`, `--autoprovisioning-max-unavailable-upgrade`, `--autoprovisioning-min-cpu-platform`, `--autoprovisioning-network-tags`, `--autoprovisioning-node-pool-soak-duration`, `--autoprovisioning-resource-manager-tags`, `--autoprovisioning-scopes`, `--autoprovisioning-service-account`, `--autoprovisioning-standard-rollout-policy`, `--autoscaling-profile`, `--binauthz-evaluation-mode`, `--clear-fleet-project`, `--clear-maintenance-minor-version-disruption-interval`, `--clear-maintenance-patch-version-disruption-interval`, `--clear-maintenance-window`, `--clear-resource-usage-bigquery-dataset`, `--cloud-run-config`, `--cluster-dns`, `--cluster-dns-domain`, `--cluster-dns-scope`, `--cluster-scale-to-zero-delay`, `--complete-credential-rotation`, `--complete-ip-rotation`, `--containerd-config-from-file`, `--control-plane-egress`, `--database-encryption-key`, `--dataplane-v2-observability-mode`, `--default-compute-class`, `--disable-additive-vpc-scope`, `--disable-auto-ipam`, `--disable-database-encryption`, `--disable-dataplane-v2-flow-observability`, `--disable-dataplane-v2-metrics`, `--disable-default-snat`, `--disable-l4-lb-firewall-reconciliation`, `--disable-managed-prometheus`, `--disable-multi-nic-lustre`, `--disable-pod-snapshots`, `--disable-workload-identity`, `--enable-agent-sandbox`, `--enable-ambient-networking`, `--enable-authorized-networks-on-private-endpoint`, `--enable-auto-ipam`, `--enable-autopilot-compatibility-auditing`, `--enable-autoprovisioning`, `--enable-autoprovisioning-autorepair`, `--enable-autoprovisioning-autoupgrade`, `--enable-autoprovisioning-blue-green-upgrade`, `--enable-autoprovisioning-surge-upgrade`, `--enable-autoscaling`, `--enable-basic-auth`, `--enable-binauthz`, `--enable-cilium-clusterwide-network-policy`, `--enable-cluster-scale-to-zero`, `--enable-cost-allocation`, `--enable-dataplane-v2`, `--enable-dataplane-v2-flow-observability`, `--enable-dataplane-v2-metrics`, `--enable-default-compute-class`, `--enable-dns-access`, `--enable-fleet`, `--enable-fqdn-network-policy`, `--enable-google-cloud-access`, `--enable-granular-nat`, `--enable-identity-service`, `--enable-image-streaming`, `--enable-insecure-binding-system-authenticated`, `--enable-insecure-binding-system-unauthenticated`, `--enable-insecure-kubelet-readonly-port`, `--enable-intra-node-visibility`, `--enable-ip-access`, `--enable-k8s-certs-via-dns`, `--enable-k8s-tokens-via-dns`, `--enable-kernel-module-signature-enforcement`, `--enable-kubernetes-unstable-apis`, `--enable-l4-ilb-subsetting`, `--enable-l4-lb-firewall-reconciliation`, `--enable-legacy-authorization`, `--enable-legacy-lustre-port`, `--enable-managed-prometheus`, `--enable-master-authorized-networks`, `--enable-master-global-access`, `--enable-multi-networking`, `--enable-network-egress-metering`, `--enable-network-policy`, `--enable-pod-snapshots`, `--enable-private-endpoint`, `--enable-private-nodes`, `--enable-ray-cluster-logging`, `--enable-ray-cluster-monitoring`, `--enable-resource-consumption-metering`, `--enable-secret-manager`, `--enable-secret-manager-rotation`, `--enable-secret-sync`, `--enable-secret-sync-rotation`, `--enable-service-externalips`, `--enable-shielded-nodes`, `--enable-slice-controller`, `--enable-stackdriver-kubernetes`, `--enable-vertical-pod-autoscaling`, `--fleet-project`, `--gateway-api`, `--generate-password`, `--hpa-profile`, `--in-transit-encryption`, `--location-policy`, `--logging`, `--logging-service`, `--logging-variant`, `--maintenance-minor-version-disruption-interval`, `--maintenance-patch-version-disruption-interval`, `--maintenance-window`, `--maintenance-window-duration`, `--maintenance-window-end`, `--maintenance-window-recurrence`, `--maintenance-window-start`, `--managed-otel-scope`, `--master-authorized-networks`, `--max-accelerator`, `--max-cpu`, `--max-memory`, `--max-nodes`, `--membership-type`, `--min-accelerator`, `--min-cpu`, `--min-memory`, `--min-nodes`, `--monitoring`, `--monitoring-service`, `--network-performance-configs`, `--network-suite`, `--node-creation-mode`, `--node-locations`, `--node-pool`, `--notification-config`, `--password`, `--patch-update`, `--private-ipv6-google-access-type`, `--region`, `--release-channel`, `--remove-additional-ip-ranges`, `--remove-additional-pod-ipv4-ranges`, `--remove-autopilot-cluster-policies`, `--remove-autopilot-workload-policies`, `--remove-labels`, `--remove-maintenance-exclusion`, `--remove-workload-policies`, `--resource-usage-bigquery-dataset`, `--secret-manager-rotation-interval`, `--secret-sync-rotation-interval`, `--security-group`, `--security-posture`, `--set-password`, `--stack-type`, `--start-credential-rotation`, `--start-ip-rotation`, `--tier`, `--total-max-nodes`, `--total-min-nodes`, `--unset-membership-type`, `--update-addons`, `--update-labels`, `--username`, `--wiz-sensor-api-key-secret-uri`, `--wiz-sensor-proxy-secret-uri`, `--wiz-sensor-registry-secret-uri`, `--workload-policies`, `--workload-pool`, `--workload-vulnerability-scanning` | `--config-file` |
| `fleet features list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `fleet memberships delete` | Partial | `--location` | `--async` |  |
| `fleet memberships describe` | Full | `--location` |  |  |
| `fleet memberships list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `fleet memberships update` | Partial | `--location` | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `get-server-config` | Partial | `--filter`, `--location`, `--zone` | `--limit`, `--region`, `--sort-by` |  |
| `hub features list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `hub memberships delete` | Partial | `--location` | `--async` |  |
| `hub memberships describe` | Full | `--location` |  |  |
| `hub memberships list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `hub memberships update` | Partial | `--location` | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `node-pools create` | Partial | `--cluster`, `--location`, `--zone` | `--accelerator`, `--accelerator-network-profile`, `--add-maintenance-exclusion-until-end-of-support`, `--additional-node-network`, `--additional-pod-network`, `--async`, `--autoscaled-rollout-policy`, `--boot-disk-kms-key`, `--boot-disk-provisioned-iops`, `--boot-disk-provisioned-throughput`, `--confidential-node-type`, `--consolidation-delay`, `--containerd-config-from-file`, `--create-pod-ipv4-range`, `--data-cache-count`, `--disk-size`, `--disk-type`, `--enable-autoprovisioning`, `--enable-autorepair`, `--enable-autoscaling`, `--enable-autoupgrade`, `--enable-best-effort-provision`, `--enable-blue-green-upgrade`, `--enable-confidential-nodes`, `--enable-confidential-storage`, `--enable-gvnic`, `--enable-image-streaming`, `--enable-insecure-kubelet-readonly-port`, `--enable-kernel-module-signature-enforcement`, `--enable-nested-virtualization`, `--enable-private-nodes`, `--enable-queued-provisioning`, `--enable-surge-upgrade`, `--ephemeral-storage-local-ssd`, `--flex-start`, `--image`, `--image-project`, `--image-type`, `--labels`, `--local-nvme-ssd-block`, `--local-ssd-count`, `--location-policy`, `--logging-variant`, `--machine-type`, `--max-nodes`, `--max-pods-per-node`, `--max-run-duration`, `--max-surge-upgrade`, `--max-unavailable-upgrade`, `--metadata`, `--metadata-from-file`, `--min-cpu-platform`, `--min-nodes`, `--min-provision-nodes`, `--network-performance-configs`, `--node-architecture-taint-behavior`, `--node-drain-grace-period-seconds`, `--node-drain-pdb-timeout-seconds`, `--node-group`, `--node-labels`, `--node-locations`, `--node-pool-soak-duration`, `--node-taints`, `--node-version`, `--num-nodes`, `--opportunistic-maintenance`, `--performance-monitoring-unit`, `--placement-policy`, `--placement-type`, `--pod-ipv4-range`, `--preemptible`, `--region`, `--reservation`, `--reservation-affinity`, `--resource-manager-tags`, `--respect-pdb-during-node-pool-deletion`, `--sandbox`, `--scopes`, `--secondary-boot-disk`, `--service-account`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--sole-tenant-min-node-cpus`, `--sole-tenant-node-affinity-file`, `--spot`, `--standard-rollout-policy`, `--storage-pools`, `--subnetwork`, `--system-config-from-file`, `--tags`, `--threads-per-core`, `--total-max-nodes`, `--total-min-nodes`, `--tpu-topology`, `--windows-os-version`, `--workload-metadata` | `--config-file` |
| `node-pools delete` | Partial | `--cluster`, `--location`, `--zone` | `--async`, `--region` |  |
| `node-pools describe` | Partial | `--cluster`, `--location`, `--zone` | `--region` |  |
| `node-pools list` | Partial | `--cluster`, `--filter`, `--location`, `--zone` | `--limit`, `--page-size`, `--region`, `--sort-by`, `--uri` |  |
| `node-pools rollback` | Partial | `--cluster`, `--location`, `--zone` | `--async`, `--region`, `--respect-pdb` |  |
| `node-pools update` | Partial | `--cluster`, `--location`, `--zone` | `--accelerator`, `--add-maintenance-exclusion-until-end-of-support`, `--async`, `--autoscaled-rollout-policy`, `--boot-disk-provisioned-iops`, `--boot-disk-provisioned-throughput`, `--confidential-node-type`, `--consolidation-delay`, `--containerd-config-from-file`, `--datapath-provider`, `--disk-size`, `--disk-type`, `--enable-autoprovisioning`, `--enable-autorepair`, `--enable-autoscaling`, `--enable-autoupgrade`, `--enable-blue-green-upgrade`, `--enable-confidential-nodes`, `--enable-gvnic`, `--enable-image-streaming`, `--enable-insecure-kubelet-readonly-port`, `--enable-kernel-module-signature-enforcement`, `--enable-private-nodes`, `--enable-queued-provisioning`, `--enable-surge-upgrade`, `--flex-start`, `--labels`, `--location-policy`, `--logging-variant`, `--machine-type`, `--max-nodes`, `--max-run-duration`, `--max-surge-upgrade`, `--max-unavailable-upgrade`, `--min-nodes`, `--network-performance-configs`, `--node-architecture-taint-behavior`, `--node-config-update-mode`, `--node-drain-grace-period-seconds`, `--node-drain-pdb-timeout-seconds`, `--node-labels`, `--node-locations`, `--node-pool-soak-duration`, `--node-taints`, `--region`, `--remove-maintenance-exclusion-until-end-of-support`, `--resource-manager-tags`, `--respect-pdb-during-node-pool-deletion`, `--standard-rollout-policy`, `--storage-pools`, `--system-config-from-file`, `--tags`, `--total-max-nodes`, `--total-min-nodes`, `--windows-os-version`, `--workload-metadata` | `--config-file` |
| `operations cancel` | Partial | `--location`, `--zone` | `--region` |  |
| `operations describe` | Partial | `--location`, `--zone` | `--region` |  |
| `operations list` | Partial | `--filter`, `--location`, `--zone` | `--limit`, `--page-size`, `--region`, `--sort-by` |  |
| `subnets list-usable` | Partial | `--filter`, `--page-size` | `--limit`, `--network-project`, `--sort-by`, `--uri` |  |
| `vmware clusters create` | Partial | `--location` | `--admin-cluster-membership`, `--admin-cluster-membership-location`, `--admin-cluster-membership-project`, `--admin-users`, `--annotations`, `--async`, `--control-plane-ip-block`, `--control-plane-node-port`, `--control-plane-vip`, `--cpus`, `--description`, `--disable-aag-config`, `--disable-control-plane-v2`, `--disable-vsphere-csi`, `--dns-search-domains`, `--dns-servers`, `--enable-advanced-networking`, `--enable-auto-repair`, `--enable-auto-resize`, `--enable-control-plane-v2`, `--enable-dataplane-v2`, `--enable-dhcp`, `--enable-vm-tracking`, `--f5-config-address`, `--f5-config-partition`, `--f5-config-snat-pool`, `--ingress-http-node-port`, `--ingress-https-node-port`, `--ingress-vip`, `--konnectivity-server-node-port`, `--memory`, `--metal-lb-config-address-pools`, `--ntp-servers`, `--pod-address-cidr-blocks`, `--replicas`, `--service-address-cidr-blocks`, `--static-ip-config-ip-blocks`, `--upgrade-policy`, `--validate-only`, `--vcenter-ca-cert-data`, `--vcenter-cluster`, `--vcenter-datacenter`, `--vcenter-datastore`, `--vcenter-folder`, `--vcenter-resource-pool`, `--vcenter-storage-policy-name` | `--config-file` |
| `vmware clusters delete` | Partial | `--location` | `--allow-missing`, `--async`, `--force`, `--ignore-errors`, `--validate-only` |  |
| `vmware clusters describe` | Full | `--location` |  |  |
| `vmware clusters list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `vmware clusters update` | Partial | `--location` | `--add-annotations`, `--admin-users`, `--async`, `--cpus`, `--description`, `--disable-aag-config`, `--disable-auto-repair`, `--disable-auto-resize`, `--disable-vsphere-csi`, `--enable-aag-config`, `--enable-auto-repair`, `--enable-auto-resize`, `--enable-vsphere-csi`, `--memory`, `--metal-lb-config-address-pools`, `--remove-annotations`, `--static-ip-config-ip-blocks`, `--upgrade-policy`, `--validate-only` | `--config-file`, `--update-mask` |

**Stub:** `fleet config-management describe`, `fleet config-management disable`, `fleet config-management enable`, `fleet config-management update`, `fleet rollouts cancel`, `fleet rollouts delete`, `fleet rollouts describe`, `fleet rollouts force-complete-stage`, `fleet rollouts list`, `fleet rollouts pause`, `fleet rollouts resume`, `fleet rolloutsequences create`, `fleet rolloutsequences delete`, `fleet rolloutsequences describe`, `fleet rolloutsequences list`, `fleet rolloutsequences update`, `fleet rolloutsequences upgrade`, `hub config-management describe`, `hub config-management disable`, `hub config-management enable`, `hub config-management update`, `images add-tag`, `images delete`, `images describe`, `images list`, `images list-tags`, `images untag`

**Missing:** `ai profiles benchmarks list`, `ai profiles list`, `ai profiles manifests create`, `ai profiles model-server-versions list`, `ai profiles model-servers list`, `ai profiles models list`, `ai profiles serving-stack-versions list`, `ai profiles serving-stacks list`, `ai profiles use-case list`, `attached clusters delete`, `attached clusters describe`, `attached clusters generate-install-manifest`, `attached clusters get-credentials`, `attached clusters import`, `attached clusters list`, `attached clusters register`, `attached clusters update`, `attached get-server-config`, `attached operations describe`, `attached operations list`, `attached operations wait`, `aws clusters create`, `aws clusters delete`, `aws clusters describe`, `aws clusters get-credentials`, `aws clusters list`, `aws clusters update`, `aws get-server-config`, `aws node-pools create`, `aws node-pools delete`, `aws node-pools describe`, `aws node-pools list`, `aws node-pools rollback`, `aws node-pools update`, `aws operations cancel`, `aws operations describe`, `aws operations list`, `aws operations wait`, `azure clients create`, `azure clients delete`, `azure clients describe`, `azure clients get-public-cert`, `azure clients list`, `azure clusters create`, `azure clusters delete`, `azure clusters describe`, `azure clusters get-credentials`, `azure clusters list`, `azure clusters update`, `azure get-server-config`, `azure node-pools create`, `azure node-pools delete`, `azure node-pools describe`, `azure node-pools list`, `azure node-pools update`, `azure operations cancel`, `azure operations describe`, `azure operations list`, `azure operations wait`, `bare-metal admin-clusters create`, `bare-metal admin-clusters describe`, `bare-metal admin-clusters enroll`, `bare-metal admin-clusters list`, `bare-metal admin-clusters query-version-config`, `bare-metal admin-clusters unenroll`, `bare-metal admin-clusters update`, `bare-metal clusters enroll`, `bare-metal clusters query-version-config`, `bare-metal node-pools create`, `bare-metal node-pools delete`, `bare-metal node-pools describe`, `bare-metal node-pools enroll`, `bare-metal node-pools list`, `bare-metal node-pools update`, `bare-metal operations describe`, `bare-metal operations list`, `bare-metal operations wait`, `binauthz attestations create`, `binauthz attestations list`, `binauthz attestors add-iam-policy-binding`, `binauthz attestors get-iam-policy`, `binauthz attestors public-keys add`, `binauthz attestors public-keys remove`, `binauthz attestors public-keys update`, `binauthz attestors remove-iam-policy-binding`, `binauthz attestors set-iam-policy`, `binauthz create-signature-payload`, `binauthz policy add-iam-policy-binding`, `binauthz policy export`, `binauthz policy get-iam-policy`, `binauthz policy import`, `binauthz policy remove-iam-policy-binding`, `binauthz policy set-iam-policy`, `clusters check-autopilot-compatibility`, `clusters create-auto`, `clusters get-credentials`, `clusters get-upgrade-info`, `clusters resize`, `clusters upgrade`, `fleet cloudrun apply`, `fleet cloudrun describe`, `fleet cloudrun disable`, `fleet cloudrun enable`, `fleet clusterupgrade create`, `fleet clusterupgrade describe`, `fleet clusterupgrade update`, `fleet create`, `fleet dataplane-v2-encryption describe`, `fleet dataplane-v2-encryption disable`, `fleet dataplane-v2-encryption enable`, `fleet delete`, `fleet describe`, `fleet fleetobservability describe`, `fleet fleetobservability disable`, `fleet fleetobservability enable`, `fleet fleetobservability update`, `fleet identity-service apply`, `fleet identity-service delete`, `fleet identity-service describe`, `fleet identity-service disable`, `fleet identity-service enable`, `fleet ingress describe`, `fleet ingress disable`, `fleet ingress enable`, `fleet ingress update`, `fleet list`, `fleet memberships bindings create`, `fleet memberships bindings delete`, `fleet memberships bindings describe`, `fleet memberships bindings list`, `fleet memberships bindings update`, `fleet memberships generate-gateway-rbac`, `fleet memberships get-credentials`, `fleet memberships register`, `fleet memberships support-access describe`, `fleet memberships support-access disable`, `fleet memberships support-access enable`, `fleet memberships support-access get-yaml`, `fleet memberships unregister`, `fleet mesh describe`, `fleet mesh disable`, `fleet mesh enable`, `fleet mesh update`, `fleet multi-cluster-services describe`, `fleet multi-cluster-services disable`, `fleet multi-cluster-services enable`, `fleet operations describe`, `fleet operations list`, `fleet operations wait`, `fleet packages create`, `fleet packages delete`, `fleet packages describe`, `fleet packages list`, `fleet packages resource-bundles create`, `fleet packages resource-bundles delete`, `fleet packages resource-bundles describe`, `fleet packages resource-bundles list`, `fleet packages resource-bundles releases create`, `fleet packages resource-bundles releases delete`, `fleet packages resource-bundles releases describe`, `fleet packages resource-bundles releases list`, `fleet packages resource-bundles releases update`, `fleet packages resource-bundles update`, `fleet packages rollouts abort`, `fleet packages rollouts describe`, `fleet packages rollouts list`, `fleet packages rollouts resume`, `fleet packages rollouts suspend`, `fleet packages update`, `fleet policycontroller content bundles remove`, `fleet policycontroller content bundles set`, `fleet policycontroller content templates disable`, `fleet policycontroller content templates enable`, `fleet policycontroller deployment remove`, `fleet policycontroller deployment set`, `fleet policycontroller describe`, `fleet policycontroller detach`, `fleet policycontroller disable`, `fleet policycontroller enable`, `fleet policycontroller suspend`, `fleet policycontroller update`, `fleet rbacrolebindingactuation describe`, `fleet rbacrolebindingactuation update`, `fleet scopes add-iam-policy-binding`, `fleet scopes create`, `fleet scopes delete`, `fleet scopes describe`, `fleet scopes get-iam-policy`, `fleet scopes list`, `fleet scopes list-memberships`, `fleet scopes namespaces create`, `fleet scopes namespaces delete`, `fleet scopes namespaces describe`, `fleet scopes namespaces get-credentials`, `fleet scopes namespaces list`, `fleet scopes namespaces update`, `fleet scopes rbacrolebindings create`, `fleet scopes rbacrolebindings delete`, `fleet scopes rbacrolebindings describe`, `fleet scopes rbacrolebindings list`, `fleet scopes rbacrolebindings update`, `fleet scopes remove-iam-policy-binding`, `fleet scopes update`, `fleet update`, `fleet workload-identity describe`, `fleet workload-identity disable`, `fleet workload-identity enable`, `fleet workload-identity scope-tenancy-pool set`, `fleet workload-identity scope-tenancy-pool unset`, `hub cloudrun apply`, `hub cloudrun describe`, `hub cloudrun disable`, `hub cloudrun enable`, `hub clusterupgrade create`, `hub clusterupgrade describe`, `hub clusterupgrade update`, `hub create`, `hub dataplane-v2-encryption describe`, `hub dataplane-v2-encryption disable`, `hub dataplane-v2-encryption enable`, `hub delete`, `hub describe`, `hub fleetobservability describe`, `hub fleetobservability disable`, `hub fleetobservability enable`, `hub fleetobservability update`, `hub identity-service apply`, `hub identity-service delete`, `hub identity-service describe`, `hub identity-service disable`, `hub identity-service enable`, `hub ingress describe`, `hub ingress disable`, `hub ingress enable`, `hub ingress update`, `hub list`, `hub memberships bindings create`, `hub memberships bindings delete`, `hub memberships bindings describe`, `hub memberships bindings list`, `hub memberships bindings update`, `hub memberships generate-gateway-rbac`, `hub memberships get-credentials`, `hub memberships register`, `hub memberships support-access describe`, `hub memberships support-access disable`, `hub memberships support-access enable`, `hub memberships support-access get-yaml`, `hub memberships unregister`, `hub mesh describe`, `hub mesh disable`, `hub mesh enable`, `hub mesh update`, `hub multi-cluster-services describe`, `hub multi-cluster-services disable`, `hub multi-cluster-services enable`, `hub operations describe`, `hub operations list`, `hub operations wait`, `hub packages create`, `hub packages delete`, `hub packages describe`, `hub packages list`, `hub packages resource-bundles create`, `hub packages resource-bundles delete`, `hub packages resource-bundles describe`, `hub packages resource-bundles list`, `hub packages resource-bundles releases create`, `hub packages resource-bundles releases delete`, `hub packages resource-bundles releases describe`, `hub packages resource-bundles releases list`, `hub packages resource-bundles releases update`, `hub packages resource-bundles update`, `hub packages rollouts abort`, `hub packages rollouts describe`, `hub packages rollouts list`, `hub packages rollouts resume`, `hub packages rollouts suspend`, `hub packages update`, `hub policycontroller content bundles remove`, `hub policycontroller content bundles set`, `hub policycontroller content templates disable`, `hub policycontroller content templates enable`, `hub policycontroller deployment remove`, `hub policycontroller deployment set`, `hub policycontroller describe`, `hub policycontroller detach`, `hub policycontroller disable`, `hub policycontroller enable`, `hub policycontroller suspend`, `hub policycontroller update`, `hub rbacrolebindingactuation describe`, `hub rbacrolebindingactuation update`, `hub rollouts cancel`, `hub rollouts delete`, `hub rollouts describe`, `hub rollouts force-complete-stage`, `hub rollouts list`, `hub rollouts pause`, `hub rollouts resume`, `hub rolloutsequences create`, `hub rolloutsequences delete`, `hub rolloutsequences describe`, `hub rolloutsequences list`, `hub rolloutsequences update`, `hub rolloutsequences upgrade`, `hub scopes add-iam-policy-binding`, `hub scopes create`, `hub scopes delete`, `hub scopes describe`, `hub scopes get-iam-policy`, `hub scopes list`, `hub scopes list-memberships`, `hub scopes namespaces create`, `hub scopes namespaces delete`, `hub scopes namespaces describe`, `hub scopes namespaces get-credentials`, `hub scopes namespaces list`, `hub scopes namespaces update`, `hub scopes rbacrolebindings create`, `hub scopes rbacrolebindings delete`, `hub scopes rbacrolebindings describe`, `hub scopes rbacrolebindings list`, `hub scopes rbacrolebindings update`, `hub scopes remove-iam-policy-binding`, `hub scopes update`, `hub update`, `hub workload-identity describe`, `hub workload-identity disable`, `hub workload-identity enable`, `hub workload-identity scope-tenancy-pool set`, `hub workload-identity scope-tenancy-pool unset`, `images list-gcr-usage`, `node-pools complete-upgrade`, `node-pools get-upgrade-info`, `operations wait`, `vmware admin-clusters describe`, `vmware admin-clusters enroll`, `vmware admin-clusters list`, `vmware admin-clusters unenroll`, `vmware admin-clusters update`, `vmware clusters enroll`, `vmware clusters query-version-config`, `vmware clusters upgrade`, `vmware node-pools create`, `vmware node-pools delete`, `vmware node-pools describe`, `vmware node-pools enroll`, `vmware node-pools list`, `vmware node-pools update`, `vmware operations describe`, `vmware operations list`, `vmware operations wait`, `workload profiles manifests create`

### gcloud data-catalog

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `taxonomies add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `taxonomies describe` | Full | `--location` |  |  |
| `taxonomies export` | Full | `--location` |  | `--serialized`, `--taxonomies` |
| `taxonomies get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `taxonomies import` | Full | `--location` |  | `--cross-regional-source`, `--source` |
| `taxonomies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `taxonomies policy-tags add-iam-policy-binding` | Full | `--location`, `--member`, `--role`, `--taxonomy` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `taxonomies policy-tags describe` | Full | `--location`, `--taxonomy` |  |  |
| `taxonomies policy-tags get-iam-policy` | Partial | `--filter`, `--location`, `--taxonomy` | `--limit`, `--page-size`, `--sort-by` |  |
| `taxonomies policy-tags list` | Partial | `--filter`, `--location`, `--page-size`, `--taxonomy` | `--limit`, `--sort-by`, `--uri` |  |
| `taxonomies policy-tags remove-iam-policy-binding` | Full | `--location`, `--member`, `--role`, `--taxonomy` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `taxonomies policy-tags set-iam-policy` | Full | `--location`, `--taxonomy` |  |  |
| `taxonomies remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `taxonomies set-iam-policy` | Full | `--location` |  |  |

### gcloud database-migration

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `connection-profiles delete` | Partial | `--region` | `--endpoint-mode`, `--force` | `--async` |
| `connection-profiles describe` | Partial | `--region` | `--endpoint-mode` |  |
| `connection-profiles fetch-static-ips` | Partial | `--fetch-reserved-public-ips` | `--endpoint-mode` | `--page-size`, `--region` |
| `connection-profiles list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |
| `connection-profiles test` | Partial | `--region` | `--endpoint-mode`, `--no-async` | `--async` |
| `connection-profiles update` | Partial | `--region` | `--alloydb-cluster`, `--ca-certificate`, `--clear-labels`, `--client-certificate`, `--cloudsql-instance`, `--cloudsql-project-id`, `--database`, `--database-service`, `--dbm-port`, `--disable-iam-authentication`, `--display-name`, `--enable-iam-authentication`, `--endpoint-mode`, `--forward-ssh-hostname`, `--forward-ssh-password`, `--forward-ssh-port`, `--forward-ssh-private-key`, `--forward-ssh-username`, `--gcs-bucket`, `--gcs-prefix`, `--host`, `--password`, `--port`, `--private-connection`, `--private-key`, `--prompt-for-password`, `--psc-service-attachment`, `--remove-labels`, `--ssl-flags`, `--ssl-type`, `--static-ip-connectivity`, `--update-labels`, `--username` | `--async`, `--config-file`, `--skip-validation`, `--update-mask` |
| `conversion-workspaces apply` | Partial | `--dry-run`, `--filter`, `--region` | `--destination-connection-profile`, `--endpoint-mode`, `--no-async` | `--async`, `--auto-commit`, `--connection-profile` |
| `conversion-workspaces commit` | Partial | `--commit-name`, `--region` | `--endpoint-mode`, `--no-async` | `--async` |
| `conversion-workspaces convert` | Partial | `--auto-commit`, `--filter`, `--region` | `--endpoint-mode`, `--no-async` | `--async`, `--convert-full-path`, `--no-auto-commit` |
| `conversion-workspaces create` | Partial | `--region` | `--ai-processing-location`, `--auto-conversion`, `--conversion-assistance`, `--destination-database-engine`, `--destination-database-provider`, `--destination-database-version`, `--display-name`, `--endpoint-mode`, `--global-settings`, `--no-async`, `--pattern-matching`, `--quality-assessment`, `--source-database-engine`, `--source-database-provider`, `--source-database-version` | `--async`, `--config-file` |
| `conversion-workspaces delete` | Partial | `--region` | `--endpoint-mode`, `--no-async` | `--async` |
| `conversion-workspaces describe` | Partial | `--region` | `--endpoint-mode` |  |
| `conversion-workspaces describe-ddls` | Partial | `--commit-id`, `--filter`, `--region`, `--uncommitted` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--tree-type`, `--uri` | `--database`, `--tree` |
| `conversion-workspaces describe-entities` | Partial | `--commit-id`, `--filter`, `--region`, `--uncommitted` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--tree-type`, `--uri` | `--database`, `--tree`, `--view` |
| `conversion-workspaces describe-issues` | Partial | `--commit-id`, `--filter`, `--region`, `--uncommitted` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` | `--database`, `--tree` |
| `conversion-workspaces import-rules` | Partial | `--auto-commit`, `--region` | `--config-files`, `--endpoint-mode`, `--file-format` | `--async`, `--file`, `--no-auto-commit`, `--rules-format` |
| `conversion-workspaces list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |
| `conversion-workspaces list-background-jobs` | Partial | `--region` | `--endpoint-mode`, `--max-size`, `--most-recent-per-job-type` | `--limit` |
| `conversion-workspaces mapping-rules list` | Partial | `--conversion-workspace`, `--filter`, `--limit`, `--page-size`, `--region` | `--endpoint-mode`, `--sort-by`, `--uri` |  |
| `conversion-workspaces rollback` | Partial | `--region` | `--endpoint-mode`, `--no-async` | `--async` |
| `conversion-workspaces seed` | Partial | `--auto-commit`, `--destination-connection-profile`, `--region`, `--source-connection-profile` | `--endpoint-mode`, `--gcs-path`, `--no-async`, `--source-database-name-override` | `--async`, `--no-auto-commit` |
| `conversion-workspaces update` | Partial | `--region` | `--ai-processing-location`, `--auto-conversion`, `--conversion-assistance`, `--display-name`, `--endpoint-mode`, `--global-filter`, `--no-async`, `--pattern-matching`, `--quality-assessment`, `--source-database-name-override` | `--async`, `--config-file`, `--update-mask` |
| `migration-jobs create` | Partial | `--filter`, `--region` | `--all-databases`, `--cmek-key`, `--cmek-keyring`, `--cmek-project`, `--commit-id`, `--conversion-workspace`, `--databases-filter`, `--destination`, `--display-name`, `--dump-flags`, `--dump-parallel-level`, `--dump-path`, `--dump-type`, `--endpoint-mode`, `--excluded-schemas-filter`, `--excluded-tables-filter`, `--labels`, `--load-parallel-level`, `--max-concurrent-cdc-connections`, `--max-concurrent-destination-connections`, `--max-concurrent-full-dump-connections`, `--mysql-is-primary-destination`, `--no-async`, `--oracle-cdc-start-position`, `--original-migration-name`, `--peer-vpc`, `--postgres-max-additional-subscriptions`, `--schemas-filter`, `--skip-full-dump`, `--source`, `--sqlserver-cdc-start-position`, `--sqlserver-dag-linked-server`, `--sqlserver-dag-source-ag`, `--sqlserver-databases`, `--sqlserver-diff-backup`, `--sqlserver-encrypted-databases`, `--sqlserver-promote-when-ready`, `--static-ip`, `--tables-filter`, `--transaction-timeout`, `--type`, `--use-postgres-native`, `--vm`, `--vm-ip`, `--vm-port`, `--vpc` | `--async`, `--config-file` |
| `migration-jobs delete` | Partial | `--region` | `--endpoint-mode`, `--force` | `--async` |
| `migration-jobs demote-destination` | Partial | `--region` | `--endpoint-mode` | `--async` |
| `migration-jobs describe` | Partial | `--region` | `--endpoint-mode` |  |
| `migration-jobs fetch-source-objects` | Partial | `--region` | `--endpoint-mode` |  |
| `migration-jobs generate-ssh-script` | Partial | `--region`, `--vm`, `--vm-port` | `--endpoint-mode`, `--subnet`, `--vm-machine-type`, `--vm-zone`, `--vm-zone-create` |  |
| `migration-jobs list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |
| `migration-jobs promote` | Partial | `--failback`, `--region` | `--databases-filter`, `--endpoint-mode` | `--async` |
| `migration-jobs restart` | Partial | `--region`, `--restart-failed-objects`, `--skip-validation` | `--databases-filter`, `--endpoint-mode` | `--async` |
| `migration-jobs resume` | Partial | `--region`, `--skip-validation` | `--endpoint-mode` | `--async` |
| `migration-jobs start` | Partial | `--region`, `--skip-validation` | `--endpoint-mode` | `--async` |
| `migration-jobs stop` | Partial | `--region` | `--endpoint-mode` | `--async` |
| `migration-jobs update` | Partial | `--filter`, `--region` | `--all-databases`, `--clear-labels`, `--commit-id`, `--databases-filter`, `--destination`, `--display-name`, `--dump-flags`, `--dump-parallel-level`, `--dump-path`, `--dump-type`, `--endpoint-mode`, `--excluded-schemas-filter`, `--excluded-tables-filter`, `--load-parallel-level`, `--max-concurrent-cdc-connections`, `--max-concurrent-destination-connections`, `--max-concurrent-full-dump-connections`, `--no-async`, `--peer-vpc`, `--postgres-max-additional-subscriptions`, `--remove-labels`, `--schemas-filter`, `--source`, `--sqlserver-dag-linked-server`, `--sqlserver-dag-source-ag`, `--sqlserver-databases`, `--sqlserver-diff-backup`, `--sqlserver-encrypted-databases`, `--sqlserver-promote-when-ready`, `--static-ip`, `--tables-filter`, `--transaction-timeout`, `--type`, `--update-labels`, `--vm`, `--vm-ip`, `--vm-port`, `--vpc` | `--async`, `--config-file`, `--update-mask` |
| `migration-jobs verify` | Partial | `--region` | `--endpoint-mode` | `--async`, `--dry-run` |
| `objects list` | Partial | `--filter`, `--limit`, `--migration-job`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |
| `objects lookup` | Partial | `--database`, `--migration-job`, `--region`, `--schema`, `--table`, `--type` | `--endpoint-mode` |  |
| `operations delete` | Partial | `--region` | `--endpoint-mode` |  |
| `operations describe` | Partial | `--region` | `--endpoint-mode` |  |
| `operations list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |
| `private-connections create` | Partial | `--region`, `--skip-validation` | `--display-name`, `--endpoint-mode`, `--labels`, `--network-attachment`, `--no-async`, `--reserved-public-ip`, `--reserved-public-ip-nat-ips-count`, `--subnet`, `--validate-only`, `--vpc` | `--async`, `--config-file` |
| `private-connections delete` | Partial | `--region` | `--endpoint-mode`, `--no-async` | `--async` |
| `private-connections describe` | Partial | `--region` | `--endpoint-mode` |  |
| `private-connections list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--uri` | `--endpoint-mode`, `--sort-by` |  |

**Missing:** `connection-profiles create alloydb`, `connection-profiles create cloudsql`, `connection-profiles create mysql`, `connection-profiles create oracle`, `connection-profiles create postgresql`, `connection-profiles create sqlserver`

### gcloud dataflow

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `flex-template build` | Partial | `--env`, `--flex-template-base-image`, `--image`, `--image-gcr-path`, `--metadata-file`, `--sdk-language` | `--additional-experiments`, `--additional-user-labels`, `--cloud-build-service-account`, `--cloud-build-worker-pool`, `--dataflow-kms-key`, `--disable-public-ips`, `--enable-streaming-engine`, `--gcs-log-dir`, `--go-binary-path`, `--image-repository-cert-path`, `--image-repository-password-secret-id`, `--image-repository-username-secret-id`, `--jar`, `--max-workers`, `--network`, `--num-workers`, `--print-only`, `--py-path`, `--service-account-email`, `--staging-location`, `--subnetwork`, `--temp-location`, `--worker-machine-type`, `--worker-region`, `--worker-zone`, `--yaml-image`, `--yaml-pipeline-path` |  |
| `flex-template run` | Full | `--additional-experiments`, `--additional-pipeline-options`, `--additional-user-labels`, `--dataflow-kms-key`, `--disable-public-ips`, `--enable-streaming-engine`, `--enable-turnkey-alerts`, `--flexrs-goal`, `--launcher-machine-type`, `--launcher-vm-timeout-secs`, `--max-workers`, `--network`, `--num-workers`, `--parameters`, `--region`, `--service-account-email`, `--staging-location`, `--subnetwork`, `--temp-location`, `--template-file-gcs-location`, `--transform-name-mappings`, `--update`, `--worker-machine-type`, `--worker-region`, `--worker-zone` |  |  |
| `jobs cancel` | Partial | `--region` | `--force` | `--drain` |
| `jobs describe` | Full | `--full`, `--region` |  |  |
| `jobs drain` | Full | `--region` |  |  |
| `jobs list` | Partial | `--created-after`, `--created-before`, `--filter`, `--region`, `--status`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `jobs pause` | Full | `--region` |  |  |
| `jobs resume` | Full | `--region` |  |  |
| `jobs run` | Partial | `--additional-pipeline-options`, `--enable-turnkey-alerts`, `--gcs-location`, `--max-workers`, `--network`, `--num-workers`, `--parameters`, `--region`, `--service-account-email`, `--staging-location`, `--subnetwork`, `--worker-machine-type`, `--zone` | `--additional-experiments`, `--additional-user-labels`, `--dataflow-kms-key`, `--disable-public-ips`, `--enable-streaming-engine`, `--transform-name-mappings`, `--update`, `--worker-region`, `--worker-zone` | `--job-name` |
| `snapshots create` | Full | `--job-id`, `--region`, `--snapshot-sources`, `--snapshot-ttl` |  | `--description` |
| `snapshots delete` | Full | `--region` |  |  |
| `snapshots describe` | Full | `--region` |  |  |
| `snapshots list` | Full | `--job-id`, `--region` |  |  |
| `yaml run` | Partial | `--jinja-variables`, `--pipeline-options`, `--region`, `--template-file-gcs-location`, `--yaml-pipeline`, `--yaml-pipeline-file` | `--additional-experiments`, `--additional-pipeline-options`, `--additional-user-labels`, `--dataflow-kms-key`, `--disable-public-ips`, `--enable-streaming-engine`, `--launcher-machine-type`, `--max-workers`, `--network`, `--num-workers`, `--service-account-email`, `--staging-location`, `--subnetwork`, `--temp-location`, `--transform-name-mappings`, `--update`, `--worker-machine-type` |  |

**Missing:** `config-store-settings create`, `config-store-settings delete`, `config-store-settings describe`, `config-store-settings list`, `config-store-settings resolve`, `jobs archive`, `jobs show`, `jobs update-options`

### gcloud datalineage

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `config describe` | Partial |  | `--folder`, `--organization` | `--location` |
| `config update` | Partial |  | `--config`, `--folder`, `--organization` | `--config-file`, `--location`, `--update-mask` |
| `lineage-events create` | Partial | `--location`, `--process`, `--run` | `--end-time`, `--links`, `--start-time` | `--config-file` |
| `lineage-events delete` | Full | `--location`, `--process`, `--run` |  |  |
| `lineage-events describe` | Full | `--location`, `--process`, `--run` |  |  |
| `lineage-events list` | Partial | `--filter`, `--location`, `--process`, `--run` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `processes create` | Partial | `--location` | `--attributes`, `--display-name`, `--origin-name`, `--origin-source-type` | `--config-file` |
| `processes delete` | Partial | `--location` | `--async` |  |
| `processes describe` | Full | `--location` |  |  |
| `processes list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `processes update` | Partial | `--location` | `--attributes`, `--display-name` | `--config-file`, `--update-mask` |
| `runs create` | Partial | `--location`, `--process` | `--attributes`, `--display-name`, `--end-time`, `--start-time`, `--state` | `--config-file` |
| `runs delete` | Partial | `--location`, `--process` | `--async` |  |
| `runs describe` | Full | `--location`, `--process` |  |  |
| `runs list` | Partial | `--filter`, `--location`, `--process` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `runs update` | Partial | `--location`, `--process` | `--attributes`, `--display-name`, `--end-time`, `--state` | `--config-file`, `--update-mask` |

### gcloud dataplex

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `context lookup` | Full | `--all-schema-fields`, `--context-format`, `--location`, `--options`, `--resources` |  |  |
| `data-products add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `data-products create` | Full | `--access-groups`, `--async`, `--description`, `--display-name`, `--labels`, `--location`, `--owner-emails` |  |  |
| `data-products data-assets create` | Full | `--access-groups`, `--async`, `--data-product`, `--labels`, `--location`, `--resource` |  |  |
| `data-products data-assets delete` | Full | `--async`, `--data-product`, `--etag`, `--location` |  |  |
| `data-products data-assets describe` | Full | `--data-product`, `--location` |  |  |
| `data-products data-assets list` | Partial | `--data-product`, `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `data-products data-assets update` | Full | `--access-groups`, `--async`, `--clear-labels`, `--data-product`, `--location`, `--remove-labels`, `--update-labels` |  |  |
| `data-products delete` | Full | `--async`, `--etag`, `--location` |  |  |
| `data-products describe` | Full | `--location` |  |  |
| `data-products get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `data-products list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by` |  |
| `data-products remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `data-products set-iam-policy` | Full | `--location` |  |  |
| `data-products update` | Full | `--access-groups`, `--async`, `--clear-labels`, `--description`, `--display-name`, `--location`, `--owner-emails`, `--remove-labels`, `--update-labels` |  |  |
| `datascans delete` | Partial | `--location` | `--async` |  |
| `datascans describe` | Partial | `--location` | `--view` |  |
| `datascans jobs describe` | Full | `--datascan`, `--location`, `--view` |  |  |
| `datascans jobs list` | Partial | `--datascan`, `--filter`, `--location`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `datascans list` | Partial | `--filter`, `--location`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `datascans run` | Full | `--location` |  | `--datascan` |

**Stub:** `aspect-types describe`, `aspect-types list`, `assets describe`, `assets list`, `encryption-config describe`, `entries describe`, `entries list`, `entry-groups describe`, `entry-groups list`, `entry-types describe`, `entry-types list`, `glossaries describe`, `glossaries list`, `lakes describe`, `lakes list`, `metadata-jobs describe`, `metadata-jobs list`, `tasks describe`, `tasks list`, `zones describe`, `zones list`

**Missing:** `aspect-types add-iam-policy-binding`, `aspect-types create`, `aspect-types delete`, `aspect-types get-iam-policy`, `aspect-types remove-iam-policy-binding`, `aspect-types set-iam-policy`, `aspect-types update`, `assets actions list`, `assets add-iam-policy-binding`, `assets create`, `assets delete`, `assets get-iam-policy`, `assets remove-iam-policy-binding`, `assets set-iam-policy`, `assets update`, `datascans create data-discovery`, `datascans create data-documentation`, `datascans create data-profile`, `datascans create data-quality`, `datascans get-iam-policy`, `datascans set-iam-policy`, `datascans update data-discovery`, `datascans update data-documentation`, `datascans update data-profile`, `datascans update data-quality`, `dbt metadata-jobs create`, `encryption-config create`, `encryption-config update`, `entries create`, `entries delete`, `entries lookup`, `entries modify`, `entries remove-aspects`, `entries search`, `entries update`, `entries update-aspects`, `entry-groups add-iam-policy-binding`, `entry-groups create`, `entry-groups delete`, `entry-groups get-iam-policy`, `entry-groups remove-iam-policy-binding`, `entry-groups set-iam-policy`, `entry-groups update`, `entry-types add-iam-policy-binding`, `entry-types create`, `entry-types delete`, `entry-types get-iam-policy`, `entry-types remove-iam-policy-binding`, `entry-types set-iam-policy`, `entry-types update`, `glossaries add-iam-policy-binding`, `glossaries categories create`, `glossaries categories delete`, `glossaries categories describe`, `glossaries categories list`, `glossaries categories update`, `glossaries create`, `glossaries delete`, `glossaries get-iam-policy`, `glossaries remove-iam-policy-binding`, `glossaries set-iam-policy`, `glossaries terms create`, `glossaries terms delete`, `glossaries terms describe`, `glossaries terms list`, `glossaries terms update`, `glossaries update`, `lakes actions list`, `lakes add-iam-policy-binding`, `lakes authorize`, `lakes create`, `lakes deauthorize`, `lakes delete`, `lakes get-iam-policy`, `lakes remove-iam-policy-binding`, `lakes set-iam-policy`, `lakes update`, `metadata-jobs cancel`, `metadata-jobs create`, `tasks add-iam-policy-binding`, `tasks create`, `tasks delete`, `tasks get-iam-policy`, `tasks jobs cancel`, `tasks jobs describe`, `tasks jobs list`, `tasks remove-iam-policy-binding`, `tasks run`, `tasks set-iam-policy`, `tasks update`, `zones actions list`, `zones add-iam-policy-binding`, `zones create`, `zones delete`, `zones get-iam-policy`, `zones remove-iam-policy-binding`, `zones set-iam-policy`, `zones update`

### gcloud dataproc

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `autoscaling-policies delete` | Full | `--region` |  |  |
| `autoscaling-policies describe` | Full | `--region` |  |  |
| `autoscaling-policies export` | Partial | `--region` | `--destination` |  |
| `autoscaling-policies get-iam-policy` | Full | `--region` |  |  |
| `autoscaling-policies import` | Full | `--region`, `--source` |  |  |
| `autoscaling-policies list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `autoscaling-policies set-iam-policy` | Full | `--region` |  |  |
| `batches cancel` | Full | `--region` |  |  |
| `batches delete` | Partial | `--region` | `--async` |  |
| `batches describe` | Full | `--region` |  |  |
| `batches list` | Partial | `--page-size`, `--region` | `--limit`, `--sort-by` | `--order-by` |
| `batches wait` | Full | `--region` |  | `--timeout` |
| `clusters create` | Partial | `--region`, `--zone` | `--action-on-failed-primary-workers`, `--async`, `--auto-zone-exclude-zones`, `--autoscaling-policy`, `--bucket`, `--cluster-type`, `--confidential-compute`, `--confidential-compute-type`, `--dataproc-metastore`, `--delete-expiration-time`, `--delete-max-age`, `--delete-max-idle`, `--driver-pool-accelerator`, `--driver-pool-boot-disk-size`, `--driver-pool-boot-disk-type`, `--driver-pool-id`, `--driver-pool-local-ssd-interface`, `--driver-pool-machine-type`, `--driver-pool-min-cpu-platform`, `--driver-pool-size`, `--enable-component-gateway`, `--enable-kerberos`, `--enable-ssh`, `--engine`, `--gce-pd-kms-key`, `--gce-pd-kms-key-keyring`, `--gce-pd-kms-key-location`, `--gce-pd-kms-key-project`, `--identity-config-file`, `--image`, `--image-version`, `--initialization-action-timeout`, `--initialization-actions`, `--kerberos-config-file`, `--kerberos-kms-key`, `--kerberos-kms-key-keyring`, `--kerberos-kms-key-location`, `--kerberos-kms-key-project`, `--kerberos-root-principal-password-uri`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--master-accelerator`, `--master-attached-disks`, `--master-boot-disk-provisioned-iops`, `--master-boot-disk-provisioned-throughput`, `--master-boot-disk-size`, `--master-boot-disk-type`, `--master-flexible-config`, `--master-instance-flexibility-policy-file`, `--master-instance-selection`, `--master-local-ssd-interface`, `--master-machine-type`, `--master-machine-types`, `--master-min-cpu-platform`, `--metadata`, `--metric-overrides`, `--metric-overrides-file`, `--metric-sources`, `--min-num-workers`, `--min-secondary-worker-fraction`, `--multizone`, `--network`, `--no-address`, `--node-group`, `--num-driver-pool-local-ssds`, `--num-master-local-ssds`, `--num-masters`, `--num-secondary-worker-local-ssds`, `--num-secondary-workers`, `--num-worker-local-ssds`, `--num-workers`, `--optional-components`, `--private-ipv6-google-access-type`, `--properties`, `--public-ip-address`, `--requested-run-duration`, `--reservation`, `--reservation-affinity`, `--resource-manager-tags`, `--scheduling-timeout`, `--scopes`, `--secondary-worker-accelerator`, `--secondary-worker-attached-disks`, `--secondary-worker-boot-disk-size`, `--secondary-worker-boot-disk-type`, `--secondary-worker-flexible-config`, `--secondary-worker-instance-flexibility-policy-file`, `--secondary-worker-instance-selection`, `--secondary-worker-local-ssd-interface`, `--secondary-worker-machine-types`, `--secondary-worker-standard-capacity-base`, `--secondary-worker-standard-capacity-percent-above-base`, `--secondary-worker-type`, `--secure-multi-tenancy-user-mapping`, `--service-account`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--single-node`, `--stop-expiration-time`, `--stop-max-age`, `--stop-max-idle`, `--subnet`, `--tags`, `--temp-bucket`, `--worker-accelerator`, `--worker-attached-disks`, `--worker-boot-disk-provisioned-iops`, `--worker-boot-disk-provisioned-throughput`, `--worker-boot-disk-size`, `--worker-boot-disk-type`, `--worker-flexible-config`, `--worker-instance-flexibility-policy-file`, `--worker-instance-selection`, `--worker-local-ssd-interface`, `--worker-machine-type`, `--worker-machine-types`, `--worker-min-cpu-platform` | `--config-file`, `--request-id` |
| `clusters delete` | Partial | `--region` | `--async` | `--graceful-termination-timeout`, `--request-id` |
| `clusters describe` | Full | `--region` |  |  |
| `clusters diagnose` | Partial | `--job-ids`, `--region`, `--tarball-gcs-dir`, `--yarn-application-ids` | `--end-time`, `--start-time`, `--tarball-access` |  |
| `clusters export` | Partial | `--region` | `--destination` |  |
| `clusters get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `clusters gke create` | Partial | `--region` | `--async`, `--gke-cluster`, `--gke-cluster-location`, `--history-server-cluster`, `--history-server-cluster-region`, `--metastore-service`, `--metastore-service-location`, `--namespace`, `--pools`, `--properties`, `--setup-workload-identity`, `--spark-engine-version`, `--staging-bucket` | `--config-file`, `--request-id` |
| `clusters import` | Partial | `--region` | `--async`, `--source` | `--config-file` |
| `clusters list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by` |  |
| `clusters set-iam-policy` | Full | `--region` |  |  |
| `clusters start` | Partial | `--region` | `--async` | `--request-id` |
| `clusters stop` | Partial | `--region` | `--async` | `--request-id` |
| `clusters update` | Partial | `--graceful-decommission-timeout`, `--region` | `--add-user-mappings`, `--async`, `--autoscaling-policy`, `--clear-labels`, `--delete-expiration-time`, `--delete-max-age`, `--delete-max-idle`, `--disable-autoscaling`, `--identity-config-file`, `--min-secondary-worker-fraction`, `--no-delete-max-age`, `--no-delete-max-idle`, `--no-stop-max-age`, `--no-stop-max-idle`, `--num-secondary-workers`, `--num-workers`, `--remove-labels`, `--remove-user-mappings`, `--secondary-worker-flexible-config`, `--stop-expiration-time`, `--stop-max-age`, `--stop-max-idle`, `--update-labels`, `--worker-flexible-config` | `--config-file`, `--request-id`, `--update-mask` |
| `jobs delete` | Full | `--region` |  |  |
| `jobs describe` | Full | `--region` |  |  |
| `jobs get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `jobs kill` | Partial | `--region` | `--async` |  |
| `jobs list` | Partial | `--cluster`, `--filter`, `--page-size`, `--region`, `--state-filter` | `--limit`, `--sort-by` |  |
| `jobs set-iam-policy` | Full | `--region` |  |  |
| `jobs update` | Partial | `--region` | `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `jobs wait` | Full | `--region` |  | `--timeout` |
| `node-groups describe` | Full | `--cluster`, `--region` |  |  |
| `node-groups resize` | Full | `--cluster`, `--graceful-decommission-timeout`, `--region`, `--size` |  | `--request-id` |
| `operations cancel` | Full | `--region` |  |  |
| `operations delete` | Full | `--region` |  |  |
| `operations describe` | Full | `--region` |  |  |
| `operations get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `operations list` | Partial | `--filter`, `--page-size`, `--region` | `--cluster`, `--limit`, `--sort-by`, `--state-filter` |  |
| `operations set-iam-policy` | Full | `--region` |  |  |
| `workflow-templates create` | Partial | `--region` | `--dag-timeout`, `--kms-key`, `--labels` | `--source` |
| `workflow-templates delete` | Full | `--region` |  |  |
| `workflow-templates describe` | Full | `--region` |  |  |
| `workflow-templates export` | Partial | `--region` | `--destination` |  |
| `workflow-templates get-iam-policy` | Full | `--region` |  |  |
| `workflow-templates import` | Full | `--region`, `--source` |  |  |
| `workflow-templates instantiate` | Partial | `--parameters`, `--region` | `--async` | `--request-id`, `--version` |
| `workflow-templates instantiate-from-file` | Partial | `--region` | `--async`, `--file` | `--parameters`, `--request-id`, `--source` |
| `workflow-templates list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by` |  |
| `workflow-templates remove-dag-timeout` | Full | `--region` |  |  |
| `workflow-templates remove-job` | Full | `--region`, `--step-id` |  |  |
| `workflow-templates set-cluster-selector` | Partial | `--region` | `--cluster-labels` | `--source` |
| `workflow-templates set-dag-timeout` | Full | `--dag-timeout`, `--region` |  |  |
| `workflow-templates set-iam-policy` | Full | `--region` |  |  |
| `workflow-templates set-managed-cluster` | Partial | `--region`, `--zone` | `--auto-zone-exclude-zones`, `--autoscaling-policy`, `--bucket`, `--cluster-name`, `--cluster-type`, `--confidential-compute`, `--confidential-compute-type`, `--dataproc-metastore`, `--enable-component-gateway`, `--enable-kerberos`, `--enable-ssh`, `--engine`, `--identity-config-file`, `--image`, `--image-version`, `--initialization-action-timeout`, `--initialization-actions`, `--kerberos-config-file`, `--kerberos-kms-key`, `--kerberos-kms-key-keyring`, `--kerberos-kms-key-location`, `--kerberos-kms-key-project`, `--kerberos-root-principal-password-uri`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--master-accelerator`, `--master-attached-disks`, `--master-boot-disk-provisioned-iops`, `--master-boot-disk-provisioned-throughput`, `--master-boot-disk-size`, `--master-boot-disk-type`, `--master-flexible-config`, `--master-instance-flexibility-policy-file`, `--master-instance-selection`, `--master-local-ssd-interface`, `--master-machine-type`, `--master-machine-types`, `--master-min-cpu-platform`, `--metadata`, `--metric-overrides`, `--metric-overrides-file`, `--metric-sources`, `--min-num-workers`, `--min-secondary-worker-fraction`, `--multizone`, `--network`, `--no-address`, `--node-group`, `--num-master-local-ssds`, `--num-masters`, `--num-secondary-worker-local-ssds`, `--num-secondary-workers`, `--num-worker-local-ssds`, `--num-workers`, `--optional-components`, `--private-ipv6-google-access-type`, `--properties`, `--public-ip-address`, `--reservation`, `--reservation-affinity`, `--resource-manager-tags`, `--scopes`, `--secondary-worker-accelerator`, `--secondary-worker-attached-disks`, `--secondary-worker-boot-disk-size`, `--secondary-worker-boot-disk-type`, `--secondary-worker-flexible-config`, `--secondary-worker-instance-flexibility-policy-file`, `--secondary-worker-instance-selection`, `--secondary-worker-local-ssd-interface`, `--secondary-worker-machine-types`, `--secondary-worker-standard-capacity-base`, `--secondary-worker-standard-capacity-percent-above-base`, `--secondary-worker-type`, `--secure-multi-tenancy-user-mapping`, `--service-account`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--single-node`, `--subnet`, `--tags`, `--temp-bucket`, `--worker-accelerator`, `--worker-attached-disks`, `--worker-boot-disk-provisioned-iops`, `--worker-boot-disk-provisioned-throughput`, `--worker-boot-disk-size`, `--worker-boot-disk-type`, `--worker-flexible-config`, `--worker-instance-flexibility-policy-file`, `--worker-instance-selection`, `--worker-local-ssd-interface`, `--worker-machine-type`, `--worker-machine-types`, `--worker-min-cpu-platform` | `--source` |

**Missing:** `batches submit pyspark`, `batches submit pyspark-notebook`, `batches submit spark`, `batches submit spark-r`, `batches submit spark-sql`, `jobs submit flink`, `jobs submit hadoop`, `jobs submit hive`, `jobs submit pig`, `jobs submit presto`, `jobs submit pyspark`, `jobs submit spark`, `jobs submit spark-r`, `jobs submit spark-sql`, `jobs submit trino`, `workflow-templates add-job hadoop`, `workflow-templates add-job hive`, `workflow-templates add-job pig`, `workflow-templates add-job presto`, `workflow-templates add-job pyspark`, `workflow-templates add-job spark`, `workflow-templates add-job spark-r`, `workflow-templates add-job spark-sql`, `workflow-templates add-job trino`

### gcloud datastore

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `indexes cleanup` | Partial |  | `--database` | `--file` |
| `indexes create` | Partial |  | `--database` | `--ancestor`, `--file`, `--kind`, `--property` |
| `indexes describe` | Full |  |  |  |
| `indexes list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations cancel` | Full |  |  |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Stub:** `export`, `import`

**Missing:** `operations delete`

### gcloud datastream

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `connection-profiles create` | Partial | `--location` | `--bucket`, `--ca-certificate`, `--client-certificate`, `--client-key`, `--database-service`, `--dataverse-environment-url`, `--dataverse-oauth-client-id`, `--dataverse-oauth-client-secret`, `--dataverse-prompt-for-oauth-client-secret`, `--dataverse-secret-manager-stored-oauth-client-secret`, `--dataverse-tenant-id`, `--display-name`, `--endpoint-mode`, `--force`, `--forward-ssh-hostname`, `--forward-ssh-password`, `--forward-ssh-port`, `--forward-ssh-private-key`, `--forward-ssh-username`, `--labels`, `--mongodb-additional-options`, `--mongodb-ca-certificate`, `--mongodb-direct-connection`, `--mongodb-host-addresses`, `--mongodb-password`, `--mongodb-prompt-for-password`, `--mongodb-replica-set`, `--mongodb-secret-manager-stored-password`, `--mongodb-srv-connection-format`, `--mongodb-standard-connection-format`, `--mongodb-tls`, `--mongodb-username`, `--mysql-hostname`, `--mysql-password`, `--mysql-port`, `--mysql-prompt-for-password`, `--mysql-secret-manager-stored-password`, `--mysql-username`, `--oracle-ca-certificate`, `--oracle-hostname`, `--oracle-password`, `--oracle-port`, `--oracle-prompt-for-password`, `--oracle-secret-manager-stored-password`, `--oracle-server-certificate-distinguished-name`, `--oracle-username`, `--postgresql-ca-certificate`, `--postgresql-client-certificate`, `--postgresql-client-key`, `--postgresql-database`, `--postgresql-hostname`, `--postgresql-password`, `--postgresql-port`, `--postgresql-prompt-for-password`, `--postgresql-secret-manager-stored-password`, `--postgresql-server-certificate-hostname`, `--postgresql-username`, `--private-connection`, `--root-path`, `--salesforce-domain`, `--salesforce-marketing-cloud-oauth-client-id`, `--salesforce-marketing-cloud-oauth-client-secret`, `--salesforce-marketing-cloud-prompt-for-oauth-client-secret`, `--salesforce-marketing-cloud-secret-manager-stored-oauth-client-secret`, `--salesforce-marketing-cloud-subdomain`, `--salesforce-oauth2-client-id`, `--salesforce-oauth2-client-secret`, `--salesforce-password`, `--salesforce-prompt-for-oauth2-client-secret`, `--salesforce-prompt-for-password`, `--salesforce-prompt-for-security-token`, `--salesforce-secret-manager-stored-oauth2-client-secret`, `--salesforce-secret-manager-stored-password`, `--salesforce-secret-manager-stored-security-token`, `--salesforce-security-token`, `--salesforce-username`, `--servicenow-instance`, `--servicenow-oauth-client-id`, `--servicenow-oauth-client-secret`, `--servicenow-password`, `--servicenow-prompt-for-oauth-client-secret`, `--servicenow-prompt-for-password`, `--servicenow-secret-manager-stored-oauth-client-secret`, `--servicenow-secret-manager-stored-password`, `--servicenow-username`, `--spanner-database`, `--spanner-host`, `--sqlserver-database`, `--sqlserver-hostname`, `--sqlserver-password`, `--sqlserver-port`, `--sqlserver-prompt-for-password`, `--sqlserver-secret-manager-stored-password`, `--sqlserver-username`, `--static-ip-connectivity`, `--type` | `--async`, `--config-file` |
| `connection-profiles delete` | Partial | `--location` | `--endpoint-mode` | `--async` |
| `connection-profiles describe` | Partial | `--location` | `--endpoint-mode` |  |
| `connection-profiles discover` | Partial | `--location` | `--connection-profile-name`, `--connection-profile-object-file`, `--endpoint-mode`, `--full-hierarchy`, `--hierarchy-depth`, `--mysql-rdbms-file`, `--oracle-rdbms-file`, `--postgresql-rdbms-file`, `--recursive`, `--recursive-depth`, `--sqlserver-rdbms-file` | `--config-file` |
| `connection-profiles list` | Partial | `--filter`, `--location` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `connection-profiles update` | Partial | `--location` | `--bucket`, `--ca-certificate`, `--clear-labels`, `--client-certificate`, `--client-key`, `--database-service`, `--dataverse-environment-url`, `--dataverse-oauth-client-id`, `--dataverse-oauth-client-secret`, `--dataverse-prompt-for-oauth-client-secret`, `--dataverse-secret-manager-stored-oauth-client-secret`, `--dataverse-tenant-id`, `--display-name`, `--endpoint-mode`, `--force`, `--forward-ssh-hostname`, `--forward-ssh-password`, `--forward-ssh-port`, `--forward-ssh-private-key`, `--forward-ssh-username`, `--mongodb-additional-options`, `--mongodb-ca-certificate`, `--mongodb-direct-connection`, `--mongodb-host-addresses`, `--mongodb-password`, `--mongodb-prompt-for-password`, `--mongodb-replica-set`, `--mongodb-secret-manager-stored-password`, `--mongodb-srv-connection-format`, `--mongodb-standard-connection-format`, `--mongodb-tls`, `--mongodb-username`, `--mysql-hostname`, `--mysql-password`, `--mysql-port`, `--mysql-prompt-for-password`, `--mysql-secret-manager-stored-password`, `--mysql-username`, `--oracle-ca-certificate`, `--oracle-hostname`, `--oracle-password`, `--oracle-port`, `--oracle-prompt-for-password`, `--oracle-secret-manager-stored-password`, `--oracle-server-certificate-distinguished-name`, `--oracle-username`, `--postgresql-ca-certificate`, `--postgresql-client-certificate`, `--postgresql-client-key`, `--postgresql-database`, `--postgresql-hostname`, `--postgresql-password`, `--postgresql-port`, `--postgresql-prompt-for-password`, `--postgresql-secret-manager-stored-password`, `--postgresql-server-certificate-hostname`, `--postgresql-username`, `--private-connection`, `--remove-labels`, `--root-path`, `--salesforce-domain`, `--salesforce-marketing-cloud-oauth-client-id`, `--salesforce-marketing-cloud-oauth-client-secret`, `--salesforce-marketing-cloud-prompt-for-oauth-client-secret`, `--salesforce-marketing-cloud-secret-manager-stored-oauth-client-secret`, `--salesforce-marketing-cloud-subdomain`, `--salesforce-oauth2-client-id`, `--salesforce-oauth2-client-secret`, `--salesforce-password`, `--salesforce-prompt-for-oauth2-client-secret`, `--salesforce-prompt-for-password`, `--salesforce-prompt-for-security-token`, `--salesforce-secret-manager-stored-oauth2-client-secret`, `--salesforce-secret-manager-stored-password`, `--salesforce-secret-manager-stored-security-token`, `--salesforce-security-token`, `--salesforce-username`, `--servicenow-instance`, `--servicenow-oauth-client-id`, `--servicenow-oauth-client-secret`, `--servicenow-password`, `--servicenow-prompt-for-oauth-client-secret`, `--servicenow-prompt-for-password`, `--servicenow-secret-manager-stored-oauth-client-secret`, `--servicenow-secret-manager-stored-password`, `--servicenow-username`, `--spanner-host`, `--sqlserver-database`, `--sqlserver-hostname`, `--sqlserver-password`, `--sqlserver-port`, `--sqlserver-prompt-for-password`, `--sqlserver-secret-manager-stored-password`, `--sqlserver-username`, `--static-ip-connectivity`, `--type`, `--update-labels` | `--async`, `--config-file`, `--update-mask` |
| `locations describe` | Partial |  | `--endpoint-mode` |  |
| `locations list` | Partial | `--filter` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `objects describe` | Partial | `--location`, `--stream` | `--endpoint-mode` |  |
| `objects list` | Partial | `--filter`, `--location`, `--stream` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `objects lookup` | Partial | `--location`, `--stream` | `--endpoint-mode`, `--mysql-database`, `--mysql-table`, `--oracle-schema`, `--oracle-table`, `--postgresql-schema`, `--postgresql-table`, `--salesforce-object-name`, `--spanner-schema`, `--spanner-table`, `--sqlserver-schema`, `--sqlserver-table` | `--config-file` |
| `objects start-backfill` | Partial | `--location`, `--sql-where-clause`, `--stream` | `--endpoint-mode` |  |
| `objects stop-backfill` | Partial | `--location`, `--stream` | `--endpoint-mode` |  |
| `operations cancel` | Partial | `--location` | `--endpoint-mode` |  |
| `operations delete` | Partial | `--location` | `--endpoint-mode` |  |
| `operations describe` | Partial | `--location` | `--endpoint-mode` |  |
| `operations list` | Partial | `--filter`, `--location` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `private-connections create` | Partial | `--location` | `--display-name`, `--endpoint-mode`, `--labels`, `--network-attachment`, `--subnet`, `--validate-only`, `--vpc` | `--async`, `--config-file` |
| `private-connections delete` | Partial | `--location` | `--endpoint-mode`, `--force` | `--async` |
| `private-connections describe` | Partial | `--location` | `--endpoint-mode` |  |
| `private-connections list` | Partial | `--filter`, `--location` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `routes create` | Partial | `--location`, `--private-connection` | `--destination-address`, `--destination-port`, `--display-name`, `--endpoint-mode`, `--labels` | `--async`, `--config-file` |
| `routes delete` | Partial | `--location`, `--private-connection` | `--endpoint-mode` | `--async` |
| `routes describe` | Partial | `--location`, `--private-connection` | `--endpoint-mode` |  |
| `routes list` | Partial | `--filter`, `--location`, `--private-connection` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `streams create` | Partial | `--location` | `--backfill-all`, `--backfill-none`, `--bigquery-destination-config`, `--dataverse-source-config`, `--destination`, `--display-name`, `--endpoint-mode`, `--force`, `--gcs-destination-config`, `--labels`, `--mongodb-excluded-objects`, `--mongodb-source-config`, `--mysql-excluded-objects`, `--mysql-source-config`, `--oracle-excluded-objects`, `--oracle-source-config`, `--postgresql-excluded-objects`, `--postgresql-source-config`, `--rule-sets`, `--saas-excluded-objects`, `--salesforce-excluded-objects`, `--salesforce-marketing-cloud-source-config`, `--salesforce-source-config`, `--servicenow-source-config`, `--source`, `--spanner-excluded-objects`, `--spanner-source-config`, `--sqlserver-excluded-objects`, `--sqlserver-source-config`, `--validate-only` | `--async`, `--config-file` |
| `streams delete` | Partial | `--location` | `--endpoint-mode` | `--async` |
| `streams describe` | Partial | `--location` | `--endpoint-mode` |  |
| `streams list` | Partial | `--filter`, `--location` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `streams update` | Partial | `--location`, `--update-mask` | `--backfill-all`, `--backfill-none`, `--bigquery-destination-config`, `--clear-labels`, `--dataverse-source-config`, `--destination`, `--display-name`, `--endpoint-mode`, `--force`, `--gcs-destination-config`, `--mongodb-excluded-objects`, `--mongodb-source-config`, `--mysql-excluded-objects`, `--mysql-source-config`, `--oracle-excluded-objects`, `--oracle-source-config`, `--postgresql-excluded-objects`, `--postgresql-source-config`, `--remove-labels`, `--rule-sets`, `--saas-excluded-objects`, `--salesforce-excluded-objects`, `--salesforce-marketing-cloud-source-config`, `--salesforce-source-config`, `--servicenow-source-config`, `--source`, `--spanner-excluded-objects`, `--spanner-source-config`, `--sqlserver-excluded-objects`, `--sqlserver-source-config`, `--state`, `--update-labels`, `--validate-only` | `--async`, `--config-file` |

**Missing:** `locations fetch-static-ips`

### gcloud deploy

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `automation-runs cancel` | Full | `--delivery-pipeline`, `--region` |  |  |
| `automation-runs describe` | Full | `--delivery-pipeline`, `--region` |  |  |
| `automation-runs list` | Partial | `--delivery-pipeline`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `automations delete` | Full | `--delivery-pipeline`, `--region` |  |  |
| `automations describe` | Full | `--delivery-pipeline`, `--region` |  |  |
| `automations export` | Partial | `--delivery-pipeline`, `--region` | `--destination` |  |
| `automations list` | Partial | `--delivery-pipeline`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `custom-target-types add-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `custom-target-types delete` | Partial | `--region` | `--async` |  |
| `custom-target-types describe` | Full | `--region` |  |  |
| `custom-target-types export` | Partial | `--region` | `--destination` |  |
| `custom-target-types get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `custom-target-types list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `custom-target-types remove-iam-policy-binding` | Partial | `--all`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `custom-target-types set-iam-policy` | Full | `--region` |  |  |
| `delivery-pipelines add-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `delivery-pipelines delete` | Partial | `--force`, `--region` | `--async` |  |
| `delivery-pipelines describe` | Full | `--region` |  |  |
| `delivery-pipelines export` | Partial | `--region` | `--destination` |  |
| `delivery-pipelines get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `delivery-pipelines list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `delivery-pipelines remove-iam-policy-binding` | Partial | `--all`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `delivery-pipelines set-iam-policy` | Full | `--region` |  |  |
| `deploy-policies add-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `deploy-policies delete` | Partial | `--region` | `--async` |  |
| `deploy-policies describe` | Full | `--region` |  |  |
| `deploy-policies export` | Partial | `--region` | `--destination` |  |
| `deploy-policies get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `deploy-policies remove-iam-policy-binding` | Partial | `--all`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `deploy-policies set-iam-policy` | Full | `--region` |  |  |
| `job-runs describe` | Full | `--delivery-pipeline`, `--region`, `--release`, `--rollout` |  |  |
| `job-runs list` | Partial | `--delivery-pipeline`, `--filter`, `--page-size`, `--region`, `--release`, `--rollout` | `--limit`, `--sort-by`, `--uri` |  |
| `job-runs terminate` | Partial | `--delivery-pipeline`, `--region`, `--release`, `--rollout` | `--override-deploy-policies` |  |
| `releases abandon` | Full | `--delivery-pipeline`, `--region` |  |  |
| `releases create` | Partial | `--delivery-pipeline`, `--override-deploy-policies`, `--region` | `--annotations`, `--build-artifacts`, `--deploy-parameters`, `--description`, `--disable-initial-rollout`, `--docker-version`, `--enable-initial-rollout`, `--from-k8s-manifest`, `--from-run-manifest`, `--gcs-source-staging-dir`, `--helm-version`, `--ignore-file`, `--images`, `--initial-rollout-annotations`, `--initial-rollout-labels`, `--initial-rollout-phase-id`, `--kpt-version`, `--kubectl-version`, `--kustomize-version`, `--labels`, `--skaffold-file`, `--skaffold-version`, `--source`, `--to-target` | `--config-file`, `--validate-only` |
| `releases describe` | Full | `--delivery-pipeline`, `--region` |  |  |
| `releases list` | Partial | `--delivery-pipeline`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `releases promote` | Partial | `--delivery-pipeline`, `--region`, `--rollout-id`, `--to-target` | `--annotations`, `--labels`, `--override-deploy-policies`, `--release`, `--starting-phase-id` |  |
| `rollouts advance` | Full | `--delivery-pipeline`, `--override-deploy-policies`, `--phase-id`, `--region`, `--release` |  |  |
| `rollouts approve` | Full | `--delivery-pipeline`, `--override-deploy-policies`, `--region`, `--release` |  |  |
| `rollouts cancel` | Full | `--delivery-pipeline`, `--override-deploy-policies`, `--region`, `--release` |  |  |
| `rollouts describe` | Full | `--delivery-pipeline`, `--region`, `--release` |  |  |
| `rollouts ignore-job` | Full | `--delivery-pipeline`, `--job-id`, `--override-deploy-policies`, `--phase-id`, `--region`, `--release` |  |  |
| `rollouts list` | Partial | `--delivery-pipeline`, `--filter`, `--page-size`, `--region`, `--release` | `--limit`, `--sort-by`, `--uri` |  |
| `rollouts reject` | Full | `--delivery-pipeline`, `--override-deploy-policies`, `--region`, `--release` |  |  |
| `rollouts retry-job` | Full | `--delivery-pipeline`, `--job-id`, `--override-deploy-policies`, `--phase-id`, `--region`, `--release` |  |  |
| `targets add-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `targets delete` | Full | `--region` |  |  |
| `targets describe` | Partial | `--region` | `--delivery-pipeline`, `--list-all-pipelines`, `--skip-pipeline-lookup` |  |
| `targets export` | Partial | `--region` | `--destination` |  |
| `targets get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `targets list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `targets redeploy` | Partial | `--delivery-pipeline`, `--description`, `--override-deploy-policies`, `--region`, `--rollout-id`, `--starting-phase-id` | `--annotations`, `--labels` | `--release` |
| `targets remove-iam-policy-binding` | Partial | `--all`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `targets rollback` | Partial | `--delivery-pipeline`, `--description`, `--override-deploy-policies`, `--region`, `--release`, `--rollout-id`, `--starting-phase-id` | `--annotations`, `--labels` |  |
| `targets set-iam-policy` | Full | `--region` |  |  |

**Stub:** `apply`, `delete`, `get-config`

### gcloud deployment-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `deployments cancel-preview` | Full | `--async`, `--fingerprint` |  | `--poll-interval` |
| `deployments create` | Partial | `--async`, `--description`, `--preview` | `--automatic-rollback-on-error`, `--composite-type`, `--config`, `--labels`, `--properties`, `--template` | `--config-file`, `--create-policy`, `--poll-interval` |
| `deployments delete` | Full | `--async`, `--delete-policy` |  | `--poll-interval` |
| `deployments describe` | Full |  |  |  |
| `deployments list` | Partial | `--filter` | `--limit`, `--page-size`, `--simple-list`, `--sort-by`, `--uri` |  |
| `deployments stop` | Full | `--async`, `--fingerprint` |  | `--poll-interval` |
| `deployments update` | Partial | `--async`, `--create-policy`, `--delete-policy`, `--description`, `--preview` | `--composite-type`, `--config`, `--fingerprint`, `--properties`, `--remove-labels`, `--template`, `--update-labels` | `--config-file`, `--poll-interval` |
| `manifests describe` | Full | `--deployment` |  |  |
| `manifests list` | Partial | `--deployment`, `--filter` | `--limit`, `--page-size`, `--simple-list`, `--sort-by`, `--uri` |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter` | `--limit`, `--page-size`, `--simple-list`, `--sort-by`, `--uri` |  |
| `operations wait` | Full |  |  | `--poll-interval` |
| `resources describe` | Full | `--deployment` |  |  |
| `resources list` | Partial | `--deployment`, `--filter` | `--limit`, `--page-size`, `--simple-list`, `--sort-by`, `--uri` |  |
| `types list` | Partial | `--filter` | `--limit`, `--page-size` |  |

### gcloud design-center

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  | `--timeout` |
| `spaces create` | Partial | `--location` | `--description`, `--display-name`, `--enable-gcp-shared-templates`, `--gcs-bucket`, `--tags` | `--config-file` |
| `spaces delete` | Full | `--force`, `--location` |  |  |
| `spaces describe` | Full | `--location` |  |  |
| `spaces get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `spaces list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `spaces set-iam-policy` | Full | `--location` |  |  |
| `spaces test-iam-permissions` | Full | `--location`, `--permissions` |  |  |
| `spaces update` | Partial | `--location` | `--description`, `--display-name`, `--enable-gcp-shared-templates`, `--gcs-bucket` | `--config-file`, `--update-mask` |

**Missing:** `spaces application-templates commit`, `spaces application-templates components connections create`, `spaces application-templates components connections delete`, `spaces application-templates components connections describe`, `spaces application-templates components connections list`, `spaces application-templates components connections update`, `spaces application-templates components create`, `spaces application-templates components delete`, `spaces application-templates components describe`, `spaces application-templates components list`, `spaces application-templates components update`, `spaces application-templates create`, `spaces application-templates delete`, `spaces application-templates describe`, `spaces application-templates export`, `spaces application-templates generate`, `spaces application-templates import`, `spaces application-templates import-iac`, `spaces application-templates list`, `spaces application-templates revisions delete`, `spaces application-templates revisions describe`, `spaces application-templates revisions export`, `spaces application-templates revisions generate`, `spaces application-templates revisions list`, `spaces application-templates update`, `spaces applications create`, `spaces applications delete`, `spaces applications deploy`, `spaces applications describe`, `spaces applications generate`, `spaces applications import-iac`, `spaces applications list`, `spaces applications preview`, `spaces applications recommend-iam-roles`, `spaces applications update`, `spaces catalogs create`, `spaces catalogs delete`, `spaces catalogs describe`, `spaces catalogs list`, `spaces catalogs shares create`, `spaces catalogs shares delete`, `spaces catalogs shares describe`, `spaces catalogs shares list`, `spaces catalogs shares sync`, `spaces catalogs templates create`, `spaces catalogs templates delete`, `spaces catalogs templates describe`, `spaces catalogs templates list`, `spaces catalogs templates revisions create`, `spaces catalogs templates revisions delete`, `spaces catalogs templates revisions describe`, `spaces catalogs templates revisions list`, `spaces catalogs templates update`, `spaces catalogs update`, `spaces shared-templates describe`, `spaces shared-templates list`, `spaces shared-templates revisions describe`, `spaces shared-templates revisions list`

### gcloud developer-connect

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `connections create` | Partial | `--location` | `--annotations`, `--async`, `--bitbucket-cloud-config-authorizer-credential-user-token-secret-version`, `--bitbucket-cloud-config-read-authorizer-credential-user-token-secret-version`, `--bitbucket-cloud-config-webhook-secret-version`, `--bitbucket-cloud-config-workspace`, `--bitbucket-data-center-config-authorizer-credential-user-token-secret-version`, `--bitbucket-data-center-config-host-uri`, `--bitbucket-data-center-config-read-authorizer-credential-user-token-secret-version`, `--bitbucket-data-center-config-service-directory`, `--bitbucket-data-center-config-ssl-ca-certificate`, `--bitbucket-data-center-config-webhook-secret-version`, `--crypto-key-config-reference`, `--disabled`, `--etag`, `--git-proxy-config-enabled`, `--github-config-app`, `--github-config-app-installation-id`, `--github-config-authorizer-credential-oauth-token-secret-version`, `--github-enterprise-config-app-id`, `--github-enterprise-config-app-installation-id`, `--github-enterprise-config-host-uri`, `--github-enterprise-config-organization`, `--github-enterprise-config-private-key-secret-version`, `--github-enterprise-config-service-directory`, `--github-enterprise-config-ssl-ca-certificate`, `--github-enterprise-config-webhook-secret-version`, `--gitlab-config-authorizer-credential-user-token-secret-version`, `--gitlab-config-read-authorizer-credential-user-token-secret-version`, `--gitlab-config-webhook-secret-version`, `--gitlab-enterprise-config-authorizer-credential-user-token-secret-version`, `--gitlab-enterprise-config-host-uri`, `--gitlab-enterprise-config-read-authorizer-credential-user-token-secret-version`, `--gitlab-enterprise-config-service-directory`, `--gitlab-enterprise-config-ssl-ca-certificate`, `--gitlab-enterprise-config-webhook-secret-version`, `--http-config-basic-authentication-password-secret-version`, `--http-config-basic-authentication-username`, `--http-config-bearer-token-authentication-secret-version`, `--http-config-host-uri`, `--http-config-service-directory`, `--http-config-ssl-ca-certificate`, `--key-ring`, `--labels`, `--namespace`, `--request-id`, `--secret`, `--secure-source-manager-instance-config`, `--validate-only` | `--config-file` |
| `connections delete` | Partial | `--location` | `--async`, `--etag`, `--request-id`, `--validate-only` |  |
| `connections describe` | Full | `--location` |  |  |
| `connections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `connections update` | Partial | `--location` | `--allow-missing`, `--annotations`, `--async`, `--bitbucket-cloud-config-authorizer-credential-user-token-secret-version`, `--bitbucket-cloud-config-read-authorizer-credential-user-token-secret-version`, `--bitbucket-cloud-config-workspace`, `--bitbucket-data-center-config-authorizer-credential-user-token-secret-version`, `--bitbucket-data-center-config-host-uri`, `--bitbucket-data-center-config-read-authorizer-credential-user-token-secret-version`, `--bitbucket-data-center-config-service-directory`, `--bitbucket-data-center-config-ssl-ca-certificate`, `--clear-annotations`, `--clear-bitbucket-cloud-config`, `--clear-bitbucket-data-center-config`, `--clear-crypto-key-config`, `--clear-git-proxy-config`, `--clear-github-config`, `--clear-github-enterprise-config`, `--clear-github-enterprise-config-private-key-secret-version`, `--clear-github-enterprise-config-webhook-secret-version`, `--clear-gitlab-config`, `--clear-gitlab-enterprise-config`, `--clear-http-config`, `--clear-http-config-basic-authentication-password-secret-version`, `--clear-http-config-bearer-token-authentication-secret-version`, `--clear-labels`, `--crypto-key-config-reference`, `--disabled`, `--etag`, `--git-proxy-config-enabled`, `--github-config-app-installation-id`, `--github-config-authorizer-credential-oauth-token-secret-version`, `--github-enterprise-config-app-id`, `--github-enterprise-config-app-installation-id`, `--github-enterprise-config-host-uri`, `--github-enterprise-config-private-key-secret-version`, `--github-enterprise-config-service-directory`, `--github-enterprise-config-ssl-ca-certificate`, `--github-enterprise-config-webhook-secret-version`, `--gitlab-config-authorizer-credential-user-token-secret-version`, `--gitlab-config-read-authorizer-credential-user-token-secret-version`, `--gitlab-enterprise-config-authorizer-credential-user-token-secret-version`, `--gitlab-enterprise-config-host-uri`, `--gitlab-enterprise-config-read-authorizer-credential-user-token-secret-version`, `--gitlab-enterprise-config-service-directory`, `--gitlab-enterprise-config-ssl-ca-certificate`, `--http-config-basic-authentication-password-secret-version`, `--http-config-basic-authentication-username`, `--http-config-bearer-token-authentication-secret-version`, `--http-config-service-directory`, `--http-config-ssl-ca-certificate`, `--key-ring`, `--labels`, `--namespace`, `--remove-annotations`, `--remove-labels`, `--request-id`, `--secret`, `--update-annotations`, `--update-labels`, `--validate-only` | `--config-file`, `--update-mask` |
| `insights-configs create` | Partial | `--location` | `--app-hub-application`, `--artifact-config`, `--target-projects` | `--config-file` |
| `insights-configs delete` | Partial | `--location` | `--async`, `--etag`, `--request-id`, `--validate-only` |  |
| `insights-configs describe` | Full | `--location` |  |  |
| `insights-configs list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `insights-configs update` | Partial | `--location` | `--artifact-uri`, `--build-project`, `--run-discovery` | `--config-file` |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  | `--timeout` |

**Missing:** `account-connectors create`, `account-connectors delete`, `account-connectors describe`, `account-connectors list`, `account-connectors update`, `connections git-repository-links create`, `connections git-repository-links delete`, `connections git-repository-links describe`, `connections git-repository-links fetch-read-token`, `connections git-repository-links fetch-read-write-token`, `connections git-repository-links list`, `insights-configs deployment-events describe`, `insights-configs deployment-events list`

### gcloud developer-knowledge

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `answer-query` | Full | `--query`, `--query-filter` |  |  |
| `documents describe` | Full | `--view` |  |  |
| `documents search-chunks` | Full | `--filter`, `--limit`, `--page-size`, `--query`, `--query-filter`, `--sort-by` |  |  |

### gcloud dns

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `dns-keys describe` | Full | `--zone` |  | `--digest-type` |
| `dns-keys list` | Partial | `--filter`, `--limit`, `--zone` | `--sort-by` | `--digest-type` |
| `managed-zones create` | Partial |  | `--denial-of-existence`, `--description`, `--dns-name`, `--dnssec-state`, `--forwarding-targets`, `--gkeclusters`, `--ksk-algorithm`, `--ksk-key-length`, `--labels`, `--location`, `--log-dns-queries`, `--managed-reverse-lookup`, `--networks`, `--private-forwarding-targets`, `--service-directory-namespace`, `--target-network`, `--target-project`, `--visibility`, `--zsk-algorithm`, `--zsk-key-length` | `--config-file` |
| `managed-zones delete` | Partial |  | `--location` |  |
| `managed-zones describe` | Partial |  | `--location` |  |
| `managed-zones get-iam-policy` | Full |  |  |  |
| `managed-zones list` | Partial | `--filter`, `--limit` | `--location`, `--page-size`, `--sort-by`, `--uri` | `--dns-name` |
| `managed-zones set-iam-policy` | Partial |  | `--policy-file` |  |
| `managed-zones update` | Partial |  | `--async`, `--clear-labels`, `--denial-of-existence`, `--description`, `--dnssec-state`, `--forwarding-targets`, `--gkeclusters`, `--ksk-algorithm`, `--ksk-key-length`, `--location`, `--log-dns-queries`, `--managed-reverse-lookup`, `--networks`, `--private-forwarding-targets`, `--remove-labels`, `--target-network`, `--target-project`, `--update-labels`, `--zsk-algorithm`, `--zsk-key-length` | `--config-file` |
| `operations describe` | Full | `--zone` |  |  |
| `operations list` | Partial | `--filter`, `--limit` | `--sort-by`, `--zones` |  |
| `policies create` | Partial |  | `--alternative-name-servers`, `--description`, `--enable-dns64-all-queries`, `--enable-inbound-forwarding`, `--enable-logging`, `--networks`, `--private-alternative-name-servers` | `--config-file` |
| `policies delete` | Full |  |  |  |
| `policies describe` | Full |  |  |  |
| `policies list` | Partial | `--filter`, `--limit` | `--page-size`, `--sort-by`, `--uri` |  |
| `policies update` | Partial |  | `--alternative-name-servers`, `--description`, `--enable-dns64-all-queries`, `--enable-inbound-forwarding`, `--enable-logging`, `--networks`, `--private-alternative-name-servers` | `--config-file` |
| `project-info describe` | Full |  |  |  |
| `record-sets changes describe` | Full | `--zone` |  |  |
| `record-sets changes list` | Partial | `--filter`, `--limit`, `--zone` | `--page-size`, `--sort-by`, `--sort-order`, `--uri` |  |
| `record-sets create` | Partial | `--rrdatas`, `--ttl`, `--type`, `--zone` | `--backup-data-trickle-ratio`, `--enable-geo-fencing`, `--enable-health-checking`, `--health-check`, `--location`, `--routing-policy-backup-data`, `--routing-policy-backup-data-type`, `--routing-policy-backup-item`, `--routing-policy-data`, `--routing-policy-item`, `--routing-policy-primary-data`, `--routing-policy-type` | `--config-file` |
| `record-sets delete` | Partial | `--type`, `--zone` | `--location` |  |
| `record-sets describe` | Partial | `--type`, `--zone` | `--location` |  |
| `record-sets export` | Partial | `--zone` | `--location`, `--zone-file-format` | `--destination` |
| `record-sets import` | Partial | `--replace-origin-ns`, `--zone`, `--zone-file-format` | `--delete-all-existing`, `--location`, `--skip-soa-update` | `--source` |
| `record-sets list` | Partial | `--filter`, `--limit`, `--name`, `--type`, `--zone` | `--location`, `--page-size`, `--sort-by`, `--uri` |  |
| `record-sets transaction abort` | Full | `--transaction-file`, `--zone` |  |  |
| `record-sets transaction add` | Partial | `--transaction-file`, `--ttl`, `--type`, `--zone` | `--name` | `--rrdatas` |
| `record-sets transaction describe` | Full | `--transaction-file`, `--zone` |  |  |
| `record-sets transaction execute` | Partial | `--filter`, `--transaction-file`, `--zone` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `record-sets transaction remove` | Partial | `--transaction-file`, `--ttl`, `--type`, `--zone` | `--name` | `--rrdatas` |
| `record-sets transaction start` | Partial | `--transaction-file`, `--zone` | `--skip-soa-update` |  |
| `record-sets update` | Partial | `--rrdatas`, `--ttl`, `--type`, `--zone` | `--backup-data-trickle-ratio`, `--enable-geo-fencing`, `--enable-health-checking`, `--health-check`, `--location`, `--routing-policy-backup-data`, `--routing-policy-backup-data-type`, `--routing-policy-backup-item`, `--routing-policy-data`, `--routing-policy-item`, `--routing-policy-primary-data`, `--routing-policy-type` | `--config-file` |
| `response-policies create` | Partial |  | `--description`, `--gkeclusters`, `--location`, `--networks` | `--config-file` |
| `response-policies delete` | Partial |  | `--location` |  |
| `response-policies describe` | Partial |  | `--location` |  |
| `response-policies list` | Partial | `--filter`, `--limit` | `--location`, `--page-size`, `--sort-by`, `--uri` |  |
| `response-policies rules create` | Partial | `--response-policy` | `--behavior`, `--dns-name`, `--local-data`, `--location` | `--config-file` |
| `response-policies rules delete` | Partial | `--response-policy` | `--location` |  |
| `response-policies rules describe` | Partial | `--response-policy` | `--location` |  |
| `response-policies rules list` | Partial | `--filter`, `--limit` | `--location`, `--page-size`, `--sort-by`, `--uri` | `--response-policy` |
| `response-policies rules update` | Partial | `--response-policy` | `--behavior`, `--dns-name`, `--local-data`, `--location` | `--config-file` |
| `response-policies update` | Partial |  | `--description`, `--gkeclusters`, `--location`, `--networks` | `--config-file` |

### gcloud docker

**Missing:** `docker`

### gcloud domains

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `registrations configure contacts` | Partial |  | `--async`, `--contact-data-from-file`, `--contact-privacy`, `--notices`, `--validate-only` | `--from-file`, `--location`, `--update-mask` |
| `registrations configure dns` | Partial |  | `--async`, `--cloud-dns-zone`, `--disable-dnssec`, `--dns-settings-from-file`, `--name-servers`, `--unsafe-dns-update`, `--use-google-domains-dns`, `--validate-only` | `--from-file`, `--location`, `--update-mask` |
| `registrations configure management` | Partial |  | `--async`, `--preferred-renewal-method`, `--transfer-lock-state` | `--from-file`, `--location`, `--update-mask` |
| `registrations delete` | Partial |  | `--async` | `--location` |
| `registrations describe` | Full |  |  | `--location` |
| `registrations initiate-push-transfer` | Partial | `--tag` | `--async` | `--location` |
| `registrations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` | `--location` |
| `registrations register` | Partial | `--validate-only`, `--yearly-price` | `--async`, `--cloud-dns-zone`, `--contact-data-from-file`, `--contact-privacy`, `--disable-dnssec`, `--labels`, `--name-servers`, `--notices`, `--use-google-domains-dns` | `--from-file`, `--location` |
| `registrations renew-domain` | Partial | `--validate-only`, `--yearly-price` | `--async` | `--location` |
| `registrations search-domains` | Full |  |  | `--location` |
| `registrations update` | Partial |  | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--from-file`, `--location`, `--update-mask` |

**Missing:** `list-user-verified`, `registrations authorization-code get`, `registrations authorization-code reset`, `registrations get-register-parameters`, `registrations google-domains-dns export-dns-record-sets`, `registrations google-domains-dns get-forwarding-config`, `registrations operations describe`, `registrations operations list`, `registrations operations wait`, `verify`

### gcloud edge-cache

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `keysets create` | Partial | `--location` | `--async`, `--description`, `--labels`, `--public-key`, `--validation-shared-key` | `--config-file` |
| `keysets delete` | Partial | `--location` | `--async` |  |
| `keysets describe` | Full | `--location` |  |  |
| `keysets export` | Full | `--destination`, `--location` |  |  |
| `keysets import` | Partial | `--location`, `--source` | `--async` |  |
| `keysets list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--location` |
| `keysets update` | Partial | `--location` | `--async`, `--description`, `--labels`, `--public-key`, `--validation-shared-key` | `--config-file`, `--update-mask` |
| `operations describe` | Full |  |  | `--location` |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--location` |
| `origins create` | Partial | `--location` | `--async`, `--description`, `--failover-origin`, `--flex-shielding`, `--labels`, `--max-attempts`, `--origin-address`, `--port`, `--protocol`, `--response-timeout`, `--retry-conditions` | `--config-file` |
| `origins delete` | Partial | `--location` | `--async` |  |
| `origins describe` | Full | `--location` |  |  |
| `origins export` | Full | `--destination`, `--location` |  |  |
| `origins import` | Partial | `--location`, `--source` | `--async` |  |
| `origins list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--location` |
| `origins update` | Partial | `--location` | `--async`, `--description`, `--failover-origin`, `--flex-shielding`, `--labels`, `--max-attempts`, `--origin-address`, `--port`, `--protocol`, `--response-timeout`, `--retry-conditions` | `--config-file`, `--update-mask` |
| `services delete` | Partial | `--location` | `--async` |  |
| `services describe` | Full | `--location` |  |  |
| `services export` | Full | `--destination`, `--location` |  |  |
| `services import` | Partial | `--location`, `--source` | `--async` |  |
| `services invalidate-cache` | Partial | `--location` | `--host`, `--path`, `--tags` | `--config-file` |
| `services list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--location` |
| `services update` | Partial | `--location` | `--async`, `--description`, `--edge-security-policy`, `--edge-ssl-certificate`, `--enable-logging`, `--labels`, `--logging-sample-rate`, `--require-tls` | `--config-file`, `--update-mask` |

### gcloud edge-cloud

**Stub:** `container clusters create`, `container clusters delete`, `container clusters describe`, `container clusters get-credentials`, `container clusters list`, `container clusters update`, `container clusters upgrade`, `container get-server-config`, `container machines describe`, `container machines list`, `container operations describe`, `container regions list`, `container zones list`, `networking interconnects describe`, `networking interconnects list`, `networking networks create`, `networking networks delete`, `networking networks describe`, `networking networks list`, `networking operations describe`, `networking routers create`, `networking routers delete`, `networking routers describe`, `networking routers list`, `networking subnets create`, `networking subnets delete`, `networking subnets describe`, `networking subnets list`

**Missing:** `api-keys create`, `api-keys delete`, `api-keys describe`, `api-keys list`, `container clusters node-pools create`, `container clusters node-pools delete`, `container clusters node-pools describe`, `container clusters node-pools list`, `container clusters node-pools update`, `container operations wait`, `container regions describe`, `container zones describe`, `networking interconnects attachments dedicated create`, `networking interconnects attachments delete`, `networking interconnects attachments describe`, `networking interconnects attachments list`, `networking interconnects get-diagnostics`, `networking networks get-status`, `networking operations wait`, `networking routers add-bgp-peer`, `networking routers add-interface`, `networking routers get-status`, `networking routers remove-bgp-peer`, `networking routers remove-interface`, `networking zones init`, `projects describe`, `projects enable`, `projects list`, `service-accounts create`, `service-accounts delete`, `service-accounts describe`, `service-accounts keys create`, `service-accounts keys describe`, `service-accounts keys disable`, `service-accounts keys list`, `service-accounts list`, `services describe`, `services enable`, `services list`, `zones describe`, `zones get-iam-policy`, `zones list`, `zones roles list`, `zones set-iam-policy`

### gcloud emulators

**Stub:** `firestore start`, `spanner env-init`, `spanner start`

**Missing:** `spanner notices`

### gcloud endpoints

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `configs describe` | Full | `--service` |  |  |
| `configs list` | Partial | `--filter`, `--page-size`, `--service` | `--limit`, `--sort-by`, `--uri` |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--service`, `--sort-by`, `--uri` |  |
| `operations wait` | Full |  |  |  |
| `services add-iam-policy-binding` | Full | `--member`, `--role` |  |  |
| `services check-iam-policy` | Full |  |  |  |
| `services delete` | Full | `--async` |  |  |
| `services deploy` | Full | `--async`, `--force`, `--validate-only` |  |  |
| `services describe` | Full |  |  |  |
| `services get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `services list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `services remove-iam-policy-binding` | Full | `--member`, `--role` |  |  |

**Missing:** `services undelete`

### gcloud essential-contacts

**Stub:** `compute`, `create`, `delete`, `describe`, `list`, `update`

### gcloud eventarc

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `audit-logs-provider method-names list` | Partial | `--filter`, `--service-name` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `audit-logs-provider service-names list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `channel-connections create` | Partial | `--async`, `--location` | `--activation-token`, `--channel`, `--labels` | `--config-file` |
| `channel-connections delete` | Full | `--async`, `--location` |  |  |
| `channel-connections describe` | Full | `--location` |  |  |
| `channel-connections list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `channels create` | Partial | `--async`, `--location` | `--crypto-key`, `--labels`, `--provider` | `--config-file` |
| `channels delete` | Full | `--async`, `--location` |  |  |
| `channels describe` | Full | `--location` |  |  |
| `channels list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `channels update` | Partial | `--async`, `--location` | `--clear-crypto-key`, `--clear-labels`, `--crypto-key`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `enrollments create` | Partial | `--async`, `--location` | `--cel-match`, `--destination-pipeline`, `--labels`, `--message-bus`, `--message-bus-project` | `--config-file` |
| `enrollments delete` | Full | `--async`, `--location` |  |  |
| `enrollments describe` | Full | `--location` |  |  |
| `enrollments list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `enrollments update` | Partial | `--async`, `--location` | `--cel-match`, `--clear-labels`, `--destination-pipeline`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `google-api-sources create` | Partial | `--async`, `--location` | `--crypto-key`, `--destination-message-bus`, `--destination-message-bus-project`, `--labels`, `--logging-config`, `--organization-subscription`, `--project-subscriptions` | `--config-file` |
| `google-api-sources delete` | Full | `--async`, `--location` |  |  |
| `google-api-sources describe` | Full | `--location` |  |  |
| `google-api-sources list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `google-api-sources update` | Partial | `--async`, `--location` | `--clear-crypto-key`, `--clear-labels`, `--clear-project-subscriptions`, `--crypto-key`, `--destination-message-bus`, `--destination-message-bus-project`, `--logging-config`, `--organization-subscription`, `--project-subscriptions`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `google-channels describe` | Full | `--location` |  |  |
| `google-channels update` | Partial | `--location` | `--clear-crypto-key`, `--clear-labels`, `--crypto-key`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `locations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `message-buses create` | Partial | `--async`, `--location` | `--crypto-key`, `--labels`, `--logging-config` | `--config-file` |
| `message-buses delete` | Full | `--async`, `--location` |  |  |
| `message-buses describe` | Full | `--location` |  |  |
| `message-buses list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `message-buses list-enrollments` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by`, `--uri` |  |
| `message-buses publish` | Partial | `--event-attributes`, `--event-data`, `--event-id`, `--event-source`, `--event-type`, `--json-message`, `--location` | `--avro-message` | `--destination-enrollment` |
| `message-buses update` | Partial | `--async`, `--location` | `--clear-crypto-key`, `--clear-labels`, `--crypto-key`, `--logging-config`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `pipelines create` | Partial | `--async`, `--location` | `--crypto-key`, `--destinations`, `--input-payload-format-avro-schema-definition`, `--input-payload-format-json`, `--input-payload-format-protobuf-schema-definition`, `--labels`, `--logging-config`, `--max-retry-attempts`, `--max-retry-delay`, `--mediations`, `--min-retry-delay` | `--config-file` |
| `pipelines delete` | Full | `--async`, `--location` |  |  |
| `pipelines describe` | Full | `--location` |  |  |
| `pipelines list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `pipelines update` | Partial | `--async`, `--location` | `--clear-crypto-key`, `--clear-labels`, `--crypto-key`, `--destinations`, `--input-payload-format-avro-schema-definition`, `--input-payload-format-json`, `--input-payload-format-protobuf-schema-definition`, `--logging-config`, `--max-retry-attempts`, `--max-retry-delay`, `--mediations`, `--min-retry-delay`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `providers describe` | Full | `--location` |  |  |
| `providers list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--name`, `--sort-by` |  |
| `triggers create` | Partial | `--async`, `--location` | `--channel`, `--destination-gke-cluster`, `--destination-gke-location`, `--destination-gke-namespace`, `--destination-gke-path`, `--destination-gke-service`, `--destination-http-endpoint-uri`, `--destination-run-path`, `--destination-run-region`, `--destination-run-service`, `--destination-workflow`, `--destination-workflow-location`, `--event-data-content-type`, `--event-filters`, `--event-filters-path-pattern`, `--labels`, `--max-retry-attempts`, `--network-attachment`, `--service-account`, `--transport-topic` | `--config-file` |
| `triggers delete` | Full | `--async`, `--location` |  |  |
| `triggers describe` | Full | `--location` |  |  |
| `triggers list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--uri` | `--sort-by` |  |
| `triggers update` | Partial | `--async`, `--location` | `--clear-destination-gke-path`, `--clear-destination-run-path`, `--clear-labels`, `--clear-max-retry-attempts`, `--clear-service-account`, `--destination-gke-namespace`, `--destination-gke-path`, `--destination-gke-service`, `--destination-run-path`, `--destination-run-region`, `--destination-run-service`, `--destination-workflow`, `--destination-workflow-location`, `--event-data-content-type`, `--event-filters`, `--event-filters-path-pattern`, `--max-retry-attempts`, `--remove-labels`, `--service-account`, `--update-labels` | `--config-file`, `--update-mask` |

### gcloud feedback

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `feedback` | Full | `--log-file` |  |  |

### gcloud filestore

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backups create` | Partial | `--description`, `--labels`, `--region` | `--async`, `--file-share`, `--instance`, `--instance-location`, `--instance-zone`, `--kms-key`, `--tags` | `--config-from-file`, `--source-file-share`, `--source-instance` |
| `backups delete` | Partial | `--region` | `--async` |  |
| `backups describe` | Full | `--region` |  |  |
| `backups list` | Partial | `--filter`, `--limit`, `--page-size`, `--region` | `--sort-by`, `--uri` | `--order-by` |
| `backups update` | Partial | `--description`, `--region` | `--async`, `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-from-file`, `--labels` |
| `instances create` | Partial | `--description`, `--labels`, `--network`, `--tier`, `--zone` | `--async`, `--deletion-protection`, `--deletion-protection-reason`, `--file-share`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--location`, `--performance`, `--protocol`, `--region`, `--source-instance`, `--tags` | `--config-from-file`, `--file-share-capacity-gb`, `--file-share-name` |
| `instances delete` | Partial | `--zone` | `--async`, `--force`, `--location`, `--region` |  |
| `instances describe` | Partial | `--zone` | `--location`, `--region` |  |
| `instances list` | Partial | `--filter`, `--limit`, `--page-size`, `--zone` | `--location`, `--region`, `--sort-by`, `--uri` | `--order-by` |
| `instances restore` | Partial | `--file-share`, `--source-backup`, `--zone` | `--async`, `--source-backup-region` |  |
| `instances revert` | Partial |  | `--async`, `--location`, `--target-snapshot` | `--snapshot` |
| `instances update` | Partial | `--description`, `--zone` | `--async`, `--clear-labels`, `--clear-nfs-export-options`, `--deletion-protection`, `--deletion-protection-reason`, `--file-share`, `--location`, `--performance`, `--region`, `--remove-labels`, `--update-labels` | `--config-from-file`, `--labels` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--location`, `--zone` |  |  |
| `operations describe` | Full | `--location`, `--zone` |  |  |
| `operations list` | Partial | `--filter`, `--limit`, `--location`, `--page-size`, `--zone` | `--sort-by`, `--uri` |  |
| `regions list` | Partial | `--filter`, `--limit` | `--page-size`, `--sort-by`, `--uri` |  |
| `zones list` | Partial | `--filter`, `--limit` | `--page-size`, `--sort-by`, `--uri` |  |

**Missing:** `instances pause-replica`, `instances promote-replica`, `instances resume-replica`, `instances snapshots create`, `instances snapshots delete`, `instances snapshots describe`, `instances snapshots list`, `instances snapshots update`

### gcloud firebase

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `test android locales list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test android models list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test android run` | Partial | `--filter` | `--additional-apks`, `--app`, `--app-package`, `--async`, `--auto-google-login`, `--client-details`, `--device`, `--device-ids`, `--directories-to-pull`, `--environment-variables`, `--limit`, `--locales`, `--network-profile`, `--num-flaky-test-attempts`, `--obb-files`, `--orientations`, `--os-version-ids`, `--other-files`, `--page-size`, `--performance-metrics`, `--record-video`, `--resign`, `--results-bucket`, `--results-dir`, `--results-history-name`, `--robo-directives`, `--robo-script`, `--scenario-labels`, `--scenario-numbers`, `--sort-by`, `--test`, `--test-package`, `--test-runner-class`, `--test-targets`, `--timeout`, `--type`, `--use-orchestrator` | `--config-file` |
| `test android versions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test ios locales list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test ios models list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test ios run` | Partial | `--filter` | `--app`, `--async`, `--client-details`, `--device`, `--limit`, `--num-flaky-test-attempts`, `--page-size`, `--record-video`, `--results-bucket`, `--results-dir`, `--results-history-name`, `--sort-by`, `--test`, `--test-special-entitlements`, `--timeout`, `--type`, `--xcode-version`, `--xctestrun-file` | `--config-file` |
| `test ios versions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `test network-profiles describe` | Full |  |  |  |
| `test network-profiles list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |

**Missing:** `test android list-device-capacities`, `test android locales describe`, `test android models describe`, `test android versions describe`, `test ios list-device-capacities`, `test ios locales describe`, `test ios models describe`, `test ios versions describe`

### gcloud firestore

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backups delete` | Partial | `--location` | `--backup` |  |
| `backups describe` | Partial | `--location` | `--backup` |  |
| `backups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `backups schedules create` | Partial | `--database` | `--day-of-week`, `--recurrence`, `--retention` | `--config-file` |
| `backups schedules delete` | Partial | `--database` | `--backup-schedule` |  |
| `backups schedules describe` | Partial | `--database` | `--backup-schedule` |  |
| `backups schedules list` | Partial | `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `backups schedules update` | Partial | `--database` | `--backup-schedule`, `--retention` | `--config-file`, `--update-mask` |
| `change-streams create` | Full | `--collection-group-scope`, `--database`, `--database-scope`, `--retention` |  |  |
| `change-streams delete` | Full | `--database`, `--etag` |  |  |
| `change-streams describe` | Full | `--database` |  |  |
| `change-streams list` | Partial | `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `databases clone` | Partial | `--destination-database`, `--kms-key-name`, `--snapshot-time`, `--source-database` | `--encryption-type`, `--tags` | `--async` |
| `databases connection-string` | Partial |  | `--auth`, `--database`, `--validate` |  |
| `databases create` | Partial |  | `--concurrency-mode`, `--database`, `--delete-protection`, `--edition`, `--enable-firestore-data-access`, `--enable-mongodb-compatible-data-access`, `--enable-pitr`, `--enable-realtime-updates`, `--kms-key-name`, `--location`, `--tags`, `--type` | `--async`, `--config-file` |
| `databases delete` | Partial |  | `--database`, `--etag` | `--async` |
| `databases describe` | Partial |  | `--database` |  |
| `databases list` | Partial | `--filter`, `--limit`, `--page-size`, `--show-deleted` | `--sort-by`, `--uri` |  |
| `databases restore` | Partial | `--destination-database`, `--kms-key-name` | `--encryption-type`, `--source-backup`, `--tags` | `--async`, `--backup` |
| `databases update` | Partial | `--async`, `--enable-firestore-data-access`, `--enable-mongodb-compatible-data-access`, `--enable-realtime-updates` | `--concurrency-mode`, `--database`, `--delete-protection`, `--enable-pitr`, `--type` | `--config-file`, `--update-mask` |
| `fields ttls list` | Partial | `--collection-group`, `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `fields ttls update` | Partial | `--async`, `--collection-group`, `--database` | `--disable-ttl`, `--enable-ttl`, `--expiration-offset` | `--config-file`, `--update-mask` |
| `indexes composite create` | Partial | `--async`, `--collection-group`, `--database` | `--api-scope`, `--density`, `--field-config`, `--multikey`, `--query-scope`, `--search-index-options`, `--unique` | `--config-file` |
| `indexes composite delete` | Full | `--database` |  | `--async`, `--collection-group` |
| `indexes composite describe` | Full | `--database` |  | `--collection-group` |
| `indexes composite list` | Partial | `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--collection-group` |
| `indexes fields describe` | Full | `--collection-group`, `--database` |  |  |
| `indexes fields list` | Partial | `--collection-group`, `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `indexes fields update` | Partial | `--async`, `--collection-group`, `--database` | `--clear-exemption`, `--disable-indexes`, `--index` | `--config-file`, `--update-mask` |
| `locations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--database` |  |  |
| `operations delete` | Full | `--database` |  |  |
| `operations describe` | Full | `--database` |  |  |
| `operations list` | Partial | `--database`, `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `user-creds create` | Full | `--database` |  |  |
| `user-creds delete` | Full | `--database` |  |  |
| `user-creds describe` | Full | `--database` |  |  |
| `user-creds disable` | Full | `--database` |  |  |
| `user-creds enable` | Full | `--database` |  |  |
| `user-creds list` | Partial | `--database`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `user-creds reset-password` | Full | `--database` |  |  |

**Stub:** `bulk-delete`, `export`, `import`

**Missing:** `databases ping`

### gcloud functions

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `add-iam-policy-binding` | Full | `--member`, `--region`, `--role` |  | `--gen2` |
| `event-types list` | Full | `--gen2` |  |  |
| `get-iam-policy` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--gen2` |
| `list` | Partial | `--filter`, `--limit`, `--regions`, `--v2` | `--page-size`, `--sort-by` |  |
| `logs read` | Partial | `--end-time`, `--execution-id`, `--filter`, `--gen2`, `--limit`, `--min-log-level`, `--region`, `--start-time` | `--page-size`, `--sort-by`, `--uri` |  |
| `regions list` | Partial | `--filter` | `--gen2`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `remove-iam-policy-binding` | Full | `--member`, `--region`, `--role` |  | `--gen2` |
| `runtimes list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `set-iam-policy` | Full | `--region` |  | `--gen2` |

**Stub:** `add-invoker-policy-binding`, `call`, `delete`, `deploy`, `describe`, `detach`, `remove-invoker-policy-binding`

**Missing:** `upgrade`

### gcloud gemini

**Stub:** `code-repository-indexes create`, `code-repository-indexes delete`, `code-repository-indexes describe`, `code-repository-indexes list`, `code-repository-indexes update`, `code-tools-settings create`, `code-tools-settings delete`, `code-tools-settings describe`, `code-tools-settings list`, `code-tools-settings update`, `data-sharing-with-google-settings create`, `data-sharing-with-google-settings delete`, `data-sharing-with-google-settings describe`, `data-sharing-with-google-settings list`, `data-sharing-with-google-settings update`, `gda-observability-settings create`, `gda-observability-settings delete`, `gda-observability-settings describe`, `gda-observability-settings list`, `gda-observability-settings update`, `gemini-gcp-enablement-settings create`, `gemini-gcp-enablement-settings delete`, `gemini-gcp-enablement-settings describe`, `gemini-gcp-enablement-settings list`, `gemini-gcp-enablement-settings update`, `gibq-observability-settings create`, `gibq-observability-settings delete`, `gibq-observability-settings describe`, `gibq-observability-settings list`, `gibq-observability-settings update`, `logging-settings create`, `logging-settings delete`, `logging-settings describe`, `logging-settings list`, `logging-settings update`, `operations cancel`, `operations delete`, `operations describe`, `operations list`, `release-channel-settings create`, `release-channel-settings delete`, `release-channel-settings describe`, `release-channel-settings list`, `release-channel-settings update`

**Missing:** `code-repository-indexes repository-groups create`, `code-repository-indexes repository-groups delete`, `code-repository-indexes repository-groups describe`, `code-repository-indexes repository-groups get-iam-policy`, `code-repository-indexes repository-groups list`, `code-repository-indexes repository-groups set-iam-policy`, `code-repository-indexes repository-groups update`, `code-tools-settings setting-bindings create`, `code-tools-settings setting-bindings delete`, `code-tools-settings setting-bindings describe`, `code-tools-settings setting-bindings list`, `code-tools-settings setting-bindings update`, `data-sharing-with-google-settings setting-bindings create`, `data-sharing-with-google-settings setting-bindings delete`, `data-sharing-with-google-settings setting-bindings describe`, `data-sharing-with-google-settings setting-bindings list`, `data-sharing-with-google-settings setting-bindings update`, `gda-observability-settings setting-bindings create`, `gda-observability-settings setting-bindings delete`, `gda-observability-settings setting-bindings describe`, `gda-observability-settings setting-bindings list`, `gda-observability-settings setting-bindings update`, `gemini-gcp-enablement-settings setting-bindings create`, `gemini-gcp-enablement-settings setting-bindings delete`, `gemini-gcp-enablement-settings setting-bindings describe`, `gemini-gcp-enablement-settings setting-bindings list`, `gemini-gcp-enablement-settings setting-bindings update`, `gibq-observability-settings setting-bindings create`, `gibq-observability-settings setting-bindings delete`, `gibq-observability-settings setting-bindings describe`, `gibq-observability-settings setting-bindings list`, `gibq-observability-settings setting-bindings update`, `logging-settings setting-bindings create`, `logging-settings setting-bindings delete`, `logging-settings setting-bindings describe`, `logging-settings setting-bindings list`, `logging-settings setting-bindings update`, `operations wait`, `release-channel-settings setting-bindings create`, `release-channel-settings setting-bindings delete`, `release-channel-settings setting-bindings describe`, `release-channel-settings setting-bindings list`, `release-channel-settings setting-bindings update`

### gcloud healthcare

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `consent-stores create` | Partial | `--dataset`, `--location` | `--labels` | `--config-file` |
| `consent-stores delete` | Full | `--dataset`, `--location` |  |  |
| `consent-stores describe` | Full | `--dataset`, `--location` |  |  |
| `consent-stores get-iam-policy` | Partial | `--dataset`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `consent-stores list` | Partial | `--dataset`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `consent-stores set-iam-policy` | Full | `--dataset`, `--location` |  |  |
| `consent-stores update` | Partial | `--dataset`, `--location` | `--clear-labels`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `datasets create` | Partial | `--location` | `--async`, `--encryption-key`, `--time-zone` | `--config-file` |
| `datasets deidentify` | Partial | `--destination-dataset`, `--location` | `--async`, `--default-fhir-config`, `--dicom-filter-tags`, `--text-redaction-mode` | `--config-file` |
| `datasets delete` | Full | `--location` |  |  |
| `datasets describe` | Full | `--location` |  |  |
| `datasets get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `datasets list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `datasets set-iam-policy` | Full | `--location` |  |  |
| `datasets update` | Partial | `--location` | `--time-zone` | `--config-file`, `--update-mask` |
| `dicom-stores create` | Partial | `--dataset`, `--location` | `--pubsub-topic`, `--send-for-bulk-import`, `--stream-configs` | `--config-file` |
| `dicom-stores delete` | Full | `--dataset`, `--location` |  |  |
| `dicom-stores describe` | Full | `--dataset`, `--location` |  |  |
| `dicom-stores get-iam-policy` | Partial | `--dataset`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `dicom-stores list` | Partial | `--dataset`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `dicom-stores set-iam-policy` | Full | `--dataset`, `--location` |  |  |
| `dicom-stores update` | Partial | `--dataset`, `--location` | `--pubsub-topic`, `--send-for-bulk-import`, `--stream-configs` | `--config-file`, `--update-mask` |
| `fhir-stores create` | Partial | `--dataset`, `--location` | `--disable-referential-integrity`, `--disable-resource-versioning`, `--enable-update-create`, `--pubsub-topic` | `--config-file` |
| `fhir-stores delete` | Full | `--dataset`, `--location` |  |  |
| `fhir-stores describe` | Full | `--dataset`, `--location` |  |  |
| `fhir-stores get-iam-policy` | Partial | `--dataset`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `fhir-stores list` | Partial | `--dataset`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `fhir-stores set-iam-policy` | Full | `--dataset`, `--location` |  |  |
| `fhir-stores update` | Partial | `--dataset`, `--location` | `--enable-update-create`, `--pubsub-topic` | `--config-file`, `--update-mask` |
| `hl7v2-stores create` | Partial | `--dataset`, `--location` | `--notification-config`, `--parser-version` | `--config-file` |
| `hl7v2-stores delete` | Full | `--dataset`, `--location` |  |  |
| `hl7v2-stores describe` | Full | `--dataset`, `--location` |  |  |
| `hl7v2-stores get-iam-policy` | Partial | `--dataset`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `hl7v2-stores list` | Partial | `--dataset`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `hl7v2-stores set-iam-policy` | Full | `--dataset`, `--location` |  |  |
| `hl7v2-stores update` | Partial | `--dataset`, `--location` | `--notification-config` | `--config-file`, `--update-mask` |
| `operations describe` | Full | `--dataset`, `--location` |  |  |
| `operations list` | Partial | `--dataset`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Missing:** `consent-stores add-iam-policy-binding`, `consent-stores check-data-access`, `consent-stores evaluate-user-consents`, `consent-stores query-accessible-data`, `consent-stores remove-iam-policy-binding`, `datasets add-iam-policy-binding`, `datasets remove-iam-policy-binding`, `dicom-stores add-iam-policy-binding`, `dicom-stores deidentify`, `dicom-stores export bq`, `dicom-stores export gcs`, `dicom-stores import gcs`, `dicom-stores metrics`, `dicom-stores remove-iam-policy-binding`, `fhir-stores add-iam-policy-binding`, `fhir-stores deidentify`, `fhir-stores export bq`, `fhir-stores export gcs`, `fhir-stores import gcs`, `fhir-stores metrics`, `fhir-stores remove-iam-policy-binding`, `hl7v2-stores add-iam-policy-binding`, `hl7v2-stores export gcs`, `hl7v2-stores import gcs`, `hl7v2-stores metrics`, `hl7v2-stores remove-iam-policy-binding`

### gcloud help

**Missing:** `help`

### gcloud iam

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `list-grantable-roles` | Partial | `--filter` | `--page-size` | `--view` |
| `list-testable-permissions` | Full | `--filter` |  |  |
| `oauth-clients create` | Partial | `--location` | `--allowed-grant-types`, `--allowed-redirect-uris`, `--allowed-scopes`, `--client-type`, `--description`, `--disabled`, `--display-name` | `--config-file` |
| `oauth-clients credentials create` | Partial | `--location`, `--oauth-client` | `--disabled`, `--display-name` | `--config-file` |
| `oauth-clients credentials delete` | Full | `--location`, `--oauth-client` |  |  |
| `oauth-clients credentials describe` | Full | `--location`, `--oauth-client` |  |  |
| `oauth-clients credentials list` | Partial | `--filter`, `--location`, `--oauth-client` | `--limit`, `--sort-by` |  |
| `oauth-clients credentials update` | Partial | `--location`, `--oauth-client` | `--disabled`, `--display-name` | `--config-file`, `--update-mask` |
| `oauth-clients delete` | Full | `--location` |  |  |
| `oauth-clients describe` | Full | `--location` |  |  |
| `oauth-clients list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--show-deleted`, `--sort-by` |  |
| `oauth-clients undelete` | Full | `--location` |  |  |
| `oauth-clients update` | Partial | `--location` | `--allowed-grant-types`, `--allowed-redirect-uris`, `--allowed-scopes`, `--description`, `--disabled`, `--display-name` | `--config-file`, `--update-mask` |
| `policies create` | Full | `--attachment-point`, `--kind`, `--policy-file` |  | `--async` |
| `policies delete` | Partial | `--attachment-point`, `--kind` | `--etag` | `--async` |
| `policies get` | Full | `--attachment-point`, `--kind` |  |  |
| `policies list` | Partial | `--attachment-point`, `--filter`, `--kind` | `--limit`, `--page-size`, `--page_token`, `--sort-by` |  |
| `policies update` | Partial | `--attachment-point`, `--kind`, `--policy-file` | `--etag` | `--async` |
| `roles create` | Partial | `--description`, `--permissions`, `--stage`, `--title` | `--file`, `--organization` |  |
| `roles delete` | Partial |  | `--organization` |  |
| `roles list` | Partial | `--filter`, `--limit`, `--organization`, `--show-deleted` | `--sort-by` |  |
| `service-accounts add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `service-accounts create` | Full | `--description`, `--display-name` |  |  |
| `service-accounts delete` | Full |  |  |  |
| `service-accounts describe` | Full |  |  |  |
| `service-accounts disable` | Full |  |  |  |
| `service-accounts enable` | Full |  |  |  |
| `service-accounts get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `service-accounts list` | Partial | `--filter`, `--limit`, `--uri` | `--sort-by` | `--page-size` |
| `service-accounts remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `service-accounts set-iam-policy` | Full |  |  |  |
| `service-accounts sign-blob` | Full | `--iam-account` |  |  |
| `service-accounts sign-jwt` | Full | `--iam-account` |  |  |
| `service-accounts undelete` | Full |  |  |  |
| `service-accounts update` | Full | `--description`, `--display-name` |  |  |
| `workforce-pools create` | Partial | `--location`, `--organization` | `--allowed-services`, `--async`, `--description`, `--disable-programmatic-signin`, `--disabled`, `--display-name`, `--session-duration` | `--config-file` |
| `workforce-pools create-cred-config` | Partial | `--credential-source-field-name`, `--credential-source-file`, `--credential-source-headers`, `--credential-source-type`, `--credential-source-url`, `--executable-command`, `--executable-output-file`, `--executable-timeout-millis`, `--output-file`, `--service-account`, `--service-account-token-lifetime-seconds`, `--subject-token-type`, `--workforce-pool-user-project` | `--executable-interactive-timeout-millis` | `--enable-mtls`, `--sts-location`, `--universe-domain` |
| `workforce-pools create-login-config` | Full | `--activate`, `--output-file` |  | `--enable-mtls`, `--universe-cloud-web-domain`, `--universe-domain` |
| `workforce-pools delete` | Partial | `--location` | `--async` | `--organization` |
| `workforce-pools describe` | Full | `--location` |  | `--organization` |
| `workforce-pools installed-apps create` | Full | `--all-scopes-granted`, `--client-id`, `--description`, `--display-name`, `--location`, `--workforce-pool` |  |  |
| `workforce-pools installed-apps delete` | Full | `--location`, `--workforce-pool` |  |  |
| `workforce-pools installed-apps describe` | Full | `--location`, `--workforce-pool` |  |  |
| `workforce-pools installed-apps list` | Partial | `--filter`, `--location`, `--page-size`, `--show-deleted`, `--workforce-pool` | `--limit`, `--sort-by` |  |
| `workforce-pools installed-apps undelete` | Full | `--location`, `--workforce-pool` |  |  |
| `workforce-pools installed-apps update` | Full | `--all-scopes-granted`, `--description`, `--display-name`, `--location`, `--workforce-pool` |  |  |
| `workforce-pools list` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--show-deleted`, `--sort-by` |  |
| `workforce-pools providers delete` | Partial | `--location`, `--workforce-pool` | `--async` | `--organization` |
| `workforce-pools providers describe` | Full | `--location`, `--workforce-pool` |  | `--organization` |
| `workforce-pools providers list` | Partial | `--filter`, `--location`, `--page-size`, `--workforce-pool` | `--limit`, `--show-deleted`, `--sort-by` | `--organization` |
| `workforce-pools providers undelete` | Partial | `--location`, `--workforce-pool` | `--async` | `--organization` |
| `workforce-pools subjects delete` | Full | `--async`, `--location`, `--workforce-pool` |  |  |
| `workforce-pools subjects revoke-sessions` | Full | `--async`, `--location`, `--workforce-pool` |  |  |
| `workforce-pools subjects undelete` | Full | `--async`, `--location`, `--workforce-pool` |  |  |
| `workforce-pools undelete` | Partial | `--location` | `--async` | `--organization` |
| `workforce-pools update` | Partial | `--location` | `--async`, `--description`, `--disable-programmatic-signin`, `--disabled`, `--display-name`, `--session-duration` | `--config-file`, `--organization`, `--update-mask` |
| `workload-identity-pools create` | Partial | `--description`, `--display-name`, `--location` | `--disabled`, `--inline-certificate-issuance-config-file`, `--inline-trust-config-file`, `--mode`, `--use-default-shared-ca` |  |
| `workload-identity-pools create-cred-config` | Full | `--actor-token-field-name`, `--actor-token-type`, `--app-id-uri`, `--aws`, `--azure`, `--credential-cert-configuration-output-file`, `--credential-cert-path`, `--credential-cert-private-key-path`, `--credential-cert-trust-chain-path`, `--credential-source-field-name`, `--credential-source-file`, `--credential-source-headers`, `--credential-source-type`, `--credential-source-url`, `--enable-imdsv2`, `--executable-command`, `--executable-output-file`, `--executable-timeout-millis`, `--output-file`, `--service-account`, `--service-account-token-lifetime-seconds`, `--sts-location`, `--subject-token-type` |  | `--enable-mtls`, `--universe-domain` |
| `workload-identity-pools delete` | Full | `--location` |  |  |
| `workload-identity-pools describe` | Full | `--location` |  |  |
| `workload-identity-pools list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--show-deleted`, `--sort-by` | `--uri` |
| `workload-identity-pools providers delete` | Full | `--location`, `--workload-identity-pool` |  |  |
| `workload-identity-pools providers describe` | Full | `--location`, `--workload-identity-pool` |  |  |
| `workload-identity-pools providers list` | Partial | `--filter`, `--location`, `--workload-identity-pool` | `--limit`, `--page-size`, `--show-deleted`, `--sort-by` | `--uri` |

**Stub:** `access-policies create`, `access-policies delete`, `access-policies describe`, `access-policies list`, `access-policies search-policy-bindings`, `access-policies update`, `policy-bindings create`, `policy-bindings delete`, `policy-bindings describe`, `policy-bindings list`, `policy-bindings update`, `principal-access-boundary-policies create`, `principal-access-boundary-policies delete`, `principal-access-boundary-policies describe`, `principal-access-boundary-policies list`, `principal-access-boundary-policies update`

**Missing:** `policy-bindings search-target-policy-bindings`, `principal-access-boundary-policies search-policy-bindings`, `roles copy`, `roles describe`, `roles undelete`, `roles update`, `service-accounts keys create`, `service-accounts keys delete`, `service-accounts keys disable`, `service-accounts keys enable`, `service-accounts keys list`, `service-accounts keys upload`, `simulator replay-recent-access`, `workforce-pools get-iam-policy`, `workforce-pools operations describe`, `workforce-pools providers create-oidc`, `workforce-pools providers create-saml`, `workforce-pools providers keys create`, `workforce-pools providers keys delete`, `workforce-pools providers keys describe`, `workforce-pools providers keys list`, `workforce-pools providers keys operations describe`, `workforce-pools providers keys undelete`, `workforce-pools providers operations describe`, `workforce-pools providers scim-tenants create`, `workforce-pools providers scim-tenants delete`, `workforce-pools providers scim-tenants describe`, `workforce-pools providers scim-tenants list`, `workforce-pools providers scim-tenants tokens create`, `workforce-pools providers scim-tenants tokens delete`, `workforce-pools providers scim-tenants tokens describe`, `workforce-pools providers scim-tenants tokens list`, `workforce-pools providers scim-tenants tokens update`, `workforce-pools providers scim-tenants undelete`, `workforce-pools providers scim-tenants update`, `workforce-pools providers update-oidc`, `workforce-pools providers update-saml`, `workforce-pools set-iam-policy`, `workforce-pools subjects operations describe`, `workload-identity-pools add-attestation-rule`, `workload-identity-pools add-iam-policy-binding`, `workload-identity-pools get-iam-policy`, `workload-identity-pools list-attestation-rules`, `workload-identity-pools managed-identities add-attestation-rule`, `workload-identity-pools managed-identities create`, `workload-identity-pools managed-identities delete`, `workload-identity-pools managed-identities describe`, `workload-identity-pools managed-identities list`, `workload-identity-pools managed-identities list-attestation-rules`, `workload-identity-pools managed-identities operations describe`, `workload-identity-pools managed-identities remove-attestation-rule`, `workload-identity-pools managed-identities set-attestation-rules`, `workload-identity-pools managed-identities undelete`, `workload-identity-pools managed-identities update`, `workload-identity-pools namespaces create`, `workload-identity-pools namespaces delete`, `workload-identity-pools namespaces describe`, `workload-identity-pools namespaces list`, `workload-identity-pools namespaces operations describe`, `workload-identity-pools namespaces undelete`, `workload-identity-pools namespaces update`, `workload-identity-pools operations describe`, `workload-identity-pools providers create-aws`, `workload-identity-pools providers create-oidc`, `workload-identity-pools providers create-saml`, `workload-identity-pools providers create-x509`, `workload-identity-pools providers keys create`, `workload-identity-pools providers keys delete`, `workload-identity-pools providers keys describe`, `workload-identity-pools providers keys list`, `workload-identity-pools providers keys operations describe`, `workload-identity-pools providers keys undelete`, `workload-identity-pools providers operations describe`, `workload-identity-pools providers undelete`, `workload-identity-pools providers update-aws`, `workload-identity-pools providers update-oidc`, `workload-identity-pools providers update-saml`, `workload-identity-pools providers update-x509`, `workload-identity-pools remove-attestation-rule`, `workload-identity-pools remove-iam-policy-binding`, `workload-identity-pools set-attestation-rules`, `workload-identity-pools set-iam-policy`, `workload-identity-pools undelete`, `workload-identity-pools update`

### gcloud iap

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `oauth-brands create` | Partial |  | `--application_title`, `--support_email` | `--config-file` |
| `oauth-brands describe` | Full |  |  |  |
| `oauth-brands list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `oauth-clients create` | Partial |  | `--display_name` | `--brand`, `--config-file`, `--display-name` |
| `oauth-clients delete` | Full | `--brand` |  |  |
| `oauth-clients describe` | Full | `--brand` |  |  |
| `oauth-clients list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` | `--brand` |
| `oauth-clients reset-secret` | Full | `--brand` |  |  |
| `settings get` | Partial |  | `--folder`, `--organization`, `--region`, `--resource-type`, `--service` | `--resource-name` |
| `settings set` | Partial |  | `--folder`, `--organization`, `--region`, `--resource-type`, `--service` | `--config-file`, `--resource-name`, `--update-mask` |
| `tcp dest-groups add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file`, `--dest-group`, `--region` | `--condition-description`, `--condition-expression`, `--condition-title`, `--location` |
| `tcp dest-groups create` | Partial |  | `--fqdn-list`, `--ip-range-list`, `--region` | `--cidrs`, `--config-file`, `--fqdns`, `--location` |
| `tcp dest-groups delete` | Partial |  | `--region` | `--location` |
| `tcp dest-groups describe` | Partial |  | `--region` | `--location` |
| `tcp dest-groups get-iam-policy` | Partial | `--filter` | `--dest-group`, `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `tcp dest-groups list` | Partial | `--filter`, `--page-size` | `--limit`, `--region`, `--sort-by` | `--location` |
| `tcp dest-groups remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file`, `--dest-group`, `--region` | `--condition-description`, `--condition-expression`, `--condition-title`, `--location` |
| `tcp dest-groups set-iam-policy` | Partial |  | `--dest-group`, `--region` | `--location` |
| `tcp dest-groups update` | Partial |  | `--fqdn-list`, `--ip-range-list`, `--region` | `--cidrs`, `--config-file`, `--fqdns`, `--location`, `--update-mask` |

**Stub:** `web add-iam-policy-binding`, `web disable`, `web enable`, `web get-iam-policy`, `web remove-iam-policy-binding`, `web set-iam-policy`

### gcloud identity

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `groups create` | Partial | `--customer`, `--description`, `--display-name`, `--labels` | `--dynamic-user-query`, `--group-type`, `--organization`, `--with-initial-owner` | `--group-namespace`, `--initial-group-config` |
| `groups delete` | Full |  |  | `--group-namespace` |
| `groups describe` | Full |  |  | `--group-namespace` |
| `groups memberships add` | Partial | `--group-email`, `--member-email`, `--roles` | `--expiration` | `--delivery-setting`, `--group-namespace`, `--member-namespace`, `--member-type` |
| `groups memberships check-transitive-membership` | Full | `--group-email`, `--member-email` |  | `--group-namespace`, `--member-namespace` |
| `groups memberships delete` | Full | `--group-email`, `--member-email` |  | `--group-namespace`, `--member-namespace` |
| `groups memberships describe` | Full | `--group-email`, `--member-email` |  | `--group-namespace`, `--member-namespace` |
| `groups memberships get-membership-graph` | Partial | `--group-email` | `--labels`, `--member-email` | `--group-namespace`, `--query` |
| `groups memberships list` | Partial | `--filter`, `--group-email`, `--page-size`, `--view` | `--limit`, `--page-token`, `--sort-by` | `--group-namespace` |
| `groups memberships modify-membership-roles` | Partial | `--add-roles`, `--group-email`, `--member-email`, `--remove-roles` | `--update-roles-params` | `--group-namespace`, `--member-namespace` |
| `groups memberships search-transitive-groups` | Partial | `--member-email`, `--page-size` | `--labels`, `--page-token` | `--member-namespace`, `--query` |
| `groups memberships search-transitive-memberships` | Partial | `--group-email`, `--page-size` | `--page-token` | `--group-namespace` |
| `groups search` | Partial | `--page-size`, `--view` | `--customer`, `--labels`, `--organization`, `--page-token` | `--query` |
| `groups update` | Partial | `--description`, `--display-name`, `--labels` | `--clear-description`, `--clear-display-name`, `--dynamic-user-query` | `--group-namespace`, `--update-mask` |

### gcloud ids

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `endpoints create` | Partial | `--description`, `--enable-traffic-logs`, `--labels`, `--network`, `--severity`, `--threat-exceptions`, `--zone` | `--async`, `--max-wait` |  |
| `endpoints delete` | Partial | `--zone` | `--async`, `--max-wait` |  |
| `endpoints describe` | Full | `--zone` |  |  |
| `endpoints list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `endpoints update` | Partial | `--threat-exceptions`, `--zone` | `--async`, `--max-wait` | `--update-mask` |

### gcloud info

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `info` | Partial | `--anonymize` | `--check-certs`, `--run-diagnostics`, `--show-log` |  |

### gcloud infra-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `automigrationconfig describe` | Full | `--location` |  |  |
| `automigrationconfig disable-auto-migration` | Partial | `--location` | `--async` |  |
| `automigrationconfig enable-auto-migration` | Partial | `--location` | `--async` |  |
| `deployments apply` | Partial | `--async`, `--location` | `--annotations`, `--artifacts-gcs-bucket`, `--gcs-source`, `--git-source-directory`, `--git-source-ref`, `--git-source-repo`, `--ignore-file`, `--import-existing-resources`, `--input-values`, `--inputs-file`, `--labels`, `--local-source`, `--quota-validation`, `--service-account`, `--tf-version-constraint`, `--worker-pool` | `--config-file`, `--request-id`, `--update-mask` |
| `deployments delete` | Full | `--async`, `--delete-policy`, `--location` |  | `--force`, `--request-id` |
| `deployments describe` | Full | `--location` |  |  |
| `deployments export-lock` | Full | `--location` |  |  |
| `deployments export-statefile` | Partial | `--location` | `--draft`, `--file` | `--draft-id` |
| `deployments import-statefile` | Partial | `--location` | `--file`, `--lock-id` | `--async`, `--request-id`, `--statefile` |
| `deployments list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `deployments lock` | Full | `--async`, `--location` |  | `--draft-id`, `--request-id` |
| `deployments unlock` | Full | `--async`, `--location`, `--lock-id` |  | `--request-id` |
| `previews create` | Partial | `--async`, `--location` | `--annotations`, `--artifacts-gcs-bucket`, `--deployment`, `--gcs-source`, `--git-source-directory`, `--git-source-ref`, `--git-source-repo`, `--ignore-file`, `--input-values`, `--inputs-file`, `--labels`, `--local-source`, `--preview-mode`, `--service-account`, `--tf-version-constraint`, `--worker-pool` | `--config-file`, `--request-id` |
| `previews delete` | Full | `--async`, `--location` |  | `--request-id` |
| `previews describe` | Full | `--location` |  |  |
| `previews export` | Partial | `--location` | `--file` |  |
| `previews list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `resource-changes describe` | Full | `--location`, `--preview` |  |  |
| `resource-changes list` | Partial | `--filter`, `--location`, `--preview` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `resource-drifts describe` | Full | `--location`, `--preview` |  |  |
| `resource-drifts list` | Partial | `--filter`, `--location`, `--preview` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `resources describe` | Full | `--deployment`, `--location`, `--revision` |  |  |
| `resources list` | Partial | `--deployment`, `--filter`, `--location`, `--revision` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `revisions describe` | Full | `--deployment`, `--location` |  |  |
| `revisions export-statefile` | Full | `--deployment`, `--location` |  |  |
| `revisions list` | Partial | `--deployment`, `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `terraform-versions describe` | Full | `--location` |  |  |
| `terraform-versions list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

### gcloud init

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `init` | Full | `--console-only`, `--no-browser`, `--no-launch-browser`, `--skip-diagnostics` |  |  |

### gcloud kms

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `autokey-config describe` | Full | `--folder` |  |  |
| `autokey-config show-effective-config` | Full | `--folder` |  |  |
| `autokey-config update` | Full |  |  | `--config-file`, `--folder`, `--key-project`, `--update-mask` |
| `ekm-config add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `ekm-config describe` | Full | `--location` |  |  |
| `ekm-config get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `ekm-config remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `ekm-config set-iam-policy` | Full | `--location` |  |  |
| `ekm-config update` | Partial | `--location` | `--default-ekm-connection` | `--config-file`, `--update-mask` |
| `ekm-connections add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `ekm-connections create` | Partial | `--location` | `--crypto-space-path`, `--endpoint-filter`, `--hostname`, `--key-management-mode`, `--server-certificates-files`, `--service-directory-service` | `--config-file` |
| `ekm-connections describe` | Full | `--location` |  |  |
| `ekm-connections get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `ekm-connections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `ekm-connections remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `ekm-connections set-iam-policy` | Full | `--location` |  |  |
| `ekm-connections update` | Partial | `--location` | `--crypto-space-path`, `--endpoint-filter`, `--hostname`, `--key-management-mode`, `--server-certificates-files`, `--service-directory-service` | `--config-file`, `--update-mask` |
| `import-jobs add-iam-policy-binding` | Full | `--keyring`, `--location`, `--member`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `import-jobs create` | Partial | `--keyring`, `--location` | `--import-method`, `--protection-level`, `--single-tenant-hsm-instance` | `--config-file` |
| `import-jobs describe` | Partial | `--keyring`, `--location` | `--attestation-file` |  |
| `import-jobs get-iam-policy` | Partial | `--filter`, `--keyring`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `import-jobs list` | Partial | `--filter`, `--keyring`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `import-jobs remove-iam-policy-binding` | Full | `--keyring`, `--location`, `--member`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `import-jobs set-iam-policy` | Full | `--keyring`, `--location` |  |  |
| `inventory get-protected-resources-summary` | Partial | `--fallback-scope` | `--keyname`, `--keyring`, `--location` | `--crypto-key` |
| `inventory list-keys` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `inventory search-protected-resources` | Partial | `--filter`, `--page-size`, `--resource-types`, `--scope` | `--keyname`, `--keyring`, `--limit`, `--location`, `--sort-by`, `--uri` | `--crypto-key` |
| `key-handles create` | Partial | `--key-handle-id`, `--location` | `--generate-key-handle-id`, `--resource-type` | `--config-file` |
| `key-handles describe` | Full | `--location` |  |  |
| `key-handles list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--resource-type`, `--sort-by`, `--uri` |  |
| `keyrings add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `keyrings create` | Full | `--location` |  | `--config-file` |
| `keyrings delete` | Full | `--location` |  |  |
| `keyrings describe` | Full | `--location` |  |  |
| `keyrings get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `keyrings list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `keyrings remove-iam-policy-binding` | Partial | `--all`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `keyrings set-iam-policy` | Full | `--location` |  |  |
| `keys add-iam-policy-binding` | Partial | `--keyring`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `keys create` | Partial | `--crypto-key-backend`, `--default-algorithm`, `--hsm-trusted-wrapping`, `--keyring`, `--location`, `--next-rotation-time`, `--protection-level`, `--purpose`, `--rotation-period` | `--allowed-access-reasons`, `--destroy-scheduled-duration`, `--import-only`, `--labels`, `--skip-initial-version-creation` | `--config-file` |
| `keys delete` | Full | `--keyring`, `--location` |  |  |
| `keys describe` | Full | `--keyring`, `--location` |  |  |
| `keys get-iam-policy` | Partial | `--filter`, `--keyring`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `keys list` | Partial | `--filter`, `--keyring`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `keys remove-iam-policy-binding` | Partial | `--all`, `--keyring`, `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `keys remove-rotation-schedule` | Full | `--keyring`, `--location` |  |  |
| `keys set-iam-policy` | Full | `--keyring`, `--location` |  |  |
| `keys set-primary-version` | Full | `--keyring`, `--location` |  | `--version` |
| `keys set-rotation-schedule` | Full | `--keyring`, `--location`, `--next-rotation-time`, `--rotation-period` |  |  |
| `keys update` | Partial | `--keyring`, `--location` | `--allowed-access-reasons`, `--clear-labels`, `--default-algorithm`, `--next-rotation-time`, `--primary-version`, `--remove-key-access-justifications-policy`, `--remove-labels`, `--remove-rotation-schedule`, `--rotation-period`, `--update-labels` | `--config-file`, `--update-mask` |
| `keys versions create` | Partial | `--key`, `--keyring`, `--location` | `--ekm-connection-key-path`, `--external-key-uri`, `--primary` | `--algorithm`, `--config-file`, `--protection-level` |
| `keys versions describe` | Partial | `--key`, `--keyring`, `--location` | `--attestation-file` |  |
| `keys versions destroy` | Full | `--key`, `--keyring`, `--location` |  |  |
| `keys versions disable` | Full | `--key`, `--keyring`, `--location` |  |  |
| `keys versions enable` | Full | `--key`, `--keyring`, `--location` |  |  |
| `keys versions list` | Partial | `--filter`, `--key`, `--keyring`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `keys versions restore` | Full | `--key`, `--keyring`, `--location` |  |  |
| `keys versions update` | Partial | `--key`, `--keyring`, `--location`, `--state` | `--ekm-connection-key-path`, `--external-key-uri` | `--config-file`, `--crypto-key-backend`, `--protection-level`, `--update-mask` |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations describe` | Full | `--location` |  |  |
| `retired-resources describe` | Full | `--location` |  |  |
| `retired-resources list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `single-tenant-hsm create` | Partial | `--location` | `--key-portability-enabled`, `--single-tenant-hsm-instance-id`, `--total-approver-count` | `--config-file` |
| `single-tenant-hsm describe` | Full | `--location` |  |  |
| `single-tenant-hsm list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `single-tenant-hsm proposal create` | Partial | `--crypto-key-version-name`, `--location`, `--operation-type`, `--two-factor-public-key-pem` | `--member-public-key-pem`, `--required-approver-count`, `--single-tenant-hsm-instance-proposal-id`, `--two-factor-public-key-pems` | `--config-file`, `--hsm-instance` |
| `single-tenant-hsm proposal describe` | Partial | `--location` | `--single_tenant_hsm_instance` | `--hsm-instance` |
| `single-tenant-hsm proposal list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--hsm-instance` |

**Missing:** `asymmetric-decrypt`, `asymmetric-sign`, `decapsulate`, `decrypt`, `encrypt`, `keys versions delete`, `keys versions export-trusted-key-wrapped`, `keys versions get-certificate-chain`, `keys versions get-public-key`, `keys versions import`, `keys versions import-trusted-key-wrapped`, `mac-sign`, `mac-verify`, `raw-decrypt`, `raw-encrypt`, `single-tenant-hsm proposal approve`, `single-tenant-hsm proposal delete`, `single-tenant-hsm proposal execute`

### gcloud logging

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `buckets create` | Partial | `--cmek-kms-key-name`, `--description`, `--enable-analytics`, `--index`, `--location`, `--restricted-fields`, `--retention-days` | `--async` | `--billing-account`, `--config-file`, `--folder`, `--organization` |
| `buckets delete` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `buckets describe` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `buckets list` | Partial | `--billing-account`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `buckets undelete` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `buckets update` | Partial | `--billing-account`, `--cmek-kms-key-name`, `--description`, `--enable-analytics`, `--folder`, `--location`, `--organization`, `--restricted-fields`, `--retention-days` | `--add-index`, `--async`, `--clear-indexes`, `--locked`, `--remove-indexes`, `--update-index` | `--config-file`, `--index`, `--update-mask` |
| `copy` | Partial |  | `--billing-account`, `--folder`, `--location`, `--log-filter`, `--organization` | `--config-file` |
| `links create` | Partial | `--billing-account`, `--bucket`, `--description`, `--folder`, `--location`, `--organization` | `--async` | `--config-file` |
| `links delete` | Partial | `--billing-account`, `--bucket`, `--folder`, `--location`, `--organization` | `--async` |  |
| `links describe` | Full | `--billing-account`, `--bucket`, `--folder`, `--location`, `--organization` |  |  |
| `links list` | Partial | `--billing-account`, `--bucket`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `locations describe` | Full | `--billing-account`, `--folder`, `--organization` |  |  |
| `locations list` | Partial | `--billing-account`, `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `logs delete` | Full |  |  | `--billing-account`, `--folder`, `--organization` |
| `logs list` | Partial | `--filter` | `--bucket`, `--limit`, `--location`, `--sort-by`, `--view` | `--billing-account`, `--folder`, `--organization`, `--page-size` |
| `metrics create` | Partial | `--bucket-name`, `--description`, `--log-filter` | `--config-from-file` | `--billing-account`, `--config-file`, `--folder`, `--organization` |
| `metrics delete` | Full |  |  | `--billing-account`, `--folder`, `--organization` |
| `metrics describe` | Full |  |  | `--billing-account`, `--folder`, `--organization` |
| `metrics list` | Partial | `--filter` | `--limit`, `--sort-by` | `--billing-account`, `--folder`, `--organization`, `--page-size` |
| `metrics update` | Partial | `--bucket-name`, `--description`, `--log-filter` | `--config-from-file` | `--billing-account`, `--config-file`, `--folder`, `--organization` |
| `operations cancel` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `operations describe` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `operations list` | Partial | `--billing-account`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--operation-filter`, `--page-token`, `--sort-by` |  |
| `read` | Partial | `--billing-account`, `--folder`, `--freshness`, `--limit`, `--order`, `--organization` | `--bucket`, `--location`, `--resource-names`, `--view` | `--config-file`, `--order-by`, `--page-size` |
| `recent-queries list` | Partial | `--billing-account`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `resource-descriptors list` | Partial | `--filter` | `--limit`, `--sort-by` | `--page-size` |
| `saved-queries create` | Partial | `--billing-account`, `--description`, `--display-name`, `--folder`, `--location`, `--organization`, `--visibility` | `--id`, `--log-filter`, `--sql-query-text`, `--summary-field-end`, `--summary-field-start`, `--summary-fields` | `--config-file`, `--query` |
| `saved-queries delete` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `saved-queries describe` | Full | `--billing-account`, `--folder`, `--location`, `--organization` |  |  |
| `saved-queries list` | Partial | `--billing-account`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `saved-queries update` | Partial | `--billing-account`, `--description`, `--display-name`, `--folder`, `--location`, `--organization`, `--visibility` | `--add-summary-field`, `--clear-summary-fields`, `--log-filter`, `--name`, `--remove-summary-field`, `--sql-query-text`, `--summary-field-end`, `--summary-field-start` | `--config-file`, `--query`, `--update-mask` |
| `scopes create` | Partial | `--description`, `--folder`, `--organization` | `--resource-names` | `--billing-account`, `--config-file`, `--location`, `--resource-name` |
| `scopes delete` | Full | `--folder`, `--organization` |  | `--billing-account`, `--location` |
| `scopes describe` | Full | `--folder`, `--organization` |  | `--billing-account`, `--location` |
| `scopes list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--billing-account`, `--location` |
| `scopes update` | Partial | `--description` | `--resource-names` | `--billing-account`, `--config-file`, `--folder`, `--location`, `--organization`, `--resource-name`, `--update-mask` |
| `settings describe` | Full | `--billing-account`, `--folder`, `--organization` |  |  |
| `settings update` | Partial | `--disable-default-sink`, `--folder`, `--kms-key-name`, `--organization`, `--storage-location` | `--clear-kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project` | `--billing-account`, `--config-file`, `--update-mask` |
| `sinks create` | Partial | `--billing-account`, `--custom-writer-identity`, `--description`, `--disabled`, `--folder`, `--include-children`, `--log-filter`, `--organization` | `--exclusion`, `--intercept-children`, `--use-partitioned-tables` | `--config-file`, `--destination`, `--unique-writer-identity` |
| `sinks delete` | Full | `--billing-account`, `--folder`, `--organization` |  |  |
| `sinks describe` | Full | `--billing-account`, `--folder`, `--organization` |  |  |
| `sinks list` | Partial | `--billing-account`, `--filter`, `--folder`, `--organization` | `--limit`, `--sink-filter`, `--sort-by` | `--page-size` |
| `sinks update` | Partial | `--billing-account`, `--custom-writer-identity`, `--description`, `--disabled`, `--folder`, `--include-children`, `--log-filter`, `--organization` | `--add-exclusion`, `--clear-exclusions`, `--intercept-children`, `--remove-exclusions`, `--update-exclusion`, `--use-partitioned-tables` | `--config-file`, `--destination`, `--unique-writer-identity`, `--update-mask` |
| `views create` | Full | `--billing-account`, `--bucket`, `--description`, `--folder`, `--location`, `--log-filter`, `--organization` |  | `--config-file` |
| `views delete` | Full | `--billing-account`, `--bucket`, `--folder`, `--location`, `--organization` |  |  |
| `views describe` | Full | `--billing-account`, `--bucket`, `--folder`, `--location`, `--organization` |  |  |
| `views list` | Partial | `--billing-account`, `--bucket`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `views update` | Full | `--billing-account`, `--bucket`, `--description`, `--folder`, `--location`, `--log-filter`, `--organization` |  | `--config-file`, `--update-mask` |
| `write` | Partial |  | `--billing-account`, `--folder`, `--monitored-resource-labels`, `--monitored-resource-type`, `--organization`, `--payload-type`, `--severity` | `--config-file` |

**Missing:** `views add-iam-policy-binding`, `views get-iam-policy`, `views remove-iam-policy-binding`, `views set-iam-policy`

### gcloud looker

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backups create` | Full | `--endpoint-mode`, `--instance`, `--region` |  | `--async` |
| `backups delete` | Full | `--async`, `--endpoint-mode`, `--instance`, `--region` |  |  |
| `backups describe` | Full | `--endpoint-mode`, `--instance`, `--region` |  |  |
| `backups list` | Partial | `--endpoint-mode`, `--filter`, `--instance`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances create` | Partial | `--async`, `--endpoint-mode`, `--region` | `--accelerated-security-patch-enabled`, `--catalog-integration-opt-out`, `--class-type`, `--consumer-network`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--edition`, `--fips-enabled`, `--google-auth-enabled`, `--kms-key`, `--maintenance-window-day`, `--maintenance-window-time`, `--oauth-client-id`, `--oauth-client-secret`, `--private-ip-enabled`, `--psc-allowed-vpcs`, `--psc-enabled`, `--public-ip-enabled`, `--release-channel`, `--reserved-range`, `--workforce-auth-enabled` | `--config-file` |
| `instances delete` | Partial | `--async`, `--endpoint-mode`, `--region` | `--force` |  |
| `instances describe` | Full | `--endpoint-mode`, `--region` |  |  |
| `instances export` | Partial | `--endpoint-mode`, `--region` | `--kms-key`, `--target-gcs-uri` | `--async`, `--config-file` |
| `instances import` | Partial | `--endpoint-mode`, `--region` | `--source-gcs-uri` | `--async`, `--config-file` |
| `instances list` | Partial | `--endpoint-mode`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances restart` | Full | `--async`, `--endpoint-mode`, `--region` |  |  |
| `instances restore` | Partial | `--async`, `--endpoint-mode`, `--region` | `--backup` | `--config-file` |
| `instances update` | Partial | `--async`, `--endpoint-mode`, `--region` | `--accelerated-security-patch-enabled`, `--add-developer-users`, `--add-standard-users`, `--add-viewer-users`, `--allowed-email-domains`, `--catalog-integration-opt-out`, `--class-type`, `--clear-periodic-export-config`, `--clear-psc-allowed-vpcs`, `--clear-psc-service-attachments`, `--custom-domain`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--egress-enabled`, `--egress-fqdns`, `--google-auth-enabled`, `--linked-lsp-project-number`, `--maintenance-window-day`, `--maintenance-window-time`, `--marketplace-enabled`, `--oauth-client-id`, `--oauth-client-secret`, `--periodic-export-gcs-uri`, `--periodic-export-kms-key`, `--periodic-export-start-time`, `--psc-allowed-vpcs`, `--psc-service-attachment`, `--public-ip-enabled`, `--release-channel`, `--workforce-auth-enabled` | `--config-file`, `--update-mask` |
| `operations cancel` | Full | `--endpoint-mode`, `--region` |  |  |
| `operations describe` | Full | `--endpoint-mode`, `--region` |  |  |
| `operations list` | Partial | `--endpoint-mode`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `regions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

### gcloud lustre

**Stub:** `instances create`, `instances delete`, `instances describe`, `instances export-data`, `instances import-data`, `instances list`, `instances update`, `operations cancel`, `operations describe`, `operations list`

**Missing:** `instances directory-policies create`, `instances directory-policies delete`, `instances directory-policies describe`, `instances directory-policies list`, `instances reschedule-maintenance`, `operations delete`, `operations wait`

### gcloud managed-kafka

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `acls add-acl-entry` | Partial | `--cluster`, `--location` | `--host`, `--operation`, `--permission-type`, `--principal` | `--config-file` |
| `acls create` | Partial | `--cluster`, `--location` | `--acl-entries-from-file`, `--acl-entry` | `--config-file` |
| `acls delete` | Full | `--cluster`, `--location` |  |  |
| `acls describe` | Full | `--cluster`, `--location` |  |  |
| `acls list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` | `--cluster` |
| `acls remove-acl-entry` | Partial | `--cluster`, `--location` | `--host`, `--operation`, `--permission-type`, `--principal` | `--config-file` |
| `acls update` | Partial | `--cluster`, `--location` | `--acl-entries-from-file`, `--acl-entry`, `--etag` | `--config-file`, `--update-mask` |
| `clusters create` | Partial | `--allowed-source-ip-ranges`, `--async`, `--location`, `--public-cluster` | `--auto-rebalance`, `--broker-disk`, `--cpu`, `--encryption-key`, `--labels`, `--memory`, `--mtls-ca-pools`, `--ssl-principal-mapping-rules`, `--subnets` | `--broker-disk-size-gib`, `--config-file`, `--no-public-cluster` |
| `clusters delete` | Full | `--async`, `--location` |  |  |
| `clusters describe` | Partial | `--location` | `--full` |  |
| `clusters list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `clusters update` | Partial | `--allowed-source-ip-ranges`, `--async`, `--location`, `--public-cluster` | `--allow-broker-downscale-on-cluster-upscale`, `--auto-rebalance`, `--broker-disk`, `--clear-mtls-ca-pools`, `--cpu`, `--labels`, `--memory`, `--mtls-ca-pools`, `--ssl-principal-mapping-rules`, `--subnets` | `--broker-disk-size-gib`, `--config-file`, `--no-public-cluster`, `--update-mask` |
| `connect-clusters create` | Partial | `--async`, `--config-file`, `--location` | `--additional-subnet`, `--configs`, `--cpu`, `--dns-name`, `--kafka-cluster`, `--labels`, `--memory`, `--primary-subnet`, `--secret` |  |
| `connect-clusters delete` | Full | `--async`, `--location` |  |  |
| `connect-clusters describe` | Full | `--location` |  |  |
| `connect-clusters list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `connect-clusters update` | Partial | `--async`, `--config-file`, `--location` | `--additional-subnet`, `--clear-configs`, `--clear-dns-names`, `--clear-labels`, `--clear-secrets`, `--configs`, `--cpu`, `--dns-name`, `--labels`, `--memory`, `--primary-subnet`, `--secret` | `--update-mask` |
| `connectors create` | Partial | `--config-file`, `--connect-cluster`, `--location` | `--configs`, `--task-restart-max-backoff`, `--task-restart-min-backoff`, `--task-retry-disabled` |  |
| `connectors delete` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors describe` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` | `--connect-cluster` |
| `connectors pause` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors restart` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors resume` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors stop` | Full | `--connect-cluster`, `--location` |  |  |
| `connectors update` | Partial | `--config-file`, `--connect-cluster`, `--location` | `--configs`, `--task-restart-max-backoff`, `--task-restart-min-backoff`, `--task-retry-disabled` | `--update-mask` |
| `consumer-groups delete` | Full | `--cluster`, `--location` |  |  |
| `consumer-groups describe` | Full | `--cluster`, `--location` |  |  |
| `consumer-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--view` | `--cluster` |
| `consumer-groups update` | Partial | `--cluster`, `--location` | `--topics-file` | `--config-file`, `--update-mask` |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `topics create` | Partial | `--cluster`, `--location` | `--configs`, `--partitions`, `--replication-factor` | `--config-file` |
| `topics delete` | Full | `--cluster`, `--location` |  |  |
| `topics describe` | Full | `--cluster`, `--location` |  |  |
| `topics list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` | `--cluster` |
| `topics update` | Partial | `--cluster`, `--location` | `--clear-configs`, `--configs`, `--partitions` | `--config-file`, `--update-mask` |

### gcloud memcache

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `instances apply-parameters` | Full | `--apply-all`, `--async`, `--node-ids`, `--region` |  |  |
| `instances create` | Partial | `--async`, `--region` | `--authorized-network`, `--display-name`, `--labels`, `--maintenance-window-day`, `--maintenance-window-duration`, `--maintenance-window-start-time`, `--memcached-version`, `--node-count`, `--node-cpu`, `--node-memory`, `--parameters`, `--reserved-ip-range-id`, `--tags`, `--zones` | `--config-file` |
| `instances delete` | Full | `--async`, `--region` |  |  |
| `instances describe` | Full | `--region` |  |  |
| `instances list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances update` | Partial | `--async`, `--region` | `--display-name`, `--labels`, `--maintenance-version`, `--maintenance-window-any`, `--maintenance-window-day`, `--maintenance-window-duration`, `--maintenance-window-start-time`, `--node-count`, `--parameters` | `--config-file`, `--update-mask` |
| `instances upgrade` | Partial | `--async`, `--region` | `--memcached-version` | `--config-file` |
| `operations describe` | Full | `--region` |  |  |
| `operations list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `regions describe` | Full |  |  |  |
| `regions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

**Missing:** `instances reschedule-maintenance`, `operations delete`

### gcloud memorystore

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `acl-policies create` | Partial | `--location` | `--request-id`, `--rules` | `--config-file` |
| `acl-policies delete` | Partial | `--location` | `--async`, `--etag`, `--request-id` |  |
| `acl-policies describe` | Full | `--location` |  |  |
| `acl-policies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `acl-policies update` | Partial | `--location` | `--add-rules`, `--async`, `--clear-rules`, `--remove-rules`, `--request-id`, `--rules` | `--config-file`, `--update-mask` |
| `backup-collections backups delete` | Partial | `--backup-collection`, `--location` | `--async`, `--request-id` |  |
| `backup-collections backups describe` | Full | `--backup-collection`, `--location` |  |  |
| `backup-collections backups export` | Partial | `--backup-collection`, `--location` | `--async`, `--gcs-bucket` | `--config-file` |
| `backup-collections backups list` | Partial | `--backup-collection`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `backup-collections describe` | Full | `--location` |  |  |
| `backup-collections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instances backup` | Partial | `--location` | `--async`, `--backup-id`, `--ttl` | `--config-file` |
| `instances create` | Partial | `--location`, `--zone-distribution-config-zones` | `--acl-policy`, `--aof-config-append-fsync`, `--async`, `--async-instance-endpoints-deletion-enabled`, `--authorization-mode`, `--automated-backup-config-mode`, `--automated-backup-config-retention`, `--cross-instance-replication-config-role`, `--cross-instance-replication-config-secondary-instances`, `--deletion-protection-enabled`, `--endpoints`, `--engine-configs`, `--engine-version`, `--fixed-frequency-schedule-start-time-hours`, `--fixed-frequency-schedule-start-time-minutes`, `--fixed-frequency-schedule-start-time-nanos`, `--fixed-frequency-schedule-start-time-seconds`, `--gcs-source-uris`, `--key-ring`, `--kms-key`, `--labels`, `--maintenance-policy-weekly-window`, `--managed-backup-source`, `--mode`, `--node-type`, `--ondemand-maintenance`, `--persistence-config-mode`, `--primary-instance`, `--psc-auto-connections`, `--rdb-config-snapshot-period`, `--rdb-config-snapshot-start-time`, `--replica-count`, `--request-id`, `--rotate-server-certificate`, `--server-ca-mode`, `--server-ca-pool`, `--shard-count`, `--simulate-maintenance-event`, `--transit-encryption-mode`, `--zone-distribution-config`, `--zone-distribution-config-mode` | `--config-file` |
| `instances create-token-auth-user` | Full | `--async`, `--location`, `--token-auth-user` |  |  |
| `instances delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `instances describe` | Full | `--location` |  |  |
| `instances finish-migration` | Partial | `--location` | `--async`, `--force` | `--config-file` |
| `instances get-certificate-authority` | Full | `--location` |  |  |
| `instances get-shared-regional-certificate-authority` | Full | `--location` |  |  |
| `instances list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instances reschedule-maintenance` | Partial | `--location` | `--async`, `--reschedule-type`, `--schedule-time` | `--config-file` |
| `instances start-migration` | Partial | `--location` | `--async`, `--self-managed-source-ip-address`, `--self-managed-source-network-attachment`, `--self-managed-source-port` | `--config-file` |
| `instances token-auth-users auth-tokens delete` | Full | `--async`, `--instance`, `--location`, `--token-auth-user` |  |  |
| `instances token-auth-users auth-tokens describe` | Full | `--instance`, `--location`, `--token-auth-user` |  |  |
| `instances token-auth-users auth-tokens list` | Partial | `--filter`, `--instance`, `--location`, `--page-size`, `--token-auth-user` | `--limit`, `--sort-by`, `--uri` |  |
| `instances token-auth-users create-auth-token` | Full | `--async`, `--instance`, `--location` |  |  |
| `instances token-auth-users delete` | Full | `--async`, `--force`, `--instance`, `--location`, `--request-id` |  |  |
| `instances token-auth-users describe` | Full | `--instance`, `--location` |  |  |
| `instances token-auth-users list` | Partial | `--filter`, `--instance`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instances update` | Partial | `--location` | `--acl-policy`, `--add-cross-instance-replication-config-secondary-instances`, `--add-endpoints`, `--add-maintenance-policy-weekly-window`, `--aof-config-append-fsync`, `--async`, `--async-instance-endpoints-deletion-enabled`, `--authorization-mode`, `--automated-backup-config-mode`, `--automated-backup-config-retention`, `--clear-acl-policy`, `--clear-automated-backup-config`, `--clear-cross-instance-replication-config`, `--clear-cross-instance-replication-config-secondary-instances`, `--clear-endpoints`, `--clear-engine-configs`, `--clear-kms-key`, `--clear-labels`, `--clear-maintenance-policy`, `--clear-maintenance-policy-weekly-window`, `--clear-persistence-config`, `--clear-primary-instance`, `--cross-instance-replication-config-role`, `--cross-instance-replication-config-secondary-instances`, `--deletion-protection-enabled`, `--endpoints`, `--engine-configs`, `--engine-version`, `--fixed-frequency-schedule-start-time-hours`, `--fixed-frequency-schedule-start-time-minutes`, `--fixed-frequency-schedule-start-time-nanos`, `--fixed-frequency-schedule-start-time-seconds`, `--key-ring`, `--kms-key`, `--labels`, `--maintenance-policy-weekly-window`, `--maintenance-version`, `--mode`, `--node-type`, `--ondemand-maintenance`, `--persistence-config-mode`, `--primary-instance`, `--rdb-config-snapshot-period`, `--rdb-config-snapshot-start-time`, `--remove-cross-instance-replication-config-secondary-instances`, `--remove-endpoints`, `--remove-engine-configs`, `--remove-labels`, `--remove-maintenance-policy-weekly-window`, `--replica-count`, `--request-id`, `--rotate-server-certificate`, `--shard-count`, `--simulate-maintenance-event`, `--update-engine-configs`, `--update-labels` | `--config-file`, `--update-mask` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Missing:** `acl-policies revisions describe`, `acl-policies revisions list`

### gcloud metastore

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `federations add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `federations create` | Partial | `--async`, `--location` | `--backends`, `--hive-metastore-version`, `--labels`, `--tags` | `--config-file` |
| `federations delete` | Full | `--async`, `--location` |  |  |
| `federations describe` | Full | `--location` |  |  |
| `federations get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `federations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `federations remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `federations set-iam-policy` | Full | `--location` |  |  |
| `federations update` | Partial | `--async`, `--location` | `--clear-backends`, `--clear-labels`, `--remove-backends`, `--remove-labels`, `--update-backends`, `--update-labels` | `--config-file`, `--update-mask` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  |  |
| `services add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `services alter-metadata-resource-location` | Partial | `--async`, `--location` | `--location_uri`, `--resource_name` | `--location-uri`, `--resource-name` |
| `services alter-table-properties` | Partial | `--async`, `--location`, `--properties` | `--table-name`, `--update-mask` | `--table` |
| `services backups create` | Partial | `--async`, `--location`, `--service` | `--description` | `--config-file` |
| `services backups delete` | Full | `--async`, `--location`, `--service` |  |  |
| `services backups describe` | Full | `--location`, `--service` |  |  |
| `services backups list` | Partial | `--filter`, `--location`, `--service` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services create` | Partial | `--async`, `--location` | `--autoscaling-enabled`, `--auxiliary-versions`, `--auxiliary-versions-from-file`, `--consumer-subnetworks`, `--data-catalog-sync`, `--database-type`, `--deletion-protection`, `--enable-scheduled-backup`, `--encryption-kms-key`, `--endpoint-protocol`, `--hive-metastore-configs`, `--hive-metastore-configs-from-file`, `--hive-metastore-version`, `--instance-size`, `--kerberos-principal`, `--keytab`, `--krb5-config`, `--labels`, `--maintenance-window-day`, `--maintenance-window-hour`, `--max-scaling-factor`, `--min-scaling-factor`, `--network`, `--network-config-from-file`, `--port`, `--release-channel`, `--scaling-factor`, `--scheduled-backup-configs-from-file`, `--scheduled-backup-cron`, `--scheduled-backup-location`, `--tags`, `--tier` | `--config-file` |
| `services delete` | Full | `--async`, `--location` |  |  |
| `services describe` | Full | `--location` |  |  |
| `services get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `services list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services migrations delete` | Full | `--async`, `--location`, `--service` |  |  |
| `services migrations describe` | Full | `--location`, `--service` |  |  |
| `services migrations list` | Partial | `--filter`, `--location`, `--service` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `services migrations start` | Full | `--async`, `--conflict-policy`, `--dry-run`, `--hive-catalog`, `--hive-databases`, `--iceberg-catalog`, `--iceberg-namespaces`, `--location`, `--migration-execution-id`, `--mode`, `--report-path` |  |  |
| `services move-table-to-database` | Partial | `--async`, `--location` | `--destination_db_name`, `--source_db_name`, `--table_name` | `--destination-database`, `--source-database`, `--table-name` |
| `services query-metadata` | Full | `--location`, `--query` |  |  |
| `services remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `services restore` | Partial | `--async`, `--backup`, `--location`, `--restore-type` | `--backup-location` | `--source-service` |
| `services set-iam-policy` | Full | `--location` |  |  |
| `services update` | Partial | `--async`, `--location` | `--add-auxiliary-versions`, `--autoscaling-enabled`, `--clear-auxiliary-versions`, `--clear-hive-metastore-configs`, `--clear-labels`, `--data-catalog-sync`, `--deletion-protection`, `--enable-scheduled-backup`, `--endpoint-protocol`, `--instance-size`, `--kerberos-principal`, `--keytab`, `--krb5-config`, `--maintenance-window-day`, `--maintenance-window-hour`, `--max-scaling-factor`, `--min-scaling-factor`, `--port`, `--remove-hive-metastore-configs`, `--remove-labels`, `--scaling-factor`, `--scheduled-backup-configs-from-file`, `--scheduled-backup-cron`, `--scheduled-backup-location`, `--tier`, `--update-auxiliary-versions-from-file`, `--update-hive-metastore-configs`, `--update-hive-metastore-configs-from-file`, `--update-labels` | `--config-file`, `--update-mask` |

**Missing:** `services backups add-iam-policy-binding`, `services backups get-iam-policy`, `services backups remove-iam-policy-binding`, `services backups set-iam-policy`, `services export gcs`, `services import gcs`

### gcloud migration

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `vms image-imports create` | Partial | `--additional-licenses`, `--boot-conversion`, `--description`, `--family-name`, `--generalize`, `--image-name`, `--kms-key`, `--labels`, `--license-type`, `--location`, `--single-region-storage`, `--skip-os-adaptation`, `--source-file`, `--target-project` | `--adaptation-modifiers`, `--guest-os-features`, `--rootfs-uuid` | `--async`, `--config-file` |
| `vms image-imports delete` | Full | `--location` |  | `--async` |
| `vms image-imports describe` | Full | `--location` |  |  |
| `vms image-imports list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `vms machine-image-imports create` | Partial | `--location`, `--machine-image-name`, `--source-file`, `--target-project` | `--adaptation-modifiers`, `--additional-licenses`, `--boot-conversion`, `--description`, `--enable-integrity-monitoring`, `--enable-vtpm`, `--generalize`, `--kms-key`, `--labels`, `--license-type`, `--machine-type`, `--network-interface`, `--rootfs-uuid`, `--scopes`, `--secure-boot`, `--service-account`, `--single-region-storage`, `--skip-os-adaptation`, `--tags` | `--async`, `--config-file` |
| `vms machine-image-imports delete` | Full | `--location` |  | `--async` |
| `vms machine-image-imports describe` | Full | `--location` |  |  |
| `vms machine-image-imports list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `vms target-projects list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--location` |

### gcloud ml

**Stub:** `language analyze-entities`, `language analyze-entity-sentiment`, `language analyze-sentiment`, `language analyze-syntax`, `language classify-text`, `speech recognize`, `speech recognize-long-running`, `video operations describe`, `video operations wait`, `vision detect-document`, `vision detect-faces`, `vision detect-image-properties`, `vision detect-labels`, `vision detect-landmarks`, `vision detect-logos`, `vision detect-objects`, `vision detect-safe-search`, `vision detect-text`, `vision detect-web`, `vision suggest-crop`

**Missing:** `speech operations describe`, `speech operations wait`, `video detect-explicit-content`, `video detect-labels`, `video detect-shot-changes`, `vision detect-text-pdf`, `vision detect-text-tiff`

### gcloud model-armor

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `floorsettings describe` | Full | `--full-uri` |  |  |
| `floorsettings update` | Partial | `--full-uri` | `--add-google-mcp-server-apis`, `--add-integrated-services`, `--add-rai-settings-filters`, `--advanced-config-deidentify-template`, `--advanced-config-inspect-template`, `--basic-config-filter-enforcement`, `--clear-google-mcp-server-apis`, `--clear-integrated-services`, `--clear-rai-settings-filters`, `--csam-filter-settings-confidence-level`, `--csam-filter-settings-enforcement`, `--data-residency-compliant`, `--enable-floor-setting-enforcement`, `--enable-google-mcp-server-cloud-logging`, `--enable-multi-language-detection`, `--enable-vertex-ai-cloud-logging`, `--google-mcp-server-apis`, `--google-mcp-server-enforcement-type`, `--malicious-uri-filter-settings-enforcement`, `--pi-and-jailbreak-filter-settings-confidence-level`, `--pi-and-jailbreak-filter-settings-enforcement`, `--rai-settings-filters`, `--remove-google-mcp-server-apis`, `--remove-integrated-services`, `--remove-rai-settings-filters`, `--vertex-ai-enforcement-type` | `--config-file`, `--update-mask` |
| `templates create` | Partial | `--location` | `--advanced-config-deidentify-template`, `--advanced-config-inspect-template`, `--basic-config-filter-enforcement`, `--csam-filter-settings-confidence-level`, `--csam-filter-settings-enforcement`, `--filter-version-selector`, `--filter-version-selector-alias`, `--labels`, `--malicious-uri-filter-settings-enforcement`, `--pi-and-jailbreak-filter-settings-confidence-level`, `--pi-and-jailbreak-filter-settings-enforcement`, `--rai-settings-filters`, `--request-id`, `--template-metadata-custom-llm-response-safety-error-code`, `--template-metadata-custom-llm-response-safety-error-message`, `--template-metadata-custom-prompt-safety-error-code`, `--template-metadata-custom-prompt-safety-error-message`, `--template-metadata-ignore-partial-invocation-failures`, `--template-metadata-log-operations`, `--template-metadata-log-sanitize-operations` | `--config-file` |
| `templates delete` | Partial | `--location` | `--request-id` |  |
| `templates describe` | Full | `--location` |  |  |
| `templates list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `templates sanitize-model-response` | Partial | `--location` | `--model-response-data-byte-item-from-file`, `--model-response-data-byte-item-type`, `--model-response-data-text`, `--user-prompt` | `--config-file` |
| `templates sanitize-user-prompt` | Partial | `--location` | `--byte-item-data-from-file`, `--byte-item-data-type`, `--user-prompt-data-text` | `--config-file` |
| `templates update` | Partial | `--location` | `--add-rai-settings-filters`, `--advanced-config-deidentify-template`, `--advanced-config-inspect-template`, `--basic-config-filter-enforcement`, `--clear-filter-config`, `--clear-labels`, `--clear-rai-settings-filters`, `--clear-template-metadata`, `--csam-filter-settings-confidence-level`, `--csam-filter-settings-enforcement`, `--filter-version-selector`, `--filter-version-selector-alias`, `--labels`, `--malicious-uri-filter-settings-enforcement`, `--pi-and-jailbreak-filter-settings-confidence-level`, `--pi-and-jailbreak-filter-settings-enforcement`, `--rai-settings-filters`, `--remove-labels`, `--remove-rai-settings-filters`, `--request-id`, `--template-metadata-custom-llm-response-safety-error-code`, `--template-metadata-custom-llm-response-safety-error-message`, `--template-metadata-custom-prompt-safety-error-code`, `--template-metadata-custom-prompt-safety-error-message`, `--template-metadata-ignore-partial-invocation-failures`, `--template-metadata-log-operations`, `--template-metadata-log-sanitize-operations`, `--update-labels` | `--config-file`, `--update-mask` |

### gcloud monitoring

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `alerts describe` | Full |  |  |  |
| `alerts list` | Full | `--filter`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |  |
| `dashboards create` | Partial | `--config-from-file` | `--config`, `--validate-only` | `--display-name` |
| `dashboards delete` | Full |  |  |  |
| `dashboards describe` | Full |  |  |  |
| `dashboards list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `dashboards update` | Partial | `--config-from-file` | `--config` | `--display-name` |
| `policies create` | Partial | `--display-name`, `--documentation`, `--enabled`, `--notification-channels`, `--policy-from-file` | `--aggregation`, `--combiner`, `--condition-display-name`, `--condition-filter`, `--documentation-format`, `--documentation-from-file`, `--duration`, `--if`, `--policy`, `--trigger-count`, `--trigger-percent`, `--user-labels` | `--no-enabled` |
| `policies delete` | Full |  |  |  |
| `policies describe` | Full |  |  |  |
| `policies list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `policies update` | Partial | `--add-notification-channels`, `--enabled`, `--fields`, `--policy-from-file`, `--remove-notification-channels` | `--clear-notification-channels`, `--clear-user-labels`, `--combiner`, `--display-name`, `--documentation`, `--documentation-format`, `--documentation-from-file`, `--policy`, `--remove-user-labels`, `--set-notification-channels`, `--update-user-labels` | `--no-enabled` |
| `snoozes cancel` | Full |  |  |  |
| `snoozes create` | Full | `--criteria-filter`, `--criteria-policies`, `--display-name`, `--end-time`, `--snooze-from-file`, `--start-time` |  |  |
| `snoozes describe` | Full |  |  |  |
| `snoozes list` | Partial | `--filter`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `snoozes update` | Partial | `--display-name`, `--end-time`, `--snooze-from-file`, `--start-time` | `--fields` |  |
| `uptime create` | Partial | `--path`, `--period`, `--port`, `--protocol`, `--resource-type`, `--timeout` | `--body`, `--content-type`, `--custom-content-type`, `--group-id`, `--group-type`, `--headers`, `--json-path`, `--json-path-matcher-type`, `--mask-headers`, `--matcher-content`, `--matcher-type`, `--password`, `--pings-count`, `--regions`, `--request-method`, `--resource-labels`, `--service-agent-auth`, `--status-classes`, `--status-codes`, `--synthetic-target`, `--user-labels`, `--username`, `--validate-ssl` | `--config-from-file`, `--display-name`, `--host` |
| `uptime delete` | Full |  |  |  |
| `uptime describe` | Full |  |  |  |
| `uptime update` | Partial | `--display-name`, `--path`, `--period`, `--port`, `--timeout` | `--add-regions`, `--add-status-classes`, `--add-status-codes`, `--body`, `--clear-headers`, `--clear-regions`, `--clear-status-classes`, `--clear-status-codes`, `--clear-user-labels`, `--content-type`, `--custom-content-type`, `--json-path`, `--json-path-matcher-type`, `--mask-headers`, `--matcher-content`, `--matcher-type`, `--password`, `--pings-count`, `--remove-headers`, `--remove-regions`, `--remove-status-classes`, `--remove-status-codes`, `--remove-user-labels`, `--request-method`, `--service-agent-auth`, `--set-regions`, `--set-status-classes`, `--set-status-codes`, `--update-headers`, `--update-user-labels`, `--username`, `--validate-ssl` | `--config-from-file`, `--host`, `--protocol`, `--resource-type` |

**Missing:** `policies conditions create`, `policies conditions delete`, `policies conditions describe`, `policies conditions update`, `policies migrate`, `uptime list-configs`, `uptime list-ips`

### gcloud netapp

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `active-directories create` | Partial | `--location` | `--administrators`, `--async`, `--backup-operators`, `--description`, `--dns`, `--domain`, `--enable-aes`, `--enable-ldap-signing`, `--encrypt-dc-connections`, `--kdc-hostname`, `--kdc-ip`, `--labels`, `--net-bios-prefix`, `--nfs-users-with-ldap`, `--organizational-unit`, `--password`, `--security-operators`, `--site`, `--username` | `--config-file` |
| `active-directories delete` | Partial | `--location` | `--async` |  |
| `active-directories describe` | Full | `--location` |  |  |
| `active-directories list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `active-directories update` | Partial | `--location` | `--administrators`, `--async`, `--backup-operators`, `--clear-labels`, `--description`, `--dns`, `--domain`, `--enable-aes`, `--enable-ldap-signing`, `--encrypt-dc-connections`, `--kdc-hostname`, `--kdc-ip`, `--net-bios-prefix`, `--nfs-users-with-ldap`, `--organizational-unit`, `--password`, `--remove-labels`, `--security-operators`, `--site`, `--update-labels`, `--username` | `--config-file`, `--update-mask` |
| `backup-policies create` | Partial | `--location` | `--async`, `--daily-backup-limit`, `--description`, `--enabled`, `--labels`, `--monthly-backup-limit`, `--weekly-backup-limit` | `--config-file` |
| `backup-policies delete` | Partial | `--location` | `--async` |  |
| `backup-policies describe` | Full | `--location` |  |  |
| `backup-policies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `backup-policies update` | Partial | `--location` | `--async`, `--clear-labels`, `--daily-backup-limit`, `--description`, `--enabled`, `--monthly-backup-limit`, `--remove-labels`, `--update-labels`, `--weekly-backup-limit` | `--config-file`, `--update-mask` |
| `backup-vaults backups create` | Partial | `--backup-vault`, `--location`, `--ontap-source` | `--async`, `--description`, `--labels`, `--source-snapshot`, `--source-volume` | `--config-file` |
| `backup-vaults backups delete` | Partial | `--backup-vault`, `--location` | `--async` |  |
| `backup-vaults backups describe` | Full | `--backup-vault`, `--location` |  |  |
| `backup-vaults backups list` | Partial | `--backup-vault`, `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `backup-vaults backups update` | Partial | `--backup-vault`, `--location` | `--async`, `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `backup-vaults create` | Partial | `--location` | `--async`, `--backup-retention-policy`, `--description`, `--kms-config`, `--labels` | `--config-file` |
| `backup-vaults delete` | Partial | `--location` | `--async` |  |
| `backup-vaults describe` | Full | `--location` |  |  |
| `backup-vaults list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `backup-vaults update` | Partial | `--location` | `--async`, `--backup-retention-policy`, `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `host-groups create` | Partial | `--location` | `--async`, `--description`, `--hosts`, `--labels`, `--os-type`, `--type` | `--config-file` |
| `host-groups delete` | Partial | `--location` | `--async` |  |
| `host-groups describe` | Full | `--location` |  |  |
| `host-groups list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `host-groups update` | Partial | `--location` | `--async`, `--clear-labels`, `--description`, `--hosts`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `kms-configs create` | Partial | `--location` | `--async`, `--description`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels` | `--config-file` |
| `kms-configs delete` | Partial | `--location` | `--async` |  |
| `kms-configs describe` | Full | `--location` |  |  |
| `kms-configs encrypt` | Partial | `--location` | `--async` |  |
| `kms-configs list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `kms-configs update` | Partial | `--location` | `--async`, `--clear-labels`, `--description`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `kms-configs verify` | Full | `--location` |  |  |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `storage-pools create` | Partial | `--location`, `--zone` | `--active-directory`, `--allow-auto-tiering`, `--async`, `--capacity`, `--custom-performance-enabled`, `--description`, `--enable-ldap`, `--kms-config`, `--labels`, `--mode`, `--network`, `--qos-type`, `--replica-zone`, `--scale-type`, `--service-level`, `--total-iops`, `--total-throughput`, `--type` | `--config-file` |
| `storage-pools delete` | Partial | `--location` | `--async` |  |
| `storage-pools describe` | Full | `--location` |  |  |
| `storage-pools list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `storage-pools list-backup-configs` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `storage-pools restore-volume` | Partial | `--backup`, `--file-list`, `--location`, `--restore-destination-path`, `--volume-uuid` | `--async`, `--backup_vault` |  |
| `storage-pools switch` | Partial | `--location` | `--async` |  |
| `storage-pools update` | Partial | `--location`, `--zone` | `--active-directory`, `--allow-auto-tiering`, `--async`, `--capacity`, `--clear-labels`, `--description`, `--qos-type`, `--remove-labels`, `--replica-zone`, `--total-iops`, `--total-throughput`, `--update-labels` | `--config-file`, `--update-mask` |
| `storage-pools update-backup-config` | Partial | `--location`, `--volume-uuid` | `--async`, `--backup-config` | `--backup-policies`, `--backup-vault`, `--enable-scheduled-backups`, `--update-mask` |
| `volumes create` | Partial | `--location` | `--async`, `--backup-config`, `--backup_vault`, `--block-devices`, `--cache-parameters`, `--cache-pre-populate`, `--capacity`, `--description`, `--enable-kerberos`, `--export-policy`, `--hybrid-replication-parameters`, `--labels`, `--large-capacity`, `--large-capacity-config`, `--multiple-endpoints`, `--protocols`, `--restricted-actions`, `--security-style`, `--share-name`, `--smb-settings`, `--snap-reserve`, `--snapshot-daily`, `--snapshot-directory`, `--snapshot-hourly`, `--snapshot-monthly`, `--snapshot-weekly`, `--source-backup`, `--source-snapshot`, `--storage-pool`, `--throughput-mibps`, `--tiering-policy`, `--unix-permissions` | `--config-file` |
| `volumes delete` | Partial | `--force`, `--location` | `--async` |  |
| `volumes describe` | Full | `--location` |  |  |
| `volumes get-split-status` | Full | `--location` |  |  |
| `volumes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `volumes replications create` | Partial | `--location`, `--volume` | `--async`, `--cluster-location`, `--description`, `--destination-volume-parameters`, `--labels`, `--replication-schedule` | `--config-file` |
| `volumes replications delete` | Partial | `--location`, `--volume` | `--async` |  |
| `volumes replications describe` | Full | `--location`, `--volume` |  |  |
| `volumes replications list` | Partial | `--filter`, `--location`, `--page-size`, `--volume` | `--limit`, `--sort-by`, `--uri` |  |
| `volumes replications resume` | Partial | `--location`, `--volume` | `--async` |  |
| `volumes replications stop` | Partial | `--location`, `--volume` | `--async`, `--force` |  |
| `volumes replications sync` | Partial | `--location`, `--volume` | `--async` |  |
| `volumes replications update` | Partial | `--location`, `--volume` | `--async`, `--clear-labels`, `--cluster-location`, `--description`, `--remove-labels`, `--replication-schedule`, `--update-labels` | `--config-file`, `--update-mask` |
| `volumes revert` | Partial | `--location`, `--snapshot` | `--async` |  |
| `volumes snapshots create` | Partial | `--location`, `--volume` | `--async`, `--description`, `--labels` | `--config-file` |
| `volumes snapshots delete` | Partial | `--location`, `--volume` | `--async` |  |
| `volumes snapshots describe` | Full | `--location`, `--volume` |  |  |
| `volumes snapshots list` | Partial | `--filter`, `--location`, `--page-size`, `--volume` | `--limit`, `--sort-by`, `--uri` |  |
| `volumes snapshots update` | Partial | `--location`, `--volume` | `--async`, `--clear-labels`, `--description`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `volumes start-split` | Partial | `--location` | `--async` |  |
| `volumes update` | Partial | `--location` | `--async`, `--backup-config`, `--backup_vault`, `--block-devices`, `--cache-parameters`, `--cache-pre-populate`, `--capacity`, `--clear-labels`, `--description`, `--enable-kerberos`, `--export-policy`, `--protocols`, `--remove-labels`, `--restricted-actions`, `--security-style`, `--share-name`, `--smb-settings`, `--snap-reserve`, `--snapshot-daily`, `--snapshot-directory`, `--snapshot-hourly`, `--snapshot-monthly`, `--snapshot-weekly`, `--source-backup`, `--source-snapshot`, `--storage-pool`, `--throughput-mibps`, `--tiering-policy`, `--unix-permissions`, `--update-labels` | `--config-file`, `--update-mask` |

**Missing:** `storage-pools execute`, `storage-pools validate-directory-service`, `volumes establish-peering`, `volumes quota-rules create`, `volumes quota-rules delete`, `volumes quota-rules describe`, `volumes quota-rules list`, `volumes quota-rules update`, `volumes replications establish-peering`, `volumes replications reverse`, `volumes restore-backup-files`

### gcloud network-connectivity

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `hubs accept-spoke` | Full | `--async`, `--spoke` |  | `--request-id` |
| `hubs create` | Partial | `--async` | `--description`, `--export-psc`, `--export-psc-global-google-apis`, `--export-psc-published-services-and-regional-google-apis`, `--labels`, `--policy-mode`, `--preset-topology` | `--config-file`, `--request-id` |
| `hubs delete` | Full | `--async` |  | `--request-id` |
| `hubs describe` | Full |  |  |  |
| `hubs list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `hubs list-spokes` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--spoke-locations`, `--view` |  |
| `hubs reject-spoke` | Full | `--async`, `--details`, `--spoke` |  | `--request-id` |
| `hubs update` | Partial | `--async` | `--clear-labels`, `--description`, `--export-psc`, `--export-psc-global-google-apis`, `--export-psc-published-services-and-regional-google-apis`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `internal-ranges create` | Partial | `--async` | `--allocation-strategy`, `--description`, `--exclude-cidr-ranges`, `--first-available-ranges-lookup-size`, `--immutable`, `--ip-cidr-range`, `--labels`, `--migration-source`, `--migration-target`, `--network`, `--overlaps`, `--peering`, `--prefix-length`, `--purpose`, `--region`, `--target-cidr-range`, `--usage` | `--config-file`, `--location`, `--request-id` |
| `internal-ranges delete` | Partial | `--async` | `--region` | `--location`, `--request-id` |
| `internal-ranges describe` | Partial |  | `--region` | `--location` |
| `internal-ranges list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `internal-ranges update` | Partial | `--async` | `--clear-labels`, `--clear-overlaps`, `--description`, `--ip-cidr-range`, `--labels`, `--overlaps`, `--prefix-length`, `--region` | `--config-file`, `--location`, `--request-id`, `--update-mask` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `multicloud-data-transfer-configs create` | Partial | `--async`, `--location`, `--request-id` | `--description`, `--etag`, `--labels`, `--services` | `--config-file` |
| `multicloud-data-transfer-configs delete` | Partial | `--async`, `--location`, `--request-id` | `--etag` |  |
| `multicloud-data-transfer-configs describe` | Full | `--location` |  |  |
| `multicloud-data-transfer-configs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--return-partial-success`, `--sort-by`, `--uri` |  |
| `multicloud-data-transfer-configs update` | Partial | `--async`, `--location`, `--request-id` | `--clear-labels`, `--clear-services`, `--description`, `--etag`, `--labels`, `--remove-labels`, `--remove-services`, `--services`, `--update-labels`, `--update-services` | `--config-file`, `--update-mask` |
| `multicloud-data-transfer-supported-services describe` | Full | `--location` |  |  |
| `multicloud-data-transfer-supported-services list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations describe` | Partial |  | `--region` | `--location` |
| `operations list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `policy-based-routes create` | Partial | `--async` | `--description`, `--destination-range`, `--interconnect-attachment-region`, `--ip-protocol`, `--labels`, `--network`, `--next-hop-ilb-ip`, `--next-hop-other-routes`, `--priority`, `--protocol-version`, `--source-range`, `--tags` | `--config-file`, `--request-id` |
| `policy-based-routes delete` | Full | `--async` |  | `--request-id` |
| `policy-based-routes describe` | Full |  |  |  |
| `policy-based-routes list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `regional-endpoints create` | Partial | `--async` | `--address`, `--description`, `--enable-global-access`, `--labels`, `--network`, `--region`, `--subnetwork`, `--target-google-api` | `--config-file`, `--location`, `--request-id` |
| `regional-endpoints delete` | Partial | `--async` | `--region` | `--location`, `--request-id` |
| `regional-endpoints describe` | Partial |  | `--region` | `--location` |
| `regional-endpoints list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `service-connection-policies create` | Partial | `--async` | `--allowed-google-producers-resource-hierarchy-level`, `--description`, `--labels`, `--network`, `--producer-instance-location`, `--psc-connection-limit`, `--region`, `--service-class`, `--subnets` | `--config-file`, `--location`, `--request-id` |
| `service-connection-policies delete` | Partial | `--async` | `--region` | `--location`, `--request-id` |
| `service-connection-policies describe` | Partial |  | `--region` | `--location` |
| `service-connection-policies list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `service-connection-policies update` | Partial | `--async` | `--allowed-google-producers-resource-hierarchy-level`, `--description`, `--labels`, `--producer-instance-location`, `--psc-connection-limit`, `--region`, `--subnets` | `--config-file`, `--location`, `--request-id`, `--update-mask` |
| `spokes delete` | Partial | `--async` | `--global`, `--region` | `--location`, `--request-id` |
| `spokes describe` | Partial |  | `--global`, `--region` | `--location` |
| `spokes list` | Partial | `--filter` | `--global`, `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `transports create` | Partial | `--async` | `--activation-key`, `--advertised-routes`, `--auto-accept`, `--bandwidth`, `--description`, `--hub`, `--labels`, `--network`, `--psc-routing-enabled`, `--region`, `--remote-account-id`, `--remote-profile`, `--stack-type` | `--config-file`, `--location`, `--request-id` |
| `transports delete` | Partial | `--async` | `--region` | `--location`, `--request-id` |
| `transports describe` | Partial |  | `--region` | `--location` |
| `transports list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by`, `--uri` | `--location` |
| `transports update` | Partial | `--async` | `--advertised-routes`, `--bandwidth`, `--clear-labels`, `--description`, `--region`, `--remove-labels`, `--stack-type`, `--update-labels` | `--config-file`, `--location`, `--request-id`, `--update-mask` |

**Missing:** `hubs accept-spoke-update`, `hubs add-iam-policy-binding`, `hubs get-iam-policy`, `hubs groups add-iam-policy-binding`, `hubs groups describe`, `hubs groups get-iam-policy`, `hubs groups list`, `hubs groups remove-iam-policy-binding`, `hubs groups set-iam-policy`, `hubs groups update`, `hubs query-status`, `hubs reject-spoke-update`, `hubs remove-iam-policy-binding`, `hubs route-tables describe`, `hubs route-tables list`, `hubs route-tables routes describe`, `hubs route-tables routes list`, `hubs set-iam-policy`, `multicloud-data-transfer-configs destinations create`, `multicloud-data-transfer-configs destinations delete`, `multicloud-data-transfer-configs destinations describe`, `multicloud-data-transfer-configs destinations list`, `multicloud-data-transfer-configs destinations update`, `spokes gateways advertised-routes create`, `spokes gateways advertised-routes delete`, `spokes gateways advertised-routes describe`, `spokes gateways advertised-routes list`, `spokes gateways create`, `spokes gateways update`, `spokes linked-interconnect-attachments create`, `spokes linked-interconnect-attachments update`, `spokes linked-producer-vpc-network create`, `spokes linked-producer-vpc-network update`, `spokes linked-router-appliances create`, `spokes linked-router-appliances update`, `spokes linked-vpc-network create`, `spokes linked-vpc-network update`, `spokes linked-vpn-tunnels create`, `spokes linked-vpn-tunnels update`, `transports remote-profiles describe`, `transports remote-profiles list`

### gcloud network-management

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `connectivity-tests create` | Partial | `--description`, `--destination-cloud-run-revision`, `--destination-ip-address`, `--destination-network`, `--destination-port`, `--destination-project`, `--labels`, `--protocol`, `--source-datastream-private-connection`, `--source-ip-address`, `--source-network`, `--source-project` | `--async`, `--bypass-firewall-checks`, `--destination-cloud-sql-instance`, `--destination-forwarding-rule`, `--destination-fqdn`, `--destination-gke-master-cluster`, `--destination-gke-pod`, `--destination-instance`, `--destination-redis-cluster`, `--destination-redis-instance`, `--other-projects`, `--round-trip`, `--source-app-engine-version`, `--source-cloud-function`, `--source-cloud-run-job`, `--source-cloud-run-revision`, `--source-cloud-sql-instance`, `--source-dms-private-connection`, `--source-gke-master-cluster`, `--source-gke-pod`, `--source-instance`, `--source-network-type` | `--config-from-file`, `--location` |
| `connectivity-tests delete` | Partial |  | `--async` | `--location` |
| `connectivity-tests describe` | Full |  |  | `--location` |
| `connectivity-tests list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by` | `--location`, `--order-by` |
| `connectivity-tests rerun` | Partial |  | `--async` | `--location` |
| `connectivity-tests update` | Partial | `--clear-destination-cloud-run-revision`, `--clear-source-datastream-private-connection`, `--description`, `--destination-cloud-run-revision`, `--labels`, `--source-datastream-private-connection` | `--async`, `--bypass-firewall-checks`, `--clear-destination-cloud-sql-instance`, `--clear-destination-forwarding-rule`, `--clear-destination-gke-master-cluster`, `--clear-destination-gke-pod`, `--clear-destination-instance`, `--clear-destination-ip-address`, `--clear-destination-redis-cluster`, `--clear-destination-redis-instance`, `--clear-source-app-engine-version`, `--clear-source-cloud-function`, `--clear-source-cloud-run-job`, `--clear-source-cloud-run-revision`, `--clear-source-cloud-sql-instance`, `--clear-source-dms-private-connection`, `--clear-source-gke-master-cluster`, `--clear-source-gke-pod`, `--clear-source-instance`, `--clear-source-ip-address`, `--destination-cloud-sql-instance`, `--destination-forwarding-rule`, `--destination-fqdn`, `--destination-gke-master-cluster`, `--destination-gke-pod`, `--destination-instance`, `--destination-ip-address`, `--destination-network`, `--destination-port`, `--destination-project`, `--destination-redis-cluster`, `--destination-redis-instance`, `--other-projects`, `--protocol`, `--round-trip`, `--source-app-engine-version`, `--source-cloud-function`, `--source-cloud-run-job`, `--source-cloud-run-revision`, `--source-cloud-sql-instance`, `--source-dms-private-connection`, `--source-gke-master-cluster`, `--source-gke-pod`, `--source-instance`, `--source-ip-address`, `--source-network`, `--source-network-type`, `--source-project` | `--config-from-file`, `--location` |
| `network-monitoring-providers create` | Partial | `--location` | `--async`, `--provider-type` | `--config-file` |
| `network-monitoring-providers delete` | Partial | `--location` | `--async`, `--force` |  |
| `network-monitoring-providers describe` | Full | `--location` |  |  |
| `network-monitoring-providers generate-monitoring-point-config` | Full | `--location` |  | `--config-file` |
| `network-monitoring-providers generate-provider-access-token` | Partial | `--location` | `--gcp-access-token` | `--config-file` |
| `network-monitoring-providers list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations describe` | Full |  |  | `--location` |
| `operations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by` | `--location` |
| `vpc-flow-logs-configs create` | Partial | `--aggregation-interval`, `--connection-logging`, `--description`, `--filter-expr`, `--flow-sampling`, `--interconnect-attachment`, `--labels`, `--location`, `--metadata`, `--network`, `--state`, `--subnet`, `--vpn-tunnel` | `--async`, `--cross-project-metadata`, `--metadata-fields`, `--organization` | `--config-from-file` |
| `vpc-flow-logs-configs delete` | Partial | `--location` | `--async`, `--organization` |  |
| `vpc-flow-logs-configs describe` | Partial | `--location` | `--organization` |  |
| `vpc-flow-logs-configs list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--organization`, `--sort-by`, `--uri` | `--order-by` |
| `vpc-flow-logs-configs update` | Partial | `--aggregation-interval`, `--connection-logging`, `--description`, `--filter-expr`, `--flow-sampling`, `--labels`, `--location`, `--metadata`, `--state` | `--add-metadata-fields`, `--async`, `--clear-labels`, `--clear-metadata-fields`, `--cross-project-metadata`, `--interconnect-attachment`, `--metadata-fields`, `--network`, `--organization`, `--remove-labels`, `--remove-metadata-fields`, `--subnet`, `--update-labels`, `--vpn-tunnel` | `--config-from-file` |

**Missing:** `network-monitoring-providers monitoring-points describe`, `network-monitoring-providers monitoring-points download-install-script`, `network-monitoring-providers monitoring-points download-recreate-install-script`, `network-monitoring-providers monitoring-points download-server-connect-config`, `network-monitoring-providers monitoring-points list`, `network-monitoring-providers network-paths describe`, `network-monitoring-providers network-paths list`, `network-monitoring-providers web-paths describe`, `network-monitoring-providers web-paths list`, `vpc-flow-logs-configs query-org-vpc-flow-logs-configs`, `vpc-flow-logs-configs show-effective-flow-logs-configs`

### gcloud network-security

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `address-groups add-items` | Full | `--async`, `--items`, `--location` |  |  |
| `address-groups clone-items` | Partial | `--async`, `--location` | `--source` | `--source-address-group` |
| `address-groups create` | Partial | `--async`, `--location` | `--capacity`, `--description`, `--items`, `--labels`, `--purpose`, `--type` | `--config-file`, `--request-id` |
| `address-groups delete` | Full | `--async`, `--location` |  | `--request-id` |
| `address-groups describe` | Full | `--location` |  |  |
| `address-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `address-groups list-references` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `address-groups remove-items` | Full | `--async`, `--items`, `--location` |  |  |
| `address-groups update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--items`, `--purpose`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `authorization-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `authorization-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `authz-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `authz-policies describe` | Full | `--location` |  |  |
| `authz-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `backend-authentication-configs create` | Partial | `--async`, `--location` | `--client-certificate`, `--description`, `--labels`, `--trust-config`, `--well-known-roots` | `--config-file`, `--request-id` |
| `backend-authentication-configs delete` | Partial | `--async`, `--location` | `--etag` | `--request-id` |
| `backend-authentication-configs describe` | Full | `--location` |  |  |
| `backend-authentication-configs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `client-tls-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `client-tls-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `dns-threat-detectors create` | Partial | `--location` | `--excluded-networks`, `--labels`, `--provider` | `--config-file` |
| `dns-threat-detectors delete` | Full | `--location` |  |  |
| `dns-threat-detectors describe` | Full | `--location` |  |  |
| `dns-threat-detectors list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `dns-threat-detectors update` | Partial | `--location` | `--add-excluded-networks`, `--clear-excluded-networks`, `--clear-labels`, `--excluded-networks`, `--labels`, `--provider`, `--remove-excluded-networks`, `--remove-labels`, `--update-labels` | `--config-file`, `--update-mask` |
| `firewall-endpoint-associations create` | Partial | `--async`, `--location`, `--zone` | `--endpoint`, `--endpoint-zone`, `--labels`, `--max-wait`, `--network`, `--organization`, `--tls-inspection-policy`, `--tls-inspection-policy-project`, `--tls-inspection-policy-region` | `--config-file`, `--request-id` |
| `firewall-endpoint-associations delete` | Partial | `--async`, `--location`, `--zone` | `--max-wait` | `--request-id` |
| `firewall-endpoint-associations describe` | Full | `--location`, `--zone` |  |  |
| `firewall-endpoint-associations list` | Partial | `--filter`, `--location`, `--zone` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `firewall-endpoint-associations update` | Partial | `--async`, `--location`, `--zone` | `--clear-labels`, `--disabled`, `--max-wait`, `--no-tls-inspection-policy`, `--remove-labels`, `--tls-inspection-policy`, `--tls-inspection-policy-project`, `--tls-inspection-policy-region`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `firewall-endpoints create` | Partial | `--async`, `--location`, `--organization`, `--zone` | `--block-partial-http`, `--content-cloud-region`, `--description`, `--enable-jumbo-frames`, `--enable-wildfire`, `--enable-wildfire-analysis-logging`, `--labels`, `--max-wait`, `--wildfire-analysis-action`, `--wildfire-analysis-timeout`, `--wildfire-lookup-action`, `--wildfire-lookup-timeout`, `--wildfire-region` | `--config-file`, `--request-id` |
| `firewall-endpoints delete` | Partial | `--async`, `--location`, `--organization`, `--zone` | `--max-wait` | `--request-id` |
| `firewall-endpoints describe` | Full | `--location`, `--organization`, `--zone` |  |  |
| `firewall-endpoints list` | Partial | `--filter`, `--location`, `--organization`, `--zone` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `firewall-endpoints update` | Partial | `--async`, `--location`, `--organization`, `--zone` | `--block-partial-http`, `--clear-labels`, `--content-cloud-region`, `--description`, `--enable-wildfire`, `--enable-wildfire-analysis-logging`, `--max-wait`, `--remove-labels`, `--update-billing-project`, `--update-labels`, `--wildfire-analysis-action`, `--wildfire-analysis-timeout`, `--wildfire-lookup-action`, `--wildfire-lookup-timeout`, `--wildfire-region` | `--config-file`, `--request-id`, `--update-mask` |
| `gateway-security-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `gateway-security-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `gateway-security-policies rules delete` | Partial | `--async`, `--location` | `--gateway-security-policy` | `--policy`, `--request-id` |
| `gateway-security-policies rules list` | Partial | `--filter`, `--location` | `--gateway-security-policy`, `--limit`, `--page-size`, `--sort-by`, `--uri` | `--policy` |
| `intercept-deployment-groups create` | Partial | `--async`, `--location` | `--description`, `--labels`, `--max-wait`, `--network` | `--config-file`, `--request-id` |
| `intercept-deployment-groups delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `intercept-deployment-groups describe` | Full | `--location` |  |  |
| `intercept-deployment-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `intercept-deployment-groups update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `intercept-deployments create` | Partial | `--async`, `--location` | `--description`, `--forwarding-rule`, `--forwarding-rule-location`, `--intercept-deployment-group`, `--intercept-deployment-group-location`, `--labels`, `--max-wait` | `--config-file`, `--request-id` |
| `intercept-deployments delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `intercept-deployments describe` | Full | `--location` |  |  |
| `intercept-deployments list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `intercept-deployments update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `intercept-endpoint-group-associations create` | Partial | `--async`, `--location` | `--intercept-endpoint-group`, `--intercept-endpoint-group-location`, `--labels`, `--max-wait`, `--network` | `--config-file`, `--request-id` |
| `intercept-endpoint-group-associations delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `intercept-endpoint-group-associations describe` | Full | `--location` |  |  |
| `intercept-endpoint-group-associations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `intercept-endpoint-group-associations update` | Partial | `--async`, `--location` | `--clear-labels`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `intercept-endpoint-groups create` | Partial | `--async`, `--location` | `--description`, `--intercept-deployment-group`, `--intercept-deployment-group-location`, `--intercept-deployment-group-project`, `--labels`, `--max-wait` | `--config-file`, `--request-id` |
| `intercept-endpoint-groups delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `intercept-endpoint-groups describe` | Full | `--location` |  |  |
| `intercept-endpoint-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `intercept-endpoint-groups update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `mirroring-deployment-groups create` | Partial | `--async`, `--location` | `--description`, `--labels`, `--max-wait`, `--network` | `--config-file`, `--request-id` |
| `mirroring-deployment-groups delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `mirroring-deployment-groups describe` | Full | `--location` |  |  |
| `mirroring-deployment-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `mirroring-deployment-groups update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `mirroring-deployments create` | Partial | `--async`, `--location` | `--description`, `--forwarding-rule`, `--forwarding-rule-location`, `--labels`, `--max-wait`, `--mirroring-deployment-group`, `--mirroring-deployment-group-location` | `--config-file`, `--request-id` |
| `mirroring-deployments delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `mirroring-deployments describe` | Full | `--location` |  |  |
| `mirroring-deployments list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `mirroring-deployments update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `mirroring-endpoint-group-associations create` | Partial | `--async`, `--location` | `--labels`, `--max-wait`, `--mirroring-endpoint-group`, `--mirroring-endpoint-group-location`, `--network` | `--config-file`, `--request-id` |
| `mirroring-endpoint-group-associations delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `mirroring-endpoint-group-associations describe` | Full | `--location` |  |  |
| `mirroring-endpoint-group-associations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `mirroring-endpoint-group-associations update` | Partial | `--async`, `--location` | `--clear-labels`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `mirroring-endpoint-groups create` | Partial | `--async`, `--location` | `--description`, `--labels`, `--max-wait`, `--mirroring-deployment-group`, `--mirroring-deployment-group-location`, `--mirroring-deployment-group-project` | `--config-file`, `--request-id` |
| `mirroring-endpoint-groups delete` | Partial | `--async`, `--location` | `--max-wait` | `--request-id` |
| `mirroring-endpoint-groups describe` | Full | `--location` |  |  |
| `mirroring-endpoint-groups list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `mirroring-endpoint-groups update` | Partial | `--async`, `--location` | `--clear-labels`, `--description`, `--max-wait`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `operations cancel` | Full | `--location` |  | `--organization` |
| `operations describe` | Full | `--location` |  | `--organization` |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--organization` |
| `org-address-groups add-items` | Full | `--async`, `--items`, `--location`, `--organization` |  |  |
| `org-address-groups clone-items` | Partial | `--async`, `--location`, `--organization` | `--source` | `--source-address-group` |
| `org-address-groups create` | Partial | `--async`, `--location`, `--organization` | `--capacity`, `--description`, `--items`, `--labels`, `--purpose`, `--type` | `--config-file`, `--request-id` |
| `org-address-groups delete` | Full | `--async`, `--location`, `--organization` |  | `--request-id` |
| `org-address-groups describe` | Full | `--location`, `--organization` |  |  |
| `org-address-groups list` | Partial | `--filter`, `--location`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `org-address-groups list-references` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `org-address-groups remove-items` | Full | `--async`, `--items`, `--location`, `--organization` |  |  |
| `org-address-groups update` | Partial | `--async`, `--location`, `--organization` | `--clear-labels`, `--description`, `--items`, `--purpose`, `--remove-labels`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `secure-access-connect attachments create` | Partial | `--async`, `--location` | `--gateway`, `--realm` | `--config-file`, `--request-id` |
| `secure-access-connect attachments delete` | Full | `--async`, `--location` |  | `--request-id` |
| `secure-access-connect attachments describe` | Full | `--location` |  |  |
| `secure-access-connect attachments list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `secure-access-connect realms create` | Partial | `--async`, `--location` | `--security-service` | `--config-file`, `--request-id` |
| `secure-access-connect realms delete` | Full | `--async`, `--location` |  | `--request-id` |
| `secure-access-connect realms describe` | Full | `--location` |  |  |
| `secure-access-connect realms list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `security-profile-groups create` | Partial | `--async`, `--location`, `--organization` | `--custom-intercept-profile`, `--custom-intercept-profile-location`, `--custom-intercept-profile-organization`, `--custom-intercept-profile-project`, `--custom-mirroring-profile`, `--custom-mirroring-profile-location`, `--custom-mirroring-profile-organization`, `--custom-mirroring-profile-project`, `--description`, `--labels`, `--threat-prevention-profile`, `--threat-prevention-profile-location`, `--threat-prevention-profile-organization`, `--threat-prevention-profile-project`, `--url-filtering-profile`, `--url-filtering-profile-location`, `--url-filtering-profile-organization`, `--url-filtering-profile-project`, `--wildfire-analysis-profile`, `--wildfire-analysis-profile-location`, `--wildfire-analysis-profile-organization`, `--wildfire-analysis-profile-project` | `--config-file`, `--request-id` |
| `security-profile-groups delete` | Full | `--async`, `--location`, `--organization` |  | `--request-id` |
| `security-profile-groups describe` | Full | `--location`, `--organization` |  |  |
| `security-profile-groups list` | Partial | `--filter`, `--location`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `security-profile-groups update` | Partial | `--async`, `--location`, `--organization` | `--clear-labels`, `--clear-threat-prevention-profile`, `--clear-url-filtering-profile`, `--clear-wildfire-analysis-profile`, `--description`, `--remove-labels`, `--threat-prevention-profile`, `--threat-prevention-profile-location`, `--threat-prevention-profile-organization`, `--threat-prevention-profile-project`, `--update-labels`, `--url-filtering-profile`, `--url-filtering-profile-location`, `--url-filtering-profile-organization`, `--url-filtering-profile-project`, `--wildfire-analysis-profile`, `--wildfire-analysis-profile-location`, `--wildfire-analysis-profile-organization`, `--wildfire-analysis-profile-project` | `--config-file`, `--request-id`, `--update-mask` |
| `security-profiles delete` | Full | `--async`, `--location`, `--organization` |  | `--request-id` |
| `security-profiles describe` | Full | `--location`, `--organization` |  |  |
| `security-profiles list` | Partial | `--filter`, `--location`, `--organization` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `server-tls-policies create` | Partial | `--async`, `--location` | `--allow-open`, `--client-validation-ca-grpc-endpoint`, `--client-validation-ca-plugin-instance`, `--client-validation-mode`, `--client-validation-relaxations`, `--client-validation-trust-config`, `--description`, `--labels`, `--server-certificate-grpc-endpoint`, `--server-certificate-plugin-instance` | `--config-file`, `--request-id` |
| `server-tls-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `server-tls-policies describe` | Full | `--location` |  |  |
| `server-tls-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `server-tls-policies update` | Partial | `--async`, `--location` | `--allow-open`, `--clear-client-validation-relaxations`, `--clear-labels`, `--client-validation-ca-grpc-endpoint`, `--client-validation-ca-plugin-instance`, `--client-validation-mode`, `--client-validation-relaxations`, `--description`, `--remove-labels`, `--server-certificate-grpc-endpoint`, `--server-certificate-plugin-instance`, `--update-labels` | `--config-file`, `--request-id`, `--update-mask` |
| `tls-inspection-policies delete` | Full | `--async`, `--location` |  | `--request-id` |
| `tls-inspection-policies list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `url-lists delete` | Full | `--async`, `--location` |  | `--request-id` |
| `url-lists list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

**Missing:** `authorization-policies export`, `authorization-policies import`, `authz-policies import`, `backend-authentication-configs export`, `backend-authentication-configs import`, `client-tls-policies export`, `client-tls-policies import`, `firewall-endpoints wildfire-verdict-change-requests create`, `firewall-endpoints wildfire-verdict-change-requests get`, `firewall-endpoints wildfire-verdict-change-requests list`, `gateway-security-policies export`, `gateway-security-policies import`, `gateway-security-policies rules export`, `gateway-security-policies rules import`, `mirroring-endpoints`, `operations wait`, `security-profiles custom-intercept create`, `security-profiles custom-intercept delete`, `security-profiles custom-intercept describe`, `security-profiles custom-intercept list`, `security-profiles custom-intercept update`, `security-profiles custom-mirroring create`, `security-profiles custom-mirroring delete`, `security-profiles custom-mirroring describe`, `security-profiles custom-mirroring list`, `security-profiles custom-mirroring update`, `security-profiles export`, `security-profiles import`, `security-profiles threat-prevention add-override`, `security-profiles threat-prevention create`, `security-profiles threat-prevention delete`, `security-profiles threat-prevention delete-override`, `security-profiles threat-prevention describe`, `security-profiles threat-prevention list`, `security-profiles threat-prevention list-overrides`, `security-profiles threat-prevention update-override`, `security-profiles url-filtering create`, `security-profiles url-filtering delete`, `security-profiles url-filtering describe`, `security-profiles url-filtering list`, `security-profiles wildfire-analysis add-inline-cloud-analysis-rule`, `security-profiles wildfire-analysis add-inline-ml-exception`, `security-profiles wildfire-analysis add-override`, `security-profiles wildfire-analysis add-submission-rule`, `security-profiles wildfire-analysis create`, `security-profiles wildfire-analysis delete`, `security-profiles wildfire-analysis delete-inline-cloud-analysis-rule`, `security-profiles wildfire-analysis delete-inline-ml-exception`, `security-profiles wildfire-analysis delete-override`, `security-profiles wildfire-analysis delete-submission-rule`, `security-profiles wildfire-analysis describe`, `security-profiles wildfire-analysis list`, `security-profiles wildfire-analysis update`, `security-profiles wildfire-analysis update-override`, `server-tls-policies export`, `server-tls-policies import`, `tls-inspection-policies export`, `tls-inspection-policies import`, `ull-mirroring-collectors rules`, `ull-mirroring-engines list-networks`, `url-lists export`, `url-lists import`

### gcloud network-services

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `agent-gateways delete` | Partial | `--location` | `--async` |  |
| `agent-gateways describe` | Full | `--location` |  |  |
| `agent-gateways export` | Full | `--destination`, `--location` |  |  |
| `agent-gateways import` | Partial | `--location`, `--source` | `--async` |  |
| `agent-gateways list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `endpoint-policies delete` | Partial | `--location` | `--async` |  |
| `endpoint-policies describe` | Full | `--location` |  |  |
| `endpoint-policies export` | Full | `--destination`, `--location` |  |  |
| `endpoint-policies import` | Partial | `--location`, `--source` | `--async` |  |
| `endpoint-policies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `gateways delete` | Partial | `--location` | `--async` |  |
| `gateways describe` | Full | `--location` |  |  |
| `gateways export` | Full | `--destination`, `--location` |  |  |
| `gateways import` | Partial | `--location`, `--source` | `--async` |  |
| `gateways list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `grpc-routes delete` | Partial | `--location` | `--async` |  |
| `grpc-routes describe` | Full | `--location` |  |  |
| `grpc-routes export` | Full | `--destination`, `--location` |  |  |
| `grpc-routes import` | Partial | `--location`, `--source` | `--async` |  |
| `grpc-routes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `http-routes delete` | Partial | `--location` | `--async` |  |
| `http-routes describe` | Full | `--location` |  |  |
| `http-routes export` | Full | `--destination`, `--location` |  |  |
| `http-routes import` | Partial | `--location`, `--source` | `--async` |  |
| `http-routes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `meshes delete` | Partial | `--location` | `--async` |  |
| `meshes describe` | Full | `--location` |  |  |
| `meshes export` | Full | `--destination`, `--location` |  |  |
| `meshes import` | Partial | `--location`, `--source` | `--async` |  |
| `meshes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `multicast-consumer-associations delete` | Partial | `--location` | `--async` |  |
| `multicast-consumer-associations describe` | Full | `--location` |  |  |
| `multicast-consumer-associations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `multicast-group-consumer-activations delete` | Partial | `--location` | `--async` |  |
| `multicast-group-consumer-activations describe` | Full | `--location` |  |  |
| `multicast-group-consumer-activations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  | `--timeout` |
| `route-views describe` | Partial | `--gateway`, `--location`, `--mesh` | `--route-view` |  |
| `route-views list` | Partial | `--gateway`, `--location`, `--mesh`, `--page-size` | `--limit` |  |
| `service-bindings create` | Partial | `--location` | `--async`, `--description` | `--config-file` |
| `service-bindings delete` | Partial | `--location` | `--async` |  |
| `service-bindings describe` | Full | `--location` |  |  |
| `service-bindings export` | Full | `--destination`, `--location` |  |  |
| `service-bindings import` | Partial | `--location`, `--source` | `--async` |  |
| `service-bindings list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `service-bindings update` | Partial | `--location` | `--async`, `--description` | `--config-file`, `--update-mask` |
| `service-lb-policies create` | Partial | `--location` | `--async`, `--auto-capacity-drain`, `--description`, `--failover-health-threshold`, `--isolation-config-granularity`, `--isolation-config-mode`, `--load-balancing-algorithm` | `--config-file` |
| `service-lb-policies delete` | Partial | `--location` | `--async` |  |
| `service-lb-policies describe` | Full | `--location` |  |  |
| `service-lb-policies export` | Full | `--destination`, `--location` |  |  |
| `service-lb-policies import` | Partial | `--location`, `--source` | `--async` |  |
| `service-lb-policies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `service-lb-policies update` | Partial | `--location` | `--async`, `--auto-capacity-drain`, `--description`, `--failover-health-threshold`, `--isolation-config-granularity`, `--isolation-config-mode`, `--load-balancing-algorithm` | `--config-file`, `--update-mask` |
| `tcp-routes delete` | Partial | `--location` | `--async` |  |
| `tcp-routes describe` | Full | `--location` |  |  |
| `tcp-routes export` | Full | `--destination`, `--location` |  |  |
| `tcp-routes import` | Partial | `--location`, `--source` | `--async` |  |
| `tcp-routes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `tls-routes delete` | Partial | `--location` | `--async` |  |
| `tls-routes describe` | Full | `--location` |  |  |
| `tls-routes export` | Full | `--destination`, `--location` |  |  |
| `tls-routes import` | Partial | `--location`, `--source` | `--async` |  |
| `tls-routes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Stub:** `multicast-domain-activations describe`, `multicast-domain-activations list`, `multicast-domain-groups describe`, `multicast-domain-groups list`, `multicast-domains create`, `multicast-domains delete`, `multicast-domains describe`, `multicast-domains list`, `multicast-domains update`, `multicast-group-producer-activations create`, `multicast-group-producer-activations delete`, `multicast-group-producer-activations describe`, `multicast-group-producer-activations list`, `multicast-group-producer-activations update`, `multicast-group-range-activations create`, `multicast-group-range-activations delete`, `multicast-group-range-activations describe`, `multicast-group-range-activations list`, `multicast-group-range-activations update`, `multicast-group-ranges create`, `multicast-group-ranges delete`, `multicast-group-ranges describe`, `multicast-group-ranges list`, `multicast-group-ranges update`, `multicast-producer-associations create`, `multicast-producer-associations delete`, `multicast-producer-associations describe`, `multicast-producer-associations list`, `multicast-producer-associations update`

**Missing:** `agent-connectivity-templates delete`, `agent-connectivity-templates describe`, `agent-connectivity-templates export`, `agent-connectivity-templates import`, `agent-connectivity-templates list`, `multicast-consumer-associations create`, `multicast-consumer-associations update`, `multicast-domain-activations create`, `multicast-domain-activations delete`, `multicast-domain-activations update`, `multicast-domain-groups create`, `multicast-domain-groups delete`, `multicast-domain-groups update`, `multicast-group-consumer-activations create`, `multicast-group-consumer-activations update`

### gcloud notebooks

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

### gcloud observability

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `buckets create` | Full | `--async`, `--cmek-settings-kms-key`, `--description`, `--display-name`, `--location` |  |  |
| `buckets describe` | Full | `--location` |  |  |
| `buckets list` | Partial | `--filter`, `--location`, `--page-size`, `--show-deleted` | `--limit`, `--sort-by`, `--uri` |  |
| `buckets update` | Full | `--async`, `--clear-cmek-settings`, `--cmek-settings-kms-key`, `--description`, `--display-name`, `--location` |  |  |
| `scopes describe` | Full | `--location` |  |  |
| `scopes update` | Partial | `--location` | `--log-scope`, `--trace-scope` | `--config-file`, `--update-mask` |
| `trace-scopes create` | Partial | `--location` | `--description`, `--resource-names` | `--config-file` |
| `trace-scopes delete` | Full | `--location` |  |  |
| `trace-scopes describe` | Full | `--location` |  |  |
| `trace-scopes list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `trace-scopes update` | Partial | `--location` | `--description`, `--resource-names` | `--config-file`, `--update-mask` |

**Missing:** `buckets datasets describe`, `buckets datasets links create`, `buckets datasets links delete`, `buckets datasets links describe`, `buckets datasets links list`, `buckets datasets links update`, `buckets datasets list`, `buckets datasets views describe`, `buckets datasets views list`, `settings describe`, `settings update`

### gcloud oracle-database

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `autonomous-database-backups list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `autonomous-database-character-sets list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `autonomous-databases create` | Partial | `--location` | `--admin-password`, `--admin-password-secret-version`, `--async`, `--cidr`, `--database`, `--display-name`, `--encryption-key-kms`, `--encryption-key-provider`, `--key-ring`, `--labels`, `--network`, `--odb-network`, `--odb-subnet`, `--properties-allowlisted-ips`, `--properties-backup-retention-period-days`, `--properties-character-set`, `--properties-compute-count`, `--properties-cpu-core-count`, `--properties-customer-contacts`, `--properties-data-storage-size-gb`, `--properties-data-storage-size-tb`, `--properties-db-edition`, `--properties-db-version`, `--properties-db-workload`, `--properties-is-auto-scaling-enabled`, `--properties-is-storage-auto-scaling-enabled`, `--properties-license-type`, `--properties-local-adg-auto-failover-max-data-loss-limit-duration`, `--properties-local-data-guard-enabled`, `--properties-maintenance-schedule-type`, `--properties-mtls-connection-required`, `--properties-n-character-set`, `--properties-private-endpoint-ip`, `--properties-private-endpoint-label`, `--properties-refreshable-clone`, `--properties-secret-id`, `--properties-vault-id`, `--request-id`, `--secret`, `--source-config-auto-refresh-frequency-seconds`, `--source-config-auto-refresh-point-lag-seconds`, `--source-config-auto-refresh-start-time`, `--source-config-automatic-backups-replication-enabled`, `--source-config-autonomous-database`, `--source-config-autonomous-database-backup`, `--source-config-backup-time`, `--source-config-clone-type`, `--source-config-refreshable-mode`, `--source-config-type`, `--source-config-use-latest-available-backup` | `--config-file` |
| `autonomous-databases delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `autonomous-databases describe` | Full | `--location` |  |  |
| `autonomous-databases failover` | Partial | `--location` | `--async`, `--peer-autonomous-database` |  |
| `autonomous-databases generate-wallet` | Partial | `--location` | `--is-regional`, `--password`, `--type` | `--config-file` |
| `autonomous-databases list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `autonomous-databases restart` | Partial | `--location` | `--async` |  |
| `autonomous-databases restore` | Partial | `--location` | `--async`, `--restore-time` | `--config-file` |
| `autonomous-databases start` | Partial | `--location` | `--async` |  |
| `autonomous-databases stop` | Partial | `--location` | `--async` |  |
| `autonomous-databases switchover` | Partial | `--location` | `--async`, `--peer-autonomous-database` | `--config-file` |
| `autonomous-databases update` | Partial | `--location` | `--async`, `--clear-encryption-key-kms`, `--clear-labels`, `--clear-properties`, `--encryption-key-kms`, `--encryption-key-provider`, `--key-ring`, `--labels`, `--properties-local-adg-auto-failover-max-data-loss-limit-duration`, `--properties-local-data-guard-enabled`, `--properties-refreshable-clone`, `--remove-labels`, `--request-id`, `--update-labels` | `--config-file`, `--update-mask` |
| `autonomous-db-versions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `cloud-exadata-infrastructures create` | Partial | `--location` | `--async`, `--display-name`, `--gcp-oracle-zone`, `--labels`, `--maintenance-window-custom-action-timeout-mins`, `--maintenance-window-days-of-week`, `--maintenance-window-hours-of-day`, `--maintenance-window-is-custom-action-timeout-enabled`, `--maintenance-window-lead-time-week`, `--maintenance-window-months`, `--maintenance-window-patching-mode`, `--maintenance-window-preference`, `--maintenance-window-weeks-of-month`, `--properties-compute-count`, `--properties-customer-contacts`, `--properties-database-server-type`, `--properties-shape`, `--properties-storage-count`, `--properties-storage-server-type`, `--properties-total-storage-size-gb`, `--request-id` | `--config-file` |
| `cloud-exadata-infrastructures delete` | Partial | `--location` | `--async`, `--force`, `--request-id` |  |
| `cloud-exadata-infrastructures describe` | Full | `--location` |  |  |
| `cloud-exadata-infrastructures list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `cloud-exadata-infrastructures update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `cloud-vm-clusters create` | Partial | `--location` | `--async`, `--backup-odb-subnet`, `--backup-subnet-cidr`, `--cidr`, `--diagnostics-data-collection-options-events-enabled`, `--diagnostics-data-collection-options-health-monitoring-enabled`, `--diagnostics-data-collection-options-incident-logs-enabled`, `--display-name`, `--exadata-infrastructure`, `--exascale-db-storage-vault`, `--identity-connector-disabled`, `--labels`, `--network`, `--odb-dns-zone`, `--odb-network`, `--odb-subnet`, `--properties-cluster-name`, `--properties-cpu-core-count`, `--properties-data-storage-size-tb`, `--properties-db-node-storage-size-gb`, `--properties-db-server-ocids`, `--properties-disk-redundancy`, `--properties-gi-version`, `--properties-hostname-prefix`, `--properties-license-type`, `--properties-local-backup-enabled`, `--properties-memory-size-gb`, `--properties-node-count`, `--properties-ocpu-count`, `--properties-scan-listener-port-tcp`, `--properties-scan-listener-port-tcp-ssl`, `--properties-sparse-diskgroup-enabled`, `--properties-ssh-public-keys`, `--properties-system-version`, `--properties-vm-backup-storage-type`, `--properties-vm-file-system-storage-type`, `--request-id`, `--time-zone-id`, `--time-zone-version` | `--config-file` |
| `cloud-vm-clusters delete` | Partial | `--location` | `--async`, `--force`, `--request-id` |  |
| `cloud-vm-clusters describe` | Full | `--location` |  |  |
| `cloud-vm-clusters disable-identity-connector` | Full | `--async`, `--location` |  |  |
| `cloud-vm-clusters enable-identity-connector` | Full | `--async`, `--location` |  |  |
| `cloud-vm-clusters list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `cloud-vm-clusters update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `database-character-sets list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `database-connections create` | Partial | `--async`, `--connection-string`, `--display-name`, `--labels`, `--location`, `--odb-network`, `--password-secret-version`, `--request-id`, `--username`, `--wallet-secret-version` | `--secret` |  |
| `database-connections delete` | Full | `--async`, `--location`, `--request-id` |  |  |
| `database-connections describe` | Full | `--location` |  |  |
| `database-connections execute-sql` | Full | `--location`, `--params`, `--sql-statement` |  |  |
| `database-connections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `database-connections test` | Full | `--location` |  |  |
| `database-connections update` | Partial | `--async`, `--clear-labels`, `--clear-password-secret-version`, `--clear-wallet-secret-version`, `--labels`, `--location`, `--password-secret-version`, `--remove-labels`, `--request-id`, `--update-labels`, `--wallet-secret-version` | `--secret` |  |
| `databases describe` | Full | `--location` |  |  |
| `databases list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `db-system-compute-performances list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `db-system-initial-storage-sizes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `db-system-shapes list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `db-systems create` | Partial | `--location` | `--async`, `--data-collection-options-is-diagnostics-events-enabled`, `--data-collection-options-is-incident-logs-enabled`, `--database-admin-password`, `--database-admin-password-secret-version`, `--database-character-set`, `--database-db-home-name`, `--database-db-name`, `--database-db-unique-name`, `--database-id`, `--database-name`, `--database-ncharacter-set`, `--database-pluggable-id`, `--database-pluggable-name`, `--database-tde-wallet-password`, `--database-tde-wallet-password-secret-version`, `--db-backup-config-auto-enabled`, `--db-backup-config-auto-full-day`, `--db-backup-config-auto-full-window`, `--db-backup-config-auto-incremental-window`, `--db-backup-config-deletion-policy`, `--db-backup-config-destination-details`, `--db-backup-config-retention-period-days`, `--db-home-display-name`, `--db-home-is-unified-auditing-enabled`, `--db-home-version`, `--db-system-options-storage-management`, `--display-name`, `--gcp-oracle-zone`, `--labels`, `--odb-network`, `--odb-subnet`, `--properties-compute-count`, `--properties-compute-model`, `--properties-data-storage-size-gb`, `--properties-database-edition`, `--properties-db-version`, `--properties-domain`, `--properties-hostname-prefix`, `--properties-initial-data-storage-size-gb`, `--properties-license-model`, `--properties-memory-size-gb`, `--properties-node-count`, `--properties-private-ip`, `--properties-reco-storage-size-gb`, `--properties-shape`, `--properties-ssh-public-keys`, `--request-id`, `--secret`, `--time-zone-id`, `--time-zone-version` | `--config-file` |
| `db-systems delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `db-systems describe` | Full | `--location` |  |  |
| `db-systems list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `db-systems update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `db-versions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `entitlements list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `exadb-vm-clusters create` | Partial | `--location` | `--async`, `--backup-odb-subnet`, `--data-collection-options-is-diagnostics-events-enabled`, `--data-collection-options-is-health-monitoring-enabled`, `--data-collection-options-is-incident-logs-enabled`, `--display-name`, `--identity-connector-disabled`, `--labels`, `--odb-network`, `--odb-subnet`, `--properties-additional-ecpu-count-per-node`, `--properties-cluster-name`, `--properties-enabled-ecpu-count-per-node`, `--properties-exascale-db-storage-vault`, `--properties-grid-image-id`, `--properties-hostname-prefix`, `--properties-license-model`, `--properties-node-count`, `--properties-scan-listener-port-tcp`, `--properties-shape-attribute`, `--properties-ssh-public-keys`, `--request-id`, `--time-zone-id`, `--time-zone-version`, `--vm-file-system-storage-size-in-gbs-per-node` | `--config-file` |
| `exadb-vm-clusters delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `exadb-vm-clusters describe` | Full | `--location` |  |  |
| `exadb-vm-clusters disable-identity-connector` | Full | `--async`, `--location` |  |  |
| `exadb-vm-clusters enable-identity-connector` | Full | `--async`, `--location` |  |  |
| `exadb-vm-clusters list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `exadb-vm-clusters update` | Partial | `--location` | `--async`, `--clear-labels`, `--clear-properties`, `--labels`, `--properties-node-count`, `--remove-labels`, `--request-id`, `--update-labels` | `--config-file`, `--update-mask` |
| `exascale-db-storage-vaults create` | Partial | `--location` | `--async`, `--display-name`, `--exadata-infrastructure`, `--exascale-db-storage-details-total-size-gbs`, `--gcp-oracle-zone`, `--labels`, `--properties-additional-flash-cache-percent`, `--properties-description`, `--request-id` | `--config-file` |
| `exascale-db-storage-vaults delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `exascale-db-storage-vaults describe` | Full | `--location` |  |  |
| `exascale-db-storage-vaults list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `exascale-db-storage-vaults update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `flex-components list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `gi-versions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-connection-assignments create` | Partial | `--location` | `--async`, `--display-name`, `--labels`, `--properties-goldengate-connection`, `--properties-goldengate-deployment`, `--request-id` | `--config-file` |
| `goldengate-connection-assignments delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `goldengate-connection-assignments describe` | Full | `--location` |  |  |
| `goldengate-connection-assignments list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-connection-assignments test` | Partial | `--location` | `--type` |  |
| `goldengate-connection-assignments update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `goldengate-connection-types list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-connections create` | Partial | `--location` | `--amazon-kinesis-connection-properties-access-key-id`, `--amazon-kinesis-connection-properties-aws-region`, `--amazon-kinesis-connection-properties-endpoint`, `--amazon-kinesis-connection-properties-secret-access-key`, `--amazon-kinesis-connection-properties-technology-type`, `--amazon-redshift-connection-properties-password`, `--amazon-redshift-connection-properties-password-secret-version`, `--amazon-redshift-connection-properties-technology-type`, `--amazon-redshift-connection-properties-url`, `--amazon-redshift-connection-properties-username`, `--amazon-s3-connection-properties-access-key-id`, `--amazon-s3-connection-properties-endpoint`, `--amazon-s3-connection-properties-region`, `--amazon-s3-connection-properties-secret-access-key`, `--amazon-s3-connection-properties-technology-type`, `--async`, `--azure-data-lake-storage-connection-properties-account`, `--azure-data-lake-storage-connection-properties-account-key-secret`, `--azure-data-lake-storage-connection-properties-authentication-type`, `--azure-data-lake-storage-connection-properties-authority-host`, `--azure-data-lake-storage-connection-properties-client-id`, `--azure-data-lake-storage-connection-properties-client-secret`, `--azure-data-lake-storage-connection-properties-endpoint`, `--azure-data-lake-storage-connection-properties-sas-token-secret`, `--azure-data-lake-storage-connection-properties-technology-type`, `--azure-data-lake-storage-connection-properties-tenant-id`, `--azure-synapse-analytics-connection-properties-password`, `--azure-synapse-analytics-connection-properties-password-secret-version`, `--azure-synapse-analytics-connection-properties-string`, `--azure-synapse-analytics-connection-properties-technology-type`, `--azure-synapse-analytics-connection-properties-username`, `--databricks-connection-properties-authentication-type`, `--databricks-connection-properties-client-id`, `--databricks-connection-properties-client-secret`, `--databricks-connection-properties-password`, `--databricks-connection-properties-password-secret-version`, `--databricks-connection-properties-storage-credential`, `--databricks-connection-properties-technology-type`, `--databricks-connection-properties-url`, `--db2-connection-properties-additional-attributes`, `--db2-connection-properties-database`, `--db2-connection-properties-host`, `--db2-connection-properties-password`, `--db2-connection-properties-password-secret-version`, `--db2-connection-properties-port`, `--db2-connection-properties-security-protocol`, `--db2-connection-properties-ssl-client-keystash-file`, `--db2-connection-properties-ssl-client-keystoredb-file`, `--db2-connection-properties-ssl-server-certificate-file`, `--db2-connection-properties-technology-type`, `--db2-connection-properties-username`, `--elasticsearch-connection-properties-authentication-type`, `--elasticsearch-connection-properties-fingerprint`, `--elasticsearch-connection-properties-password`, `--elasticsearch-connection-properties-password-secret-version`, `--elasticsearch-connection-properties-security-protocol`, `--elasticsearch-connection-properties-servers`, `--elasticsearch-connection-properties-technology-type`, `--elasticsearch-connection-properties-username`, `--gcp-oracle-zone`, `--generic-connection-properties-host`, `--generic-connection-properties-technology-type`, `--goldengate-connection-properties-deployment-id`, `--goldengate-connection-properties-host`, `--goldengate-connection-properties-password`, `--goldengate-connection-properties-password-secret-version`, `--goldengate-connection-properties-port`, `--goldengate-connection-properties-technology-type`, `--goldengate-connection-properties-username`, `--google-big-query-connection-properties-service-account-key-file`, `--google-big-query-connection-properties-technology-type`, `--google-cloud-storage-connection-properties-service-account-key-file`, `--google-cloud-storage-connection-properties-technology-type`, `--google-pubsub-connection-properties-service-account-key-file`, `--google-pubsub-connection-properties-technology-type`, `--hdfs-connection-properties-core-site-xml`, `--hdfs-connection-properties-technology-type`, `--iceberg-connection-properties-amazon-s3-storage-access-key-id`, `--iceberg-connection-properties-amazon-s3-storage-bucket`, `--iceberg-connection-properties-amazon-s3-storage-endpoint`, `--iceberg-connection-properties-amazon-s3-storage-region`, `--iceberg-connection-properties-amazon-s3-storage-scheme-type`, `--iceberg-connection-properties-amazon-s3-storage-secret-access-key`, `--iceberg-connection-properties-azure-data-lake-storage-account`, `--iceberg-connection-properties-azure-data-lake-storage-account-key-secret`, `--iceberg-connection-properties-azure-data-lake-storage-container`, `--iceberg-connection-properties-azure-data-lake-storage-endpoint`, `--iceberg-connection-properties-catalog-type`, `--iceberg-connection-properties-glue-catalog-id`, `--iceberg-connection-properties-google-cloud-storage-bucket`, `--iceberg-connection-properties-google-cloud-storage-project-id`, `--iceberg-connection-properties-google-cloud-storage-service-account-key-file`, `--iceberg-connection-properties-nessie-catalog-branch`, `--iceberg-connection-properties-nessie-catalog-uri`, `--iceberg-connection-properties-polaris-catalog`, `--iceberg-connection-properties-polaris-catalog-client-id`, `--iceberg-connection-properties-polaris-catalog-client-secret`, `--iceberg-connection-properties-polaris-catalog-principal-role`, `--iceberg-connection-properties-polaris-catalog-uri`, `--iceberg-connection-properties-rest-catalog`, `--iceberg-connection-properties-rest-catalog-uri`, `--iceberg-connection-properties-storage-type`, `--iceberg-connection-properties-technology-type`, `--java-message-service-connection-properties-authentication-type`, `--java-message-service-connection-properties-factory`, `--java-message-service-connection-properties-jndi-factory`, `--java-message-service-connection-properties-jndi-initial-context-factory`, `--java-message-service-connection-properties-jndi-provider-url`, `--java-message-service-connection-properties-jndi-security-credentials-secret`, `--java-message-service-connection-properties-jndi-security-principal`, `--java-message-service-connection-properties-key-store-file`, `--java-message-service-connection-properties-key-store-password`, `--java-message-service-connection-properties-key-store-password-secret-version`, `--java-message-service-connection-properties-password`, `--java-message-service-connection-properties-password-secret-version`, `--java-message-service-connection-properties-security-protocol`, `--java-message-service-connection-properties-ssl-key-password`, `--java-message-service-connection-properties-ssl-key-password-secret-version`, `--java-message-service-connection-properties-technology-type`, `--java-message-service-connection-properties-trust-store-file`, `--java-message-service-connection-properties-trust-store-password`, `--java-message-service-connection-properties-trust-store-password-secret-version`, `--java-message-service-connection-properties-url`, `--java-message-service-connection-properties-use-jndi`, `--java-message-service-connection-properties-username`, `--kafka-connection-properties-bootstrap-servers`, `--kafka-connection-properties-cluster-id`, `--kafka-connection-properties-consumer-file`, `--kafka-connection-properties-key-store-file`, `--kafka-connection-properties-key-store-password`, `--kafka-connection-properties-key-store-password-secret-version`, `--kafka-connection-properties-password`, `--kafka-connection-properties-password-secret-version`, `--kafka-connection-properties-producer-file`, `--kafka-connection-properties-security-protocol`, `--kafka-connection-properties-ssl-key-password`, `--kafka-connection-properties-ssl-key-password-secret-version`, `--kafka-connection-properties-stream-pool-id`, `--kafka-connection-properties-technology-type`, `--kafka-connection-properties-trust-store-file`, `--kafka-connection-properties-trust-store-password`, `--kafka-connection-properties-trust-store-password-secret-version`, `--kafka-connection-properties-use-resource-principal`, `--kafka-connection-properties-username`, `--kafka-schema-registry-connection-properties-authentication-type`, `--kafka-schema-registry-connection-properties-key-store-file`, `--kafka-schema-registry-connection-properties-key-store-password`, `--kafka-schema-registry-connection-properties-key-store-password-secret-version`, `--kafka-schema-registry-connection-properties-password`, `--kafka-schema-registry-connection-properties-password-secret-version`, `--kafka-schema-registry-connection-properties-ssl-key-password`, `--kafka-schema-registry-connection-properties-ssl-key-password-secret-version`, `--kafka-schema-registry-connection-properties-technology-type`, `--kafka-schema-registry-connection-properties-trust-store-file`, `--kafka-schema-registry-connection-properties-trust-store-password`, `--kafka-schema-registry-connection-properties-trust-store-password-secret-version`, `--kafka-schema-registry-connection-properties-url`, `--kafka-schema-registry-connection-properties-username`, `--labels`, `--microsoft-fabric-connection-properties-client-id`, `--microsoft-fabric-connection-properties-client-secret`, `--microsoft-fabric-connection-properties-endpoint`, `--microsoft-fabric-connection-properties-technology-type`, `--microsoft-fabric-connection-properties-tenant-id`, `--microsoft-sqlserver-connection-properties-additional-attributes`, `--microsoft-sqlserver-connection-properties-database`, `--microsoft-sqlserver-connection-properties-host`, `--microsoft-sqlserver-connection-properties-password`, `--microsoft-sqlserver-connection-properties-password-secret-version`, `--microsoft-sqlserver-connection-properties-port`, `--microsoft-sqlserver-connection-properties-security-protocol`, `--microsoft-sqlserver-connection-properties-server-certificate-validation-required`, `--microsoft-sqlserver-connection-properties-ssl-ca-file`, `--microsoft-sqlserver-connection-properties-technology-type`, `--microsoft-sqlserver-connection-properties-username`, `--mongodb-connection-properties-database-id`, `--mongodb-connection-properties-password`, `--mongodb-connection-properties-password-secret-version`, `--mongodb-connection-properties-security-protocol`, `--mongodb-connection-properties-string`, `--mongodb-connection-properties-technology-type`, `--mongodb-connection-properties-tls-ca-file`, `--mongodb-connection-properties-tls-certificate-key-file`, `--mongodb-connection-properties-tls-certificate-key-file-password`, `--mongodb-connection-properties-tls-certificate-key-file-password-secret-version`, `--mongodb-connection-properties-username`, `--mysql-connection-properties-additional-attributes`, `--mysql-connection-properties-database`, `--mysql-connection-properties-db-system-id`, `--mysql-connection-properties-host`, `--mysql-connection-properties-password`, `--mysql-connection-properties-password-secret-version`, `--mysql-connection-properties-port`, `--mysql-connection-properties-security-protocol`, `--mysql-connection-properties-ssl-ca-file`, `--mysql-connection-properties-ssl-cert-file`, `--mysql-connection-properties-ssl-crl-file`, `--mysql-connection-properties-ssl-key-file`, `--mysql-connection-properties-ssl-mode`, `--mysql-connection-properties-technology-type`, `--mysql-connection-properties-username`, `--oci-object-storage-connection-properties-private-key-file`, `--oci-object-storage-connection-properties-private-key-passphrase-secret`, `--oci-object-storage-connection-properties-public-key-fingerprint`, `--oci-object-storage-connection-properties-region`, `--oci-object-storage-connection-properties-technology-type`, `--oci-object-storage-connection-properties-tenancy-id`, `--oci-object-storage-connection-properties-use-resource-principal`, `--oci-object-storage-connection-properties-user-id`, `--odb-network`, `--odb-subnet`, `--oracle-ai-data-platform-connection-properties-private-key-file`, `--oracle-ai-data-platform-connection-properties-private-key-passphrase-secret`, `--oracle-ai-data-platform-connection-properties-public-key-fingerprint`, `--oracle-ai-data-platform-connection-properties-region`, `--oracle-ai-data-platform-connection-properties-technology-type`, `--oracle-ai-data-platform-connection-properties-tenancy-id`, `--oracle-ai-data-platform-connection-properties-url`, `--oracle-ai-data-platform-connection-properties-use-resource-principal`, `--oracle-ai-data-platform-connection-properties-user-id`, `--oracle-connection-properties-authentication-mode`, `--oracle-connection-properties-gcp-database-id`, `--oracle-connection-properties-password`, `--oracle-connection-properties-password-secret-version`, `--oracle-connection-properties-session-mode`, `--oracle-connection-properties-string`, `--oracle-connection-properties-technology-type`, `--oracle-connection-properties-username`, `--oracle-connection-properties-wallet-file`, `--oracle-nosql-connection-properties-private-key-file`, `--oracle-nosql-connection-properties-private-key-passphrase-secret`, `--oracle-nosql-connection-properties-public-key-fingerprint`, `--oracle-nosql-connection-properties-region`, `--oracle-nosql-connection-properties-technology-type`, `--oracle-nosql-connection-properties-tenancy-id`, `--oracle-nosql-connection-properties-use-resource-principal`, `--oracle-nosql-connection-properties-user-id`, `--postgresql-connection-properties-additional-attributes`, `--postgresql-connection-properties-database`, `--postgresql-connection-properties-db-system-id`, `--postgresql-connection-properties-host`, `--postgresql-connection-properties-password`, `--postgresql-connection-properties-password-secret-version`, `--postgresql-connection-properties-port`, `--postgresql-connection-properties-security-protocol`, `--postgresql-connection-properties-ssl-ca-file`, `--postgresql-connection-properties-ssl-cert-file`, `--postgresql-connection-properties-ssl-crl-file`, `--postgresql-connection-properties-ssl-key-file`, `--postgresql-connection-properties-ssl-mode`, `--postgresql-connection-properties-technology-type`, `--postgresql-connection-properties-username`, `--properties-connection-type`, `--properties-description`, `--properties-display-name`, `--properties-routing-method`, `--redis-connection-properties-authentication-type`, `--redis-connection-properties-cluster-id`, `--redis-connection-properties-key-store-file`, `--redis-connection-properties-key-store-password`, `--redis-connection-properties-key-store-password-secret-version`, `--redis-connection-properties-password`, `--redis-connection-properties-password-secret-version`, `--redis-connection-properties-security-protocol`, `--redis-connection-properties-servers`, `--redis-connection-properties-technology-type`, `--redis-connection-properties-trust-store-file`, `--redis-connection-properties-trust-store-password`, `--redis-connection-properties-trust-store-password-secret-version`, `--redis-connection-properties-username`, `--request-id`, `--secret`, `--snowflake-connection-properties-authentication-type`, `--snowflake-connection-properties-password`, `--snowflake-connection-properties-password-secret-version`, `--snowflake-connection-properties-private-key-file`, `--snowflake-connection-properties-private-key-passphrase-secret`, `--snowflake-connection-properties-technology-type`, `--snowflake-connection-properties-url`, `--snowflake-connection-properties-username` | `--config-file` |
| `goldengate-connections delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `goldengate-connections describe` | Full | `--location` |  |  |
| `goldengate-connections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-connections update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `goldengate-deployment-environments list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-deployment-types list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-deployment-versions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-deployments create` | Partial | `--location` | `--async`, `--display-name`, `--gcp-oracle-zone`, `--labels`, `--maintenance-config-bundle-release-upgrade-period-days`, `--maintenance-config-interim-release-upgrade-period-days`, `--maintenance-config-is-interim-release-auto-upgrade-enabled`, `--maintenance-config-major-release-upgrade-period-days`, `--maintenance-config-security-patch-upgrade-period-days`, `--maintenance-window-day`, `--maintenance-window-start-hour`, `--odb-network`, `--odb-subnet`, `--ogg-data-admin-password`, `--ogg-data-admin-password-secret-version`, `--ogg-data-admin-username`, `--ogg-data-deployment`, `--ogg-data-version`, `--properties-cpu-core-count`, `--properties-deployment-type`, `--properties-description`, `--properties-environment-type`, `--properties-is-auto-scaling-enabled`, `--properties-license-model`, `--request-id`, `--secret` | `--config-file` |
| `goldengate-deployments delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `goldengate-deployments describe` | Full | `--location` |  |  |
| `goldengate-deployments list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `goldengate-deployments start` | Partial | `--location` | `--async` |  |
| `goldengate-deployments stop` | Partial | `--location` | `--async` |  |
| `goldengate-deployments update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `odb-networks create` | Partial | `--location` | `--async`, `--gcp-oracle-zone`, `--labels`, `--network`, `--psc-interface-config-network-attachment`, `--region`, `--request-id` | `--config-file` |
| `odb-networks delete` | Partial | `--location` | `--async`, `--request-id` |  |
| `odb-networks describe` | Full | `--location` |  |  |
| `odb-networks list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `odb-networks odb-dns-zones create` | Full | `--async`, `--domain`, `--labels`, `--location`, `--odb-network`, `--request-id` |  |  |
| `odb-networks odb-dns-zones delete` | Full | `--async`, `--location`, `--odb-network`, `--request-id` |  |  |
| `odb-networks odb-dns-zones describe` | Full | `--location`, `--odb-network` |  |  |
| `odb-networks odb-dns-zones list` | Partial | `--filter`, `--location`, `--odb-network`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `odb-networks odb-dns-zones update` | Full | `--async`, `--clear-labels`, `--labels`, `--location`, `--odb-network`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `odb-networks update` | Full | `--async`, `--clear-labels`, `--clear-psc-interface-config-network-attachment`, `--clear-service-connectivity-config`, `--labels`, `--location`, `--psc-interface-config-network-attachment`, `--region`, `--remove-labels`, `--request-id`, `--update-labels` |  |  |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `pluggable-databases describe` | Full | `--location` |  |  |
| `pluggable-databases list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Missing:** `autonomous-databases get-refreshable-clones`, `autonomous-databases refresh`, `cloud-exadata-infrastructures configure-exascale`, `cloud-exadata-infrastructures db-servers list`, `cloud-vm-clusters db-nodes list`, `exadb-vm-clusters remove-virtual-machine`, `gi-versions minor-versions list`, `odb-networks odb-subnets create`, `odb-networks odb-subnets delete`, `odb-networks odb-subnets describe`, `odb-networks odb-subnets list`, `odb-networks odb-subnets update`, `operations wait`

### gcloud org-policies

**Stub:** `delete`, `delete-custom-constraint`, `describe`, `describe-custom-constraint`, `list`, `list-custom-constraints`, `reset`, `set-custom-constraint`, `set-policy`

### gcloud organizations

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `describe` | Full |  |  |  |
| `get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `list` | Partial | `--filter`, `--limit`, `--page-size`, `--uri` | `--sort-by` |  |
| `remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `set-iam-policy` | Full |  |  |  |

### gcloud pam

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `check-onboarding-status` | Full | `--folder`, `--location`, `--organization` |  |  |
| `entitlements create` | Partial | `--entitlement-file`, `--folder`, `--location`, `--organization` | `--async` |  |
| `entitlements delete` | Partial | `--folder`, `--location`, `--organization` | `--async` |  |
| `entitlements describe` | Full | `--folder`, `--location`, `--organization` |  |  |
| `entitlements export` | Full | `--destination`, `--folder`, `--location`, `--organization` |  |  |
| `entitlements list` | Partial | `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` | `--order-by` |
| `entitlements search` | Partial | `--caller-access-type`, `--filter`, `--folder`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `entitlements update` | Partial | `--entitlement-file`, `--folder`, `--location`, `--organization` | `--async` |  |
| `grants approve` | Partial | `--entitlement`, `--location`, `--reason` | `--folder`, `--organization` |  |
| `grants create` | Partial | `--entitlement`, `--location` | `--additional-email-recipients`, `--folder`, `--justification`, `--organization`, `--requested-duration` | `--config-file` |
| `grants deny` | Partial | `--entitlement`, `--location`, `--reason` | `--folder`, `--organization` |  |
| `grants describe` | Partial | `--entitlement`, `--location` | `--folder`, `--organization` |  |
| `grants list` | Partial | `--entitlement`, `--filter`, `--location`, `--page-size` | `--folder`, `--limit`, `--organization`, `--sort-by` |  |
| `grants revoke` | Partial | `--entitlement`, `--location`, `--reason` | `--async`, `--folder`, `--organization` |  |
| `grants search` | Partial | `--caller-relationship`, `--entitlement`, `--filter`, `--location`, `--page-size` | `--folder`, `--limit`, `--organization`, `--sort-by` |  |
| `operations delete` | Partial | `--location` | `--folder`, `--organization` |  |
| `operations describe` | Partial | `--location` | `--folder`, `--organization` |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--folder`, `--limit`, `--organization`, `--sort-by` |  |
| `operations wait` | Partial | `--location` | `--folder`, `--organization` | `--timeout` |

### gcloud parametermanager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `parameters create` | Partial | `--kms-key`, `--labels`, `--location`, `--parameter-format` | `--key-ring`, `--request-id` |  |
| `parameters delete` | Partial | `--location` | `--request-id` |  |
| `parameters describe` | Full | `--location` |  |  |
| `parameters list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `parameters update` | Partial | `--kms-key`, `--labels`, `--location`, `--parameter-format` | `--clear-kms-key`, `--clear-labels`, `--key-ring`, `--remove-labels`, `--request-id`, `--update-labels` | `--update-mask` |
| `parameters versions create` | Partial | `--disabled`, `--location`, `--parameter`, `--payload-data` | `--payload-data-from-file`, `--request-id` | `--payload-b64`, `--payload-file` |
| `parameters versions delete` | Partial | `--location`, `--parameter` | `--request-id` |  |
| `parameters versions describe` | Full | `--location`, `--parameter`, `--view` |  |  |
| `parameters versions list` | Partial | `--filter`, `--location`, `--page-size`, `--parameter` | `--limit`, `--sort-by`, `--uri` | `--order-by` |
| `parameters versions render` | Full | `--location`, `--parameter` |  |  |
| `parameters versions update` | Partial | `--disabled`, `--location`, `--parameter` | `--request-id` | `--update-mask` |

**Missing:** `templates versions`

### gcloud policy-intelligence

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `query-activity` | Partial | `--activity-type`, `--page-size` | `--limit`, `--query-filter` | `--folder`, `--location`, `--organization` |
| `troubleshoot-policy iam` | Partial | `--permission`, `--principal-email` | `--destination-ip`, `--destination-port`, `--request-time`, `--resource-name`, `--resource-service`, `--resource-type` |  |

**Missing:** `simulate orgpolicy`

### gcloud policy-troubleshoot

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `iam` | Partial | `--permission`, `--principal-email` | `--destination-ip`, `--destination-port`, `--request-time`, `--resource-name`, `--resource-service`, `--resource-type` |  |

### gcloud privateca

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `certificates create` | Partial | `--generate-key`, `--issuer-pool`, `--key-algorithm`, `--key-output-file`, `--requested-not-before-time` | `--ca`, `--cert-output-file`, `--csr`, `--dns-san`, `--email-san`, `--extended-key-usages`, `--ip-san`, `--is-ca-cert`, `--issuer-location`, `--key-usages`, `--kms-key`, `--kms-key-version`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--max-chain-length`, `--name-constraints-critical`, `--name-excluded-dns`, `--name-excluded-email`, `--name-excluded-ip`, `--name-excluded-uri`, `--name-permitted-dns`, `--name-permitted-email`, `--name-permitted-ip`, `--name-permitted-uri`, `--rdn-sequence-subject`, `--subject`, `--subject-key-id`, `--template`, `--template-location`, `--unconstrained-chain-length`, `--uri-san`, `--use-preset-profile`, `--validate-only`, `--validity` | `--config-file`, `--location` |
| `certificates describe` | Partial | `--issuer-pool` | `--issuer-location` | `--location` |
| `certificates export` | Partial | `--issuer-pool`, `--output-file` | `--include-chain`, `--issuer-location` | `--location` |
| `certificates list` | Partial | `--filter`, `--issuer-pool`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `certificates revoke` | Partial | `--issuer-pool`, `--reason` | `--certificate`, `--issuer-location`, `--serial-number` | `--location` |
| `certificates update` | Partial | `--issuer-pool` | `--clear-labels`, `--issuer-location`, `--remove-labels`, `--update-labels` | `--config-file`, `--location`, `--update-mask` |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `pools add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` |  |
| `pools create` | Partial | `--location` | `--encryption-key`, `--issuance-policy`, `--labels`, `--publish-ca-cert`, `--publish-crl`, `--publishing-encoding-format`, `--tier` | `--async`, `--config-file` |
| `pools delete` | Partial | `--location` | `--ignore-dependent-resources` | `--async` |
| `pools describe` | Full | `--location` |  |  |
| `pools get-ca-certs` | Partial | `--location` | `--output-file` |  |
| `pools get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `pools list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `pools remove-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--all`, `--condition`, `--condition-from-file` |  |
| `pools set-iam-policy` | Full | `--location` |  |  |
| `pools update` | Partial | `--location` | `--clear-labels`, `--encryption-key`, `--issuance-policy`, `--publish-ca-cert`, `--publish-crl`, `--publishing-encoding-format`, `--remove-labels`, `--update-labels` | `--async`, `--config-file`, `--update-mask` |
| `roots create` | Partial | `--location`, `--pool` | `--auto-enable`, `--bucket`, `--custom-aia-urls`, `--custom-cdp-urls`, `--dns-san`, `--email-san`, `--extended-key-usages`, `--from-ca`, `--ip-san`, `--key-algorithm`, `--key-usages`, `--kms-key`, `--kms-key-version`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--max-chain-length`, `--name-constraints-critical`, `--name-excluded-dns`, `--name-excluded-email`, `--name-excluded-ip`, `--name-excluded-uri`, `--name-permitted-dns`, `--name-permitted-email`, `--name-permitted-ip`, `--name-permitted-uri`, `--subject`, `--subject-key-id`, `--unconstrained-chain-length`, `--uri-san`, `--use-preset-profile`, `--validity` | `--async`, `--config-file` |
| `roots delete` | Full | `--ignore-active-certificates`, `--ignore-dependent-resources`, `--location`, `--pool`, `--skip-grace-period` |  | `--async` |
| `roots describe` | Full | `--location`, `--pool` |  |  |
| `roots disable` | Partial | `--location`, `--pool` | `--ignore-dependent-resources` | `--async` |
| `roots enable` | Full | `--location`, `--pool` |  | `--async` |
| `roots list` | Partial | `--filter`, `--location`, `--pool` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `roots undelete` | Full | `--location`, `--pool` |  | `--async` |
| `roots update` | Partial | `--location`, `--pool` | `--clear-labels`, `--remove-labels`, `--update-labels` | `--async`, `--config-file`, `--update-mask` |
| `subordinates activate` | Partial | `--issuer-ca`, `--issuer-location`, `--issuer-pool`, `--location`, `--pool` | `--auto-enable`, `--pem-chain` | `--pem-ca-certificate` |
| `subordinates create` | Partial | `--location`, `--pool` | `--auto-enable`, `--bucket`, `--create-csr`, `--csr-output-file`, `--custom-aia-urls`, `--custom-cdp-urls`, `--dns-san`, `--email-san`, `--extended-key-usages`, `--from-ca`, `--ip-san`, `--issuer-ca`, `--issuer-location`, `--issuer-pool`, `--key-algorithm`, `--key-usages`, `--kms-key`, `--kms-key-version`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--labels`, `--max-chain-length`, `--name-constraints-critical`, `--name-excluded-dns`, `--name-excluded-email`, `--name-excluded-ip`, `--name-excluded-uri`, `--name-permitted-dns`, `--name-permitted-email`, `--name-permitted-ip`, `--name-permitted-uri`, `--subject`, `--subject-key-id`, `--unconstrained-chain-length`, `--uri-san`, `--use-preset-profile`, `--validity` | `--async`, `--config-file` |
| `subordinates delete` | Full | `--ignore-active-certificates`, `--ignore-dependent-resources`, `--location`, `--pool`, `--skip-grace-period` |  | `--async` |
| `subordinates describe` | Full | `--location`, `--pool` |  |  |
| `subordinates disable` | Partial | `--location`, `--pool` | `--ignore-dependent-resources` | `--async` |
| `subordinates enable` | Full | `--location`, `--pool` |  | `--async` |
| `subordinates get-csr` | Full | `--location`, `--pool` |  |  |
| `subordinates list` | Partial | `--filter`, `--location`, `--pool` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `subordinates undelete` | Full | `--location`, `--pool` |  | `--async` |
| `subordinates update` | Partial | `--location`, `--pool` | `--clear-labels`, `--pem-chain`, `--remove-labels`, `--update-labels` | `--async`, `--config-file`, `--update-mask` |
| `templates add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` |  |
| `templates create` | Partial | `--location` | `--copy-all-requested-extensions`, `--copy-extensions-by-oid`, `--copy-known-extensions`, `--copy-sans`, `--copy-subject`, `--description`, `--identity-cel-expression`, `--labels`, `--maximum-lifetime`, `--predefined-values-file` | `--async`, `--config-file` |
| `templates delete` | Full | `--location` |  | `--async` |
| `templates describe` | Full | `--location` |  |  |
| `templates get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `templates list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `templates remove-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--all`, `--condition`, `--condition-from-file` |  |
| `templates replicate` | Partial | `--location` | `--all-locations`, `--continue-on-error`, `--overwrite`, `--target-locations` | `--async`, `--target-location` |
| `templates set-iam-policy` | Full | `--location` |  |  |
| `templates update` | Partial | `--location` | `--clear-labels`, `--copy-all-requested-extensions`, `--copy-extensions-by-oid`, `--copy-known-extensions`, `--copy-sans`, `--copy-subject`, `--description`, `--drop-known-extensions`, `--drop-oid-extensions`, `--identity-cel-expression`, `--predefined-values-file`, `--remove-labels`, `--update-labels` | `--async`, `--config-file`, `--update-mask` |

### gcloud projects

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `create` | Partial | `--folder`, `--labels`, `--name`, `--organization` | `--enable-cloud-apis`, `--set-as-default`, `--tags` |  |
| `delete` | Full |  |  | `--recommend` |
| `describe` | Full |  |  |  |
| `get-ancestors` | Full |  |  |  |
| `get-ancestors-iam-policy` | Partial | `--filter` | `--include-deny`, `--limit`, `--page-size`, `--sort-by` |  |
| `get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `list` | Full | `--filter`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  | `--folder`, `--organization`, `--show-deleted` |
| `remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title`, `--recommend` |
| `set-iam-policy` | Full |  |  |  |
| `undelete` | Full |  |  |  |
| `update` | Full | `--name` |  |  |

### gcloud publicca

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `external-account-keys create` | Partial |  | `--key-output-file` | `--location` |

### gcloud pubsub

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `lite-operations describe` | Full | `--location` |  |  |
| `lite-operations list` | Partial | `--done`, `--filter`, `--location`, `--page-size`, `--subscription` | `--limit`, `--sort-by` |  |
| `lite-reservations create` | Full | `--location`, `--throughput-capacity` |  |  |
| `lite-reservations delete` | Full | `--location` |  |  |
| `lite-reservations describe` | Full | `--location` |  |  |
| `lite-reservations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by` |  |
| `lite-reservations list-topics` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by` |  |
| `lite-reservations update` | Full | `--location`, `--throughput-capacity` |  |  |
| `lite-subscriptions ack-up-to` | Full | `--location`, `--offset`, `--partition` |  |  |
| `lite-subscriptions create` | Partial | `--location` | `--delivery-requirement`, `--event-time`, `--export-dead-letter-topic`, `--export-desired-state`, `--export-pubsub-topic`, `--publish-time`, `--starting-offset`, `--topic` | `--config-file` |
| `lite-subscriptions delete` | Full | `--location` |  |  |
| `lite-subscriptions describe` | Full | `--location` |  |  |
| `lite-subscriptions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by` |  |
| `lite-subscriptions seek` | Partial | `--location` | `--async`, `--event-time`, `--publish-time`, `--starting-offset` | `--config-file` |
| `lite-subscriptions subscribe` | Partial | `--location` | `--auto-ack`, `--num-messages`, `--partitions` |  |
| `lite-subscriptions update` | Partial | `--location` | `--delivery-requirement`, `--export-dead-letter-topic`, `--export-desired-state`, `--export-pubsub-topic` | `--config-file`, `--update-mask` |
| `lite-topics create` | Partial | `--location` | `--message-retention-period`, `--partitions`, `--per-partition-bytes`, `--per-partition-publish-mib`, `--per-partition-subscribe-mib`, `--throughput-reservation` | `--config-file` |
| `lite-topics delete` | Full | `--location` |  |  |
| `lite-topics describe` | Full | `--location` |  |  |
| `lite-topics list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by` |  |
| `lite-topics list-subscriptions` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by` |  |
| `lite-topics publish` | Partial | `--location` | `--attributes`, `--event-time`, `--message`, `--ordering-key` |  |
| `lite-topics update` | Partial | `--location` | `--message-retention-period`, `--partitions`, `--per-partition-bytes`, `--per-partition-publish-mib`, `--per-partition-subscribe-mib`, `--throughput-reservation` | `--config-file`, `--update-mask` |
| `message-transforms test` | Partial | `--attribute`, `--message`, `--message-transforms-file`, `--subscription`, `--topic` | `--topic-project` |  |
| `message-transforms validate` | Full | `--message-transform-file` |  |  |
| `schemas commit` | Full | `--definition`, `--definition-file`, `--type` |  |  |
| `schemas create` | Full | `--definition`, `--definition-file`, `--type` |  |  |
| `schemas delete` | Full |  |  |  |
| `schemas delete-revision` | Full |  |  | `--revision-id` |
| `schemas describe` | Full |  |  |  |
| `schemas list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri`, `--view` |  |
| `schemas list-revisions` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri`, `--view` |  |
| `schemas rollback` | Full | `--revision-id` |  |  |
| `schemas validate-message` | Partial | `--message-encoding` | `--definition`, `--definition-file`, `--message`, `--schema-name`, `--type` | `--message-file` |
| `schemas validate-schema` | Full | `--definition`, `--definition-file`, `--type` |  |  |
| `snapshots create` | Partial | `--subscription` | `--labels`, `--subscription-project`, `--tags` |  |
| `snapshots delete` | Full |  |  |  |
| `snapshots describe` | Full |  |  |  |
| `snapshots list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `subscriptions ack` | Partial |  | `--ack-ids` |  |
| `subscriptions add-iam-policy-binding` | Full | `--member`, `--role` |  |  |
| `subscriptions create` | Partial | `--topic` | `--ack-deadline`, `--bigquery-service-account-email`, `--bigquery-table`, `--cloud-storage-bucket`, `--cloud-storage-file-datetime-format`, `--cloud-storage-file-prefix`, `--cloud-storage-file-suffix`, `--cloud-storage-max-bytes`, `--cloud-storage-max-duration`, `--cloud-storage-max-messages`, `--cloud-storage-output-format`, `--cloud-storage-service-account-email`, `--cloud-storage-use-topic-schema`, `--cloud-storage-write-metadata`, `--dead-letter-topic`, `--dead-letter-topic-project`, `--drop-unknown-fields`, `--enable-exactly-once-delivery`, `--enable-message-ordering`, `--expiration-period`, `--labels`, `--max-delivery-attempts`, `--max-retry-delay`, `--message-filter`, `--message-retention-duration`, `--message-transforms-file`, `--min-retry-delay`, `--push-auth-service-account`, `--push-auth-token-audience`, `--push-endpoint`, `--push-no-wrapper`, `--push-no-wrapper-write-metadata`, `--retain-acked-messages`, `--tags`, `--topic-project`, `--use-table-schema`, `--use-topic-schema`, `--write-metadata` | `--config-file` |
| `subscriptions delete` | Full |  |  |  |
| `subscriptions describe` | Full |  |  |  |
| `subscriptions get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `subscriptions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `subscriptions modify-message-ack-deadline` | Partial | `--ack-deadline` | `--ack-ids` |  |
| `subscriptions modify-push-config` | Partial | `--push-endpoint` | `--push-auth-service-account`, `--push-auth-token-audience`, `--push-no-wrapper`, `--push-no-wrapper-write-metadata` | `--push-auth-audience` |
| `subscriptions pull` | Partial | `--filter`, `--limit` | `--auto-ack`, `--page-size`, `--sort-by`, `--uri` |  |
| `subscriptions remove-iam-policy-binding` | Full | `--member`, `--role` |  |  |
| `subscriptions seek` | Partial | `--snapshot`, `--time` | `--snapshot-project` |  |
| `subscriptions set-iam-policy` | Full |  |  |  |
| `subscriptions update` | Partial |  | `--ack-deadline`, `--bigquery-service-account-email`, `--bigquery-table`, `--clear-bigquery-config`, `--clear-cloud-storage-config`, `--clear-dead-letter-policy`, `--clear-labels`, `--clear-message-transforms`, `--clear-push-no-wrapper-config`, `--clear-retry-policy`, `--cloud-storage-bucket`, `--cloud-storage-file-datetime-format`, `--cloud-storage-file-prefix`, `--cloud-storage-file-suffix`, `--cloud-storage-max-bytes`, `--cloud-storage-max-duration`, `--cloud-storage-max-messages`, `--cloud-storage-output-format`, `--cloud-storage-service-account-email`, `--cloud-storage-use-topic-schema`, `--cloud-storage-write-metadata`, `--dead-letter-topic`, `--dead-letter-topic-project`, `--drop-unknown-fields`, `--enable-exactly-once-delivery`, `--expiration-period`, `--max-delivery-attempts`, `--max-retry-delay`, `--message-retention-duration`, `--message-transforms-file`, `--min-retry-delay`, `--push-auth-service-account`, `--push-auth-token-audience`, `--push-endpoint`, `--push-no-wrapper`, `--push-no-wrapper-write-metadata`, `--remove-labels`, `--retain-acked-messages`, `--update-labels`, `--use-table-schema`, `--use-topic-schema`, `--write-metadata` | `--config-file`, `--update-mask` |
| `topics add-iam-policy-binding` | Full | `--member`, `--role` |  |  |
| `topics create` | Partial |  | `--aws-msk-ingestion-aws-role-arn`, `--aws-msk-ingestion-cluster-arn`, `--aws-msk-ingestion-service-account`, `--aws-msk-ingestion-topic`, `--azure-event-hubs-ingestion-client-id`, `--azure-event-hubs-ingestion-event-hub`, `--azure-event-hubs-ingestion-namespace`, `--azure-event-hubs-ingestion-resource-group`, `--azure-event-hubs-ingestion-service-account`, `--azure-event-hubs-ingestion-subscription-id`, `--azure-event-hubs-ingestion-tenant-id`, `--cloud-storage-ingestion-bucket`, `--cloud-storage-ingestion-input-format`, `--cloud-storage-ingestion-match-glob`, `--cloud-storage-ingestion-minimum-object-create-time`, `--cloud-storage-ingestion-text-delimiter`, `--confluent-cloud-ingestion-bootstrap-server`, `--confluent-cloud-ingestion-cluster-id`, `--confluent-cloud-ingestion-identity-pool-id`, `--confluent-cloud-ingestion-service-account`, `--confluent-cloud-ingestion-topic`, `--first-revision-id`, `--ingestion-log-severity`, `--kinesis-ingestion-consumer-arn`, `--kinesis-ingestion-role-arn`, `--kinesis-ingestion-service-account`, `--kinesis-ingestion-stream-arn`, `--labels`, `--last-revision-id`, `--message-encoding`, `--message-retention-duration`, `--message-storage-policy-allowed-regions`, `--message-storage-policy-enforce-in-transit`, `--message-transforms-file`, `--schema`, `--schema-project`, `--tags`, `--topic-encryption-key`, `--topic-encryption-key-keyring`, `--topic-encryption-key-location`, `--topic-encryption-key-project` | `--config-file` |
| `topics delete` | Full |  |  |  |
| `topics describe` | Full |  |  |  |
| `topics detach-subscription` | Full |  |  |  |
| `topics get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `topics list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `topics list-subscriptions` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `topics publish` | Full | `--attribute`, `--message`, `--ordering-key` |  |  |
| `topics remove-iam-policy-binding` | Full | `--member`, `--role` |  |  |
| `topics set-iam-policy` | Full |  |  |  |
| `topics update` | Partial |  | `--aws-msk-ingestion-aws-role-arn`, `--aws-msk-ingestion-cluster-arn`, `--aws-msk-ingestion-service-account`, `--aws-msk-ingestion-topic`, `--azure-event-hubs-ingestion-client-id`, `--azure-event-hubs-ingestion-event-hub`, `--azure-event-hubs-ingestion-namespace`, `--azure-event-hubs-ingestion-resource-group`, `--azure-event-hubs-ingestion-service-account`, `--azure-event-hubs-ingestion-subscription-id`, `--azure-event-hubs-ingestion-tenant-id`, `--clear-ingestion-data-source-settings`, `--clear-labels`, `--clear-message-retention-duration`, `--clear-message-transforms`, `--clear-schema-settings`, `--cloud-storage-ingestion-bucket`, `--cloud-storage-ingestion-input-format`, `--cloud-storage-ingestion-match-glob`, `--cloud-storage-ingestion-minimum-object-create-time`, `--cloud-storage-ingestion-text-delimiter`, `--confluent-cloud-ingestion-bootstrap-server`, `--confluent-cloud-ingestion-cluster-id`, `--confluent-cloud-ingestion-identity-pool-id`, `--confluent-cloud-ingestion-service-account`, `--confluent-cloud-ingestion-topic`, `--first-revision-id`, `--ingestion-log-severity`, `--kinesis-ingestion-consumer-arn`, `--kinesis-ingestion-role-arn`, `--kinesis-ingestion-service-account`, `--kinesis-ingestion-stream-arn`, `--last-revision-id`, `--message-encoding`, `--message-retention-duration`, `--message-storage-policy-allowed-regions`, `--message-storage-policy-enforce-in-transit`, `--message-transforms-file`, `--recompute-message-storage-policy`, `--remove-labels`, `--schema`, `--schema-project`, `--topic-encryption-key`, `--topic-encryption-key-keyring`, `--topic-encryption-key-location`, `--topic-encryption-key-project`, `--update-labels` | `--config-file`, `--update-mask` |

### gcloud quotas

**Missing:** `adjuster settings describe`, `adjuster settings update`, `info describe`, `info list`, `preferences create`, `preferences describe`, `preferences list`, `preferences update`

### gcloud recaptcha

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `firewall-policies create` | Full | `--actions`, `--condition`, `--description`, `--path` |  |  |
| `firewall-policies delete` | Full |  |  |  |
| `firewall-policies describe` | Full |  |  |  |
| `firewall-policies list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `firewall-policies reorder` | Full | `--names` |  |  |
| `firewall-policies update` | Full | `--actions`, `--condition`, `--description`, `--path` |  | `--update-mask` |
| `keys add-ip-override` | Full | `--ip`, `--override` |  |  |
| `keys create` | Partial | `--allow-all-bundle-ids`, `--allow-all-domains`, `--allow-all-package-names`, `--android`, `--bundle-ids`, `--display-name`, `--domains`, `--express`, `--integration-type`, `--ios`, `--labels`, `--package-names`, `--testing-score`, `--universal`, `--web` | `--action-score-thresholds`, `--allow-amp-traffic`, `--default-score-threshold`, `--key-id`, `--private-key-file`, `--security-preference`, `--support-non-google-app-store-distribution`, `--team-id`, `--testing-challenge`, `--waf-feature`, `--waf-service` | `--config-file` |
| `keys delete` | Full |  |  |  |
| `keys describe` | Full |  |  |  |
| `keys list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `keys list-ip-overrides` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `keys migrate` | Full | `--skip-billing-check` |  |  |
| `keys remove-ip-override` | Full | `--ip`, `--override` |  |  |
| `keys update` | Partial | `--allow-all-bundle-ids`, `--allow-all-domains`, `--allow-all-package-names`, `--android`, `--bundle-ids`, `--display-name`, `--domains`, `--express`, `--ios`, `--labels`, `--package-names`, `--universal`, `--web` | `--action-score-thresholds`, `--allow-amp-traffic`, `--default-score-threshold`, `--key-id`, `--private-key-file`, `--security-preference`, `--team-id` | `--config-file`, `--integration-type`, `--testing-score`, `--update-mask` |

### gcloud recommender

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `insight-type-config describe` | Partial | `--location` | `--billing-account`, `--organization` | `--insight-type` |
| `insight-type-config update` | Partial | `--config-file`, `--location` | `--annotations`, `--billing-account`, `--display-name`, `--etag`, `--organization`, `--validate-only` | `--insight-type`, `--update-mask` |
| `insights describe` | Partial | `--insight-type`, `--location` | `--billing-account`, `--folder`, `--organization` |  |
| `insights list` | Partial | `--filter`, `--insight-type`, `--location` | `--billing-account`, `--folder`, `--limit`, `--organization`, `--page-size`, `--sort-by`, `--uri` |  |
| `insights mark-accepted` | Partial | `--etag`, `--insight-type`, `--location`, `--state-metadata` | `--billing-account`, `--folder`, `--organization` |  |
| `recommendations describe` | Partial | `--location`, `--recommender` | `--billing-account`, `--folder`, `--organization` |  |
| `recommendations list` | Partial | `--filter`, `--location`, `--recommender` | `--billing-account`, `--folder`, `--limit`, `--organization`, `--page-size`, `--sort-by`, `--uri` |  |
| `recommendations mark-claimed` | Partial | `--etag`, `--location`, `--recommender`, `--state-metadata` | `--billing-account`, `--folder`, `--organization` |  |
| `recommendations mark-dismissed` | Partial | `--etag`, `--location`, `--recommender` | `--billing-account`, `--folder`, `--organization` | `--state-metadata` |
| `recommendations mark-failed` | Partial | `--etag`, `--location`, `--recommender`, `--state-metadata` | `--billing-account`, `--folder`, `--organization` |  |
| `recommendations mark-succeeded` | Partial | `--etag`, `--location`, `--recommender`, `--state-metadata` | `--billing-account`, `--folder`, `--organization` |  |
| `recommender-config describe` | Partial | `--location` | `--billing-account`, `--organization` | `--recommender` |
| `recommender-config update` | Partial | `--config-file`, `--location` | `--annotations`, `--billing-account`, `--display-name`, `--etag`, `--organization`, `--validate-only` | `--recommender`, `--update-mask` |

### gcloud redis

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `acl-policies create` | Partial | `--region` | `--request-id`, `--rules` | `--async`, `--config-file` |
| `acl-policies delete` | Full | `--async`, `--region` |  |  |
| `acl-policies describe` | Full | `--region` |  |  |
| `acl-policies list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `acl-policies update` | Partial | `--async`, `--region` | `--add-rules`, `--clear-rules`, `--remove-rules`, `--request-id`, `--rules` | `--config-file`, `--update-mask` |
| `clusters backup-collections describe` | Full | `--region` |  |  |
| `clusters backup-collections list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters backups delete` | Full | `--async`, `--backup-collection`, `--region` |  |  |
| `clusters backups describe` | Full | `--backup-collection`, `--region` |  |  |
| `clusters backups export` | Full | `--async`, `--backup-collection`, `--gcs-bucket`, `--region` |  |  |
| `clusters backups list` | Partial | `--backup-collection`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters create` | Partial | `--async`, `--region`, `--zone` | `--acl-policy`, `--aof-append-fsync`, `--auth-mode`, `--automated-backup-mode`, `--automated-backup-start-time`, `--automated-backup-ttl`, `--cross-cluster-replication-role`, `--deletion-protection`, `--import-gcs-object-uris`, `--import-managed-backup`, `--kms-key`, `--labels`, `--maintenance-window-day`, `--maintenance-window-hour`, `--network`, `--node-type`, `--persistence-mode`, `--primary-cluster`, `--rdb-snapshot-period`, `--rdb-snapshot-start-time`, `--redis-config`, `--replica-count`, `--server-ca-mode`, `--server-ca-pool`, `--shard-count`, `--transit-encryption-mode`, `--zone-distribution-mode`, `--zones` | `--config-file`, `--zone-distribution-config-zones` |
| `clusters create-backup` | Full | `--async`, `--backup-id`, `--region`, `--ttl` |  |  |
| `clusters create-token-auth-user` | Full | `--async`, `--region`, `--token-auth-user` |  |  |
| `clusters delete` | Full | `--async`, `--region` |  |  |
| `clusters describe` | Full | `--region` |  |  |
| `clusters get-cluster-certificate-authority` | Full | `--region` |  |  |
| `clusters get-shared-regional-certificate-authority` | Full | `--region` |  |  |
| `clusters list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters reschedule-maintenance` | Full | `--async`, `--region`, `--reschedule-type`, `--schedule-time` |  |  |
| `clusters token-auth-users auth-tokens delete` | Full | `--async`, `--cluster`, `--region`, `--token-auth-user` |  |  |
| `clusters token-auth-users auth-tokens describe` | Full | `--cluster`, `--region`, `--token-auth-user` |  |  |
| `clusters token-auth-users auth-tokens list` | Partial | `--cluster`, `--filter`, `--region`, `--token-auth-user` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters token-auth-users create-auth-token` | Full | `--async`, `--cluster`, `--region` |  |  |
| `clusters token-auth-users delete` | Partial | `--async`, `--cluster`, `--region` | `--force` |  |
| `clusters token-auth-users describe` | Full | `--cluster`, `--region` |  |  |
| `clusters token-auth-users list` | Partial | `--cluster`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `clusters update` | Partial | `--async`, `--region` | `--acl-policy`, `--aof-append-fsync`, `--auth-mode`, `--automated-backup-mode`, `--automated-backup-start-time`, `--automated-backup-ttl`, `--clear-labels`, `--deletion-protection`, `--maintenance-version`, `--maintenance-window-any`, `--maintenance-window-day`, `--maintenance-window-hour`, `--node-type`, `--persistence-mode`, `--rdb-snapshot-period`, `--rdb-snapshot-start-time`, `--remove-labels`, `--remove-redis-config`, `--replica-count`, `--rotate-server-certificate`, `--shard-count`, `--simulate-maintenance-event`, `--update-labels`, `--update-redis-config` | `--config-file`, `--update-mask` |
| `instances create` | Partial | `--enable-auth`, `--labels`, `--network`, `--redis-config`, `--redis-version`, `--region`, `--size`, `--tags`, `--tier`, `--transit-encryption-mode`, `--zone` | `--alternative-zone`, `--async`, `--connect-mode`, `--customer-managed-key`, `--display-name`, `--maintenance-window-day`, `--maintenance-window-hour`, `--persistence-mode`, `--rdb-snapshot-period`, `--rdb-snapshot-start-time`, `--read-replicas-mode`, `--replica-count`, `--reserved-ip-range` |  |
| `instances delete` | Partial | `--region` | `--async` |  |
| `instances describe` | Full | `--region` |  |  |
| `instances export` | Partial | `--region` | `--async` | `--output-config` |
| `instances failover` | Partial | `--region` | `--async`, `--data-protection-mode` |  |
| `instances import` | Partial | `--region` | `--async` | `--input-config` |
| `instances list` | Partial | `--filter`, `--limit`, `--region`, `--uri` | `--page-size`, `--sort-by` |  |
| `instances update` | Partial | `--region`, `--remove-labels`, `--size`, `--update-labels` | `--async`, `--clear-labels`, `--display-name`, `--enable-auth`, `--maintenance-version`, `--maintenance-window-any`, `--maintenance-window-day`, `--maintenance-window-hour`, `--persistence-mode`, `--rdb-snapshot-period`, `--rdb-snapshot-start-time`, `--read-replicas-mode`, `--remove-redis-config`, `--replica-count`, `--secondary-ip-range`, `--update-redis-config` | `--redis-config` |
| `operations cancel` | Full | `--region` |  |  |
| `operations describe` | Full | `--region` |  |  |
| `operations list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `regions describe` | Full |  |  |  |
| `regions list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `zones list` | Partial | `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` |  |

**Missing:** `acl-policies revisions describe`, `acl-policies revisions list`, `clusters add-cluster-endpoints`, `clusters detach`, `clusters detach-secondaries`, `clusters remove-cluster-endpoints`, `clusters switchover`, `instances get-auth-string`, `instances reschedule-maintenance`, `instances upgrade`

### gcloud resource-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `capabilities describe` | Full |  |  |  |
| `capabilities update` | Partial | `--enable` | `--update-mask` |  |
| `folders add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `folders create` | Partial | `--display-name`, `--folder`, `--organization` | `--async`, `--tags` |  |
| `folders delete` | Full |  |  |  |
| `folders describe` | Full |  |  |  |
| `folders get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `folders list` | Partial | `--filter`, `--folder`, `--limit`, `--organization`, `--page-size`, `--uri` | `--sort-by` | `--show-deleted` |
| `folders move` | Partial | `--folder`, `--organization` | `--async` |  |
| `folders remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `folders set-iam-policy` | Full |  |  |  |
| `folders undelete` | Full |  |  |  |
| `folders update` | Full | `--display-name` |  |  |
| `org-policies delete` | Full | `--folder`, `--organization` |  |  |
| `org-policies describe` | Full | `--effective`, `--folder`, `--organization` |  |  |
| `org-policies disable-enforce` | Full | `--folder`, `--organization` |  |  |
| `org-policies enable-enforce` | Full | `--folder`, `--organization` |  |  |
| `org-policies list` | Partial | `--filter`, `--folder`, `--limit`, `--organization`, `--page-size` | `--show-unset`, `--sort-by`, `--uri` |  |
| `org-policies set-policy` | Partial |  | `--folder`, `--organization` |  |
| `tags bindings create` | Partial | `--location`, `--parent`, `--tag-value` | `--async` | `--tag-value-namespaced-name` |
| `tags bindings delete` | Partial |  | `--async`, `--location`, `--parent`, `--tag-value` |  |
| `tags bindings list` | Partial | `--effective`, `--filter`, `--limit`, `--location`, `--page-size`, `--parent` | `--sort-by`, `--uri` |  |
| `tags keys create` | Partial | `--description`, `--parent` | `--allowed-values-regex`, `--async`, `--purpose`, `--purpose-data` |  |
| `tags keys delete` | Partial |  | `--async` |  |
| `tags keys describe` | Full |  |  |  |
| `tags keys list` | Partial | `--filter`, `--limit`, `--page-size`, `--parent` | `--sort-by`, `--uri` |  |
| `tags keys update` | Partial | `--description` | `--allowed-values-regex`, `--async` |  |
| `tags values create` | Partial | `--description`, `--parent` | `--async` |  |
| `tags values delete` | Partial |  | `--async` |  |
| `tags values describe` | Full |  |  |  |
| `tags values list` | Partial | `--filter`, `--limit`, `--page-size`, `--parent` | `--sort-by`, `--uri` |  |
| `tags values update` | Partial | `--description` | `--async` |  |

**Missing:** `boundaries create`, `boundaries delete`, `boundaries describe`, `boundaries list`, `boundaries update`, `boundary-configs describe`, `boundary-configs update`, `capability-configs create`, `capability-configs delete`, `capability-configs describe`, `capability-configs list`, `capability-configs update`, `folders get-ancestors-iam-policy`, `org-policies allow`, `org-policies deny`, `tags holds create`, `tags holds delete`, `tags holds list`, `tags keys add-iam-policy-binding`, `tags keys get-iam-policy`, `tags keys remove-iam-policy-binding`, `tags keys set-iam-policy`, `tags values add-iam-policy-binding`, `tags values get-iam-policy`, `tags values remove-iam-policy-binding`, `tags values set-iam-policy`

### gcloud run

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `deploy` | Partial | `--allow-unauthenticated`, `--args`, `--command`, `--concurrency`, `--cpu`, `--endpoint-mode`, `--image`, `--ingress`, `--labels`, `--max-instances`, `--memory`, `--min-instances`, `--port`, `--region`, `--scaling-concurrency-target`, `--scaling-cpu-target`, `--service-account`, `--set-env-vars`, `--timeout`, `--vpc-connector` | `--add-cloudsql-instances`, `--add-custom-audiences`, `--add-volume`, `--add-volume-mount`, `--async`, `--automatic-updates`, `--base-image`, `--binary-authorization`, `--breakglass`, `--build-env-vars-file`, `--build-service-account`, `--build-worker-pool`, `--clear-base-image`, `--clear-binary-authorization`, `--clear-build-env-vars`, `--clear-build-service-account`, `--clear-build-worker-pool`, `--clear-cloudsql-instances`, `--clear-custom-audiences`, `--clear-encryption-key-shutdown-hours`, `--clear-env-vars`, `--clear-key`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-post-key-revocation-action-type`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--clear-vpc-connector`, `--container`, `--cpu-boost`, `--cpu-throttling`, `--default-url`, `--depends-on`, `--deploy-health-check`, `--description`, `--encryption-key-shutdown-hours`, `--env-vars-file`, `--execution-environment`, `--function`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--iap`, `--invoker-iam-check`, `--key`, `--liveness-probe`, `--max`, `--min`, `--namespace`, `--network`, `--network-tags`, `--no-traffic`, `--post-key-revocation-action-type`, `--readiness-probe`, `--regions`, `--remove-build-env-vars`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-custom-audiences`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--revision-suffix`, `--scaling`, `--session-affinity`, `--set-build-env-vars`, `--set-cloudsql-instances`, `--set-custom-audiences`, `--set-secrets`, `--source`, `--startup-probe`, `--subnet`, `--tag`, `--update-build-env-vars`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--use-http2`, `--vpc-egress`, `--workdir` | `--env-vars`, `--no-allow-unauthenticated`, `--platform` |
| `domain-mappings create` | Partial |  | `--domain`, `--force-override`, `--namespace`, `--service` | `--config-file`, `--region` |
| `domain-mappings delete` | Partial |  | `--async`, `--domain`, `--namespace` | `--region` |
| `domain-mappings describe` | Partial |  | `--domain`, `--namespace` | `--region` |
| `domain-mappings list` | Partial | `--filter`, `--limit` | `--page-size`, `--sort-by`, `--uri` | `--region` |
| `jobs add-iam-policy-binding` | Full | `--endpoint-mode`, `--member`, `--region`, `--role` |  | `--condition-description`, `--condition-expression`, `--condition-title` |
| `jobs create` | Partial | `--endpoint-mode`, `--region` | `--add-volume`, `--add-volume-mount`, `--args`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-env-vars`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--command`, `--container`, `--cpu`, `--depends-on`, `--env-vars-file`, `--execute-now`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--image`, `--key`, `--labels`, `--max-retries`, `--memory`, `--network`, `--network-tags`, `--parallelism`, `--remove-env-vars`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--service-account`, `--set-cloudsql-instances`, `--set-env-vars`, `--set-secrets`, `--startup-probe`, `--subnet`, `--task-timeout`, `--tasks`, `--update-env-vars`, `--update-secrets`, `--vpc-connector`, `--vpc-egress`, `--wait`, `--workdir` | `--config-file` |
| `jobs delete` | Partial | `--endpoint-mode`, `--region` | `--async` |  |
| `jobs deploy` | Partial | `--args`, `--command`, `--cpu`, `--endpoint-mode`, `--image`, `--max-retries`, `--memory`, `--parallelism`, `--region`, `--service-account`, `--task-timeout`, `--vpc-connector` | `--add-volume`, `--add-volume-mount`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-env-vars`, `--clear-network`, `--clear-network-tags`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--container`, `--depends-on`, `--env-vars-file`, `--execute-now`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--key`, `--labels`, `--network`, `--network-tags`, `--remove-containers`, `--remove-env-vars`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--set-cloudsql-instances`, `--set-env-vars`, `--set-secrets`, `--source`, `--startup-probe`, `--subnet`, `--tasks`, `--update-env-vars`, `--update-secrets`, `--vpc-egress`, `--wait`, `--workdir` | `--env-vars`, `--task-count` |
| `jobs describe` | Full | `--endpoint-mode`, `--region` |  |  |
| `jobs execute` | Partial | `--endpoint-mode`, `--region`, `--wait` | `--args`, `--async`, `--container`, `--task-timeout`, `--tasks`, `--update-env-vars` |  |
| `jobs executions cancel` | Partial | `--endpoint-mode`, `--region` | `--async` | `--job` |
| `jobs executions delete` | Partial | `--endpoint-mode`, `--region` | `--async` | `--job` |
| `jobs executions describe` | Full | `--endpoint-mode`, `--region` |  | `--job` |
| `jobs executions list` | Partial | `--endpoint-mode`, `--filter`, `--job`, `--limit`, `--page-size`, `--region` | `--sort-by`, `--uri` |  |
| `jobs get-iam-policy` | Partial | `--endpoint-mode`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `jobs list` | Partial | `--endpoint-mode`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--show-deleted` |
| `jobs remove-iam-policy-binding` | Full | `--endpoint-mode`, `--member`, `--region`, `--role` |  | `--all`, `--condition-description`, `--condition-expression`, `--condition-title` |
| `jobs replace` | Partial | `--endpoint-mode`, `--region` | `--async` | `--config-file` |
| `jobs set-iam-policy` | Full | `--endpoint-mode`, `--region` |  |  |
| `jobs update` | Partial | `--endpoint-mode`, `--region` | `--add-cloudsql-instances`, `--add-volume`, `--add-volume-mount`, `--args`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-binary-authorization`, `--clear-cloudsql-instances`, `--clear-env-vars`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--clear-vpc-connector`, `--command`, `--container`, `--cpu`, `--depends-on`, `--env-vars-file`, `--execute-now`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--image`, `--key`, `--labels`, `--max-retries`, `--memory`, `--network`, `--network-tags`, `--parallelism`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--service-account`, `--set-cloudsql-instances`, `--set-env-vars`, `--set-secrets`, `--startup-probe`, `--subnet`, `--task-timeout`, `--tasks`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--vpc-connector`, `--vpc-egress`, `--wait`, `--workdir` | `--config-file`, `--update-mask` |
| `multi-region-services delete` | Partial | `--region` | `--async`, `--namespace` |  |
| `multi-region-services describe` | Partial | `--region` | `--namespace` |  |
| `multi-region-services list` | Partial | `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` |  |
| `multi-region-services replace` | Partial | `--region` | `--async`, `--dry-run`, `--regions` | `--config-file` |
| `multi-region-services update` | Partial | `--region` | `--add-cloudsql-instances`, `--add-custom-audiences`, `--add-volume`, `--add-volume-mount`, `--args`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-binary-authorization`, `--clear-cloudsql-instances`, `--clear-custom-audiences`, `--clear-encryption-key-shutdown-hours`, `--clear-env-vars`, `--clear-key`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-post-key-revocation-action-type`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--clear-vpc-connector`, `--command`, `--concurrency`, `--container`, `--cpu`, `--cpu-boost`, `--cpu-throttling`, `--default-url`, `--depends-on`, `--deploy-health-check`, `--encryption-key-shutdown-hours`, `--env-vars-file`, `--execution-environment`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--iap`, `--image`, `--ingress`, `--invoker-iam-check`, `--key`, `--labels`, `--liveness-probe`, `--max`, `--max-instances`, `--memory`, `--min`, `--min-instances`, `--namespace`, `--network`, `--network-tags`, `--no-traffic`, `--port`, `--post-key-revocation-action-type`, `--readiness-probe`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-custom-audiences`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--revision-suffix`, `--scaling`, `--scaling-concurrency-target`, `--scaling-cpu-target`, `--service-account`, `--session-affinity`, `--set-cloudsql-instances`, `--set-custom-audiences`, `--set-env-vars`, `--set-secrets`, `--startup-probe`, `--subnet`, `--tag`, `--timeout`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--use-http2`, `--vpc-connector`, `--vpc-egress`, `--workdir` | `--config-file`, `--update-mask` |
| `regions list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `revisions delete` | Partial | `--endpoint-mode`, `--region` | `--async`, `--namespace` | `--service` |
| `revisions describe` | Partial | `--endpoint-mode`, `--region` | `--namespace` | `--service` |
| `revisions list` | Partial | `--endpoint-mode`, `--filter`, `--page-size`, `--region`, `--service` | `--limit`, `--sort-by`, `--uri` | `--show-deleted` |
| `services add-iam-policy-binding` | Partial | `--endpoint-mode`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `services delete` | Partial | `--endpoint-mode`, `--region` | `--async`, `--namespace` |  |
| `services describe` | Partial | `--endpoint-mode`, `--region` | `--namespace` |  |
| `services get-iam-policy` | Partial | `--endpoint-mode`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `services list` | Partial | `--endpoint-mode`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--show-deleted` |
| `services proxy` | Partial | `--endpoint-mode`, `--port`, `--region` | `--namespace`, `--tag`, `--token` | `--bind` |
| `services remove-iam-policy-binding` | Partial | `--all`, `--endpoint-mode`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `services replace` | Partial | `--endpoint-mode`, `--region` | `--async`, `--dry-run` | `--config-file` |
| `services set-iam-policy` | Full | `--endpoint-mode`, `--region` |  |  |
| `services update` | Partial | `--endpoint-mode`, `--region` | `--add-cloudsql-instances`, `--add-custom-audiences`, `--add-volume`, `--add-volume-mount`, `--args`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-binary-authorization`, `--clear-cloudsql-instances`, `--clear-custom-audiences`, `--clear-encryption-key-shutdown-hours`, `--clear-env-vars`, `--clear-key`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-post-key-revocation-action-type`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--clear-vpc-connector`, `--command`, `--concurrency`, `--container`, `--cpu`, `--cpu-boost`, `--cpu-throttling`, `--default-url`, `--depends-on`, `--deploy-health-check`, `--encryption-key-shutdown-hours`, `--env-vars-file`, `--execution-environment`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--iap`, `--image`, `--ingress`, `--invoker-iam-check`, `--key`, `--labels`, `--liveness-probe`, `--max`, `--max-instances`, `--memory`, `--min`, `--min-instances`, `--namespace`, `--network`, `--network-tags`, `--no-traffic`, `--port`, `--post-key-revocation-action-type`, `--readiness-probe`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-custom-audiences`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--revision-suffix`, `--scaling`, `--scaling-concurrency-target`, `--scaling-cpu-target`, `--service-account`, `--session-affinity`, `--set-cloudsql-instances`, `--set-custom-audiences`, `--set-env-vars`, `--set-secrets`, `--startup-probe`, `--subnet`, `--tag`, `--timeout`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--use-http2`, `--vpc-connector`, `--vpc-egress`, `--workdir` | `--config-file`, `--update-mask` |
| `services update-traffic` | Partial | `--endpoint-mode`, `--region`, `--to-latest`, `--to-revisions` | `--async`, `--clear-tags`, `--namespace`, `--remove-tags`, `--set-tags`, `--to-tags`, `--update-tags` |  |
| `worker-pools add-iam-policy-binding` | Partial | `--endpoint-mode`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `worker-pools delete` | Partial | `--endpoint-mode`, `--region` | `--async` |  |
| `worker-pools deploy` | Partial | `--args`, `--clear-vpc-connector`, `--command`, `--cpu`, `--endpoint-mode`, `--image`, `--memory`, `--region`, `--service-account`, `--vpc-connector` | `--add-cloudsql-instances`, `--add-volume`, `--add-volume-mount`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-binary-authorization`, `--clear-cloudsql-instances`, `--clear-encryption-key-shutdown-hours`, `--clear-env-vars`, `--clear-key`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-post-key-revocation-action-type`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--container`, `--depends-on`, `--description`, `--encryption-key-shutdown-hours`, `--env-vars-file`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--instances`, `--key`, `--labels`, `--network`, `--network-tags`, `--no-promote`, `--post-key-revocation-action-type`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--revision-suffix`, `--set-cloudsql-instances`, `--set-env-vars`, `--set-secrets`, `--source`, `--subnet`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--vpc-egress`, `--workdir` | `--env-vars` |
| `worker-pools describe` | Full | `--endpoint-mode`, `--region` |  |  |
| `worker-pools get-iam-policy` | Partial | `--endpoint-mode`, `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by` |  |
| `worker-pools list` | Partial | `--endpoint-mode`, `--filter`, `--page-size`, `--region` | `--limit`, `--sort-by`, `--uri` | `--show-deleted` |
| `worker-pools remove-iam-policy-binding` | Partial | `--all`, `--endpoint-mode`, `--member`, `--region`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `worker-pools replace` | Partial | `--endpoint-mode` | `--async`, `--dry-run` | `--config-file`, `--region` |
| `worker-pools revisions delete` | Partial | `--endpoint-mode`, `--region`, `--worker-pool` | `--async` |  |
| `worker-pools revisions describe` | Full | `--endpoint-mode`, `--region` |  | `--worker-pool` |
| `worker-pools revisions list` | Partial | `--endpoint-mode`, `--filter`, `--page-size`, `--region`, `--worker-pool` | `--limit`, `--sort-by`, `--uri` | `--show-deleted` |
| `worker-pools set-iam-policy` | Full | `--endpoint-mode`, `--region` |  |  |
| `worker-pools update` | Partial | `--endpoint-mode`, `--region` | `--add-cloudsql-instances`, `--add-volume`, `--add-volume-mount`, `--args`, `--async`, `--binary-authorization`, `--breakglass`, `--clear-binary-authorization`, `--clear-cloudsql-instances`, `--clear-encryption-key-shutdown-hours`, `--clear-env-vars`, `--clear-key`, `--clear-labels`, `--clear-network`, `--clear-network-tags`, `--clear-post-key-revocation-action-type`, `--clear-secrets`, `--clear-volume-mounts`, `--clear-volumes`, `--clear-vpc-connector`, `--command`, `--container`, `--cpu`, `--depends-on`, `--description`, `--encryption-key-shutdown-hours`, `--env-vars-file`, `--gpu`, `--gpu-type`, `--gpu-zonal-redundancy`, `--image`, `--instances`, `--key`, `--labels`, `--memory`, `--network`, `--network-tags`, `--no-promote`, `--post-key-revocation-action-type`, `--remove-cloudsql-instances`, `--remove-containers`, `--remove-env-vars`, `--remove-labels`, `--remove-secrets`, `--remove-volume`, `--remove-volume-mount`, `--revision-suffix`, `--service-account`, `--set-cloudsql-instances`, `--set-env-vars`, `--set-secrets`, `--subnet`, `--update-env-vars`, `--update-labels`, `--update-secrets`, `--vpc-connector`, `--vpc-egress`, `--workdir` | `--config-file`, `--update-mask` |
| `worker-pools update-instance-split` | Partial | `--endpoint-mode`, `--region`, `--to-latest`, `--to-revisions` | `--async`, `--breakglass` |  |

**Missing:** `compose up`, `jobs executions describe-latest`, `jobs executions tasks describe`, `jobs executions tasks list`, `jobs logs read`, `services logs read`, `worker-pools logs read`, `worker-pools logs tail`

### gcloud scc

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `assets describe` | Full | `--asset`, `--resource-name` |  | `--folder`, `--organization` |
| `assets group` | Partial | `--filter`, `--group-by`, `--page-size` | `--compare-duration`, `--page-token`, `--read-time` | `--folder`, `--organization` |
| `assets list` | Partial | `--compare-duration`, `--field-mask`, `--filter`, `--order-by`, `--page-size`, `--read-time` | `--limit`, `--page-token`, `--sort-by` | `--folder`, `--organization` |
| `assets run-discovery` | Full |  |  | `--folder`, `--organization` |
| `bqexports create` | Partial | `--filter`, `--folder`, `--organization` | `--dataset`, `--deletion-notifications-enabled`, `--description`, `--location` | `--config-file` |
| `bqexports delete` | Partial | `--folder`, `--organization` | `--location` |  |
| `bqexports list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--location`, `--sort-by` |  |
| `bqexports update` | Partial | `--filter`, `--folder`, `--organization`, `--update-mask` | `--dataset`, `--deletion-notifications-enabled`, `--description`, `--location` | `--config-file` |
| `custom-modules sha create` | Partial | `--folder`, `--organization` | `--custom-config-from-file`, `--display-name`, `--enablement-state` | `--config-file` |
| `custom-modules sha delete` | Full | `--folder`, `--organization` |  |  |
| `custom-modules sha list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `custom-modules sha list-descendant` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `custom-modules sha list-effective` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `custom-modules sha update` | Partial | `--folder`, `--organization`, `--update-mask` | `--custom-config-from-file`, `--enablement-state` | `--config-file` |
| `findings bulk-mute` | Full | `--filter`, `--folder`, `--location`, `--mute-state`, `--organization` |  |  |
| `findings create` | Partial | `--organization`, `--source` | `--category`, `--event-time`, `--external-uri`, `--location`, `--resource-name`, `--source-properties`, `--state` | `--config-file`, `--folder` |
| `findings export-to-bigquery` | Full | `--dataset`, `--location`, `--source` |  | `--folder`, `--organization` |
| `findings group` | Partial | `--compare-duration`, `--filter`, `--group-by`, `--page-size`, `--read-time`, `--source` | `--location`, `--page-token` | `--folder`, `--organization` |
| `findings list` | Partial | `--compare-duration`, `--field-mask`, `--filter`, `--folder`, `--location`, `--order-by`, `--organization`, `--page-size`, `--read-time`, `--source` | `--limit`, `--page-token`, `--sort-by` |  |
| `findings list-marks` | Partial | `--filter`, `--folder`, `--organization`, `--source` | `--limit`, `--location`, `--page-size`, `--page-token`, `--read-time`, `--sort-by` |  |
| `findings set-mute` | Partial | `--folder`, `--mute`, `--organization`, `--source` | `--location` |  |
| `findings update` | Partial | `--folder`, `--organization`, `--source`, `--update-mask` | `--event-time`, `--external-uri`, `--location`, `--source-properties`, `--state` | `--config-file` |
| `findings update-marks` | Partial | `--folder`, `--organization`, `--source`, `--update-mask` | `--location`, `--security-marks`, `--start-time` | `--config-file` |
| `iac-validation-reports create` | Partial |  | `--async`, `--tf-plan-file` | `--config-file`, `--location`, `--organization` |
| `iac-validation-reports describe` | Full | `--location`, `--organization` |  |  |
| `iac-validation-reports list` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `manage services describe` | Full | `--filter-modules`, `--folder`, `--organization`, `--parent` |  |  |
| `manage services list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size`, `--parent` | `--limit`, `--sort-by` |  |
| `manage services update` | Full | `--enablement-state`, `--folder`, `--module-config-file`, `--organization`, `--parent`, `--validate-only` |  |  |
| `muteconfigs create` | Partial | `--filter`, `--folder`, `--organization` | `--description`, `--expiry-time`, `--location`, `--type` | `--config-file` |
| `muteconfigs delete` | Partial | `--folder`, `--organization` | `--location` |  |
| `muteconfigs list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--location`, `--sort-by` |  |
| `muteconfigs update` | Partial | `--filter`, `--folder`, `--organization`, `--update-mask` | `--description`, `--expiry-time`, `--location` | `--config-file` |
| `notifications create` | Partial | `--filter`, `--folder`, `--organization` | `--deletion-notifications-enabled`, `--description`, `--location`, `--pubsub-topic` | `--config-file` |
| `notifications delete` | Partial | `--folder`, `--organization` | `--location` |  |
| `notifications describe` | Partial | `--folder`, `--organization` | `--location` |  |
| `notifications list` | Partial | `--filter`, `--folder`, `--organization`, `--page-size` | `--limit`, `--location`, `--sort-by` |  |
| `notifications update` | Partial | `--filter`, `--folder`, `--organization` | `--deletion-notifications-enabled`, `--description`, `--location`, `--pubsub-topic` | `--config-file`, `--update-mask` |
| `operations describe` | Full | `--organization` |  |  |
| `posture-deployments create` | Partial | `--async`, `--location`, `--organization` | `--description`, `--posture-name`, `--posture-revision-id`, `--target-resource` | `--config-file` |
| `posture-deployments delete` | Partial | `--async`, `--location`, `--organization` | `--etag` |  |
| `posture-deployments describe` | Full | `--location`, `--organization` |  |  |
| `posture-deployments list` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `posture-deployments update` | Partial | `--async`, `--location`, `--organization`, `--update-mask` | `--description`, `--etag`, `--posture-id`, `--posture-revision-id` | `--config-file` |
| `posture-operations describe` | Full |  |  | `--location`, `--organization` |
| `posture-templates describe` | Full | `--location`, `--organization`, `--revision-id` |  |  |
| `posture-templates list` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `postures create` | Partial | `--async`, `--location`, `--organization` | `--posture-from-file` | `--config-file` |
| `postures delete` | Full | `--async`, `--etag`, `--location`, `--organization` |  |  |
| `postures describe` | Full | `--location`, `--organization`, `--revision-id` |  |  |
| `postures extract` | Full | `--async`, `--location`, `--organization`, `--workload` |  |  |
| `postures list` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `postures list-revisions` | Partial | `--filter`, `--location`, `--organization`, `--page-size` | `--limit`, `--sort-by` |  |
| `postures update` | Partial | `--async`, `--location`, `--organization`, `--revision-id`, `--update-mask` | `--posture-from-file` | `--config-file` |
| `sources describe` | Partial |  | `--source`, `--source-display-name` | `--folder`, `--organization` |
| `sources list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` | `--folder`, `--organization` |

**Missing:** `assets get-parent`, `assets get-project`, `assets list-marks`, `assets update-marks`, `bqexports get`, `custom-modules sha get`, `custom-modules sha get-effective`, `custom-modules sha simulate`, `manage custom-modules etd create`, `manage custom-modules etd delete`, `manage custom-modules etd describe`, `manage custom-modules etd describe-effective`, `manage custom-modules etd list`, `manage custom-modules etd list-descendant`, `manage custom-modules etd list-effective`, `manage custom-modules etd update`, `manage custom-modules etd validate`, `manage custom-modules sha create`, `manage custom-modules sha delete`, `manage custom-modules sha describe`, `manage custom-modules sha describe-effective`, `manage custom-modules sha list`, `manage custom-modules sha list-descendant`, `manage custom-modules sha list-effective`, `manage custom-modules sha simulate`, `manage custom-modules sha update`, `muteconfigs get`

### gcloud scheduler

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `cmek-config describe` | Full | `--location` |  |  |
| `cmek-config update` | Partial | `--location` | `--clear-kms-key`, `--kms-key-name`, `--kms-keyring`, `--kms-project` | `--clear`, `--kms-key` |
| `jobs create http` | Partial | `--attempt-deadline`, `--description`, `--headers`, `--http-method`, `--location`, `--schedule`, `--time-zone`, `--uri` | `--max-backoff`, `--max-doublings`, `--max-retry-attempts`, `--max-retry-duration`, `--message-body`, `--message-body-from-file`, `--min-backoff`, `--oauth-service-account-email`, `--oauth-token-scope`, `--oidc-service-account-email`, `--oidc-token-audience` | `--body` |
| `jobs create pubsub` | Partial | `--attributes`, `--description`, `--location`, `--message-body`, `--schedule`, `--time-zone`, `--topic` | `--max-backoff`, `--max-doublings`, `--max-retry-attempts`, `--max-retry-duration`, `--message-body-from-file`, `--min-backoff` | `--attempt-deadline` |
| `jobs delete` | Full | `--location` |  |  |
| `jobs describe` | Full | `--location` |  |  |
| `jobs list` | Partial | `--filter`, `--location`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `jobs pause` | Full | `--location` |  |  |
| `jobs resume` | Full | `--location` |  |  |
| `jobs run` | Full | `--location` |  |  |
| `jobs update http` | Partial | `--attempt-deadline`, `--description`, `--http-method`, `--location`, `--schedule`, `--time-zone`, `--uri` | `--clear-auth-token`, `--clear-headers`, `--clear-max-backoff`, `--clear-max-doublings`, `--clear-max-retry-attempts`, `--clear-max-retry-duration`, `--clear-message-body`, `--clear-min-backoff`, `--clear-time-zone`, `--max-backoff`, `--max-doublings`, `--max-retry-attempts`, `--max-retry-duration`, `--message-body`, `--message-body-from-file`, `--min-backoff`, `--oauth-service-account-email`, `--oauth-token-scope`, `--oidc-service-account-email`, `--oidc-token-audience`, `--remove-headers`, `--update-headers` | `--body`, `--headers` |
| `jobs update pubsub` | Partial | `--description`, `--location`, `--message-body`, `--schedule`, `--time-zone`, `--topic` | `--clear-attributes`, `--clear-max-backoff`, `--clear-max-doublings`, `--clear-max-retry-attempts`, `--clear-max-retry-duration`, `--clear-min-backoff`, `--clear-time-zone`, `--max-backoff`, `--max-doublings`, `--max-retry-attempts`, `--max-retry-duration`, `--message-body-from-file`, `--min-backoff`, `--remove-attributes`, `--update-attributes` | `--attempt-deadline`, `--attributes` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `operations describe` | Partial |  | `--name` | `--location` |

**Missing:** `jobs create app-engine`, `jobs update app-engine`

### gcloud secrets

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `add-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--condition`, `--condition-from-file` |  |
| `create` | Partial | `--data-file`, `--expire-time`, `--labels`, `--location`, `--locations`, `--replication-policy`, `--secret-type`, `--ttl` | `--kms-key-name`, `--next-rotation-time`, `--regional-kms-key-name`, `--replication-policy-file`, `--rotation-period`, `--set-annotations`, `--tags`, `--topics`, `--version-destroy-ttl` |  |
| `delete` | Full | `--etag`, `--location` |  |  |
| `describe` | Full | `--location` |  |  |
| `enable-managed-rotation` | Full | `--instance-id`, `--location`, `--password`, `--username` |  |  |
| `get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `list` | Partial | `--filter`, `--location`, `--uri` | `--limit`, `--page-size`, `--sort-by` |  |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `remove-iam-policy-binding` | Partial | `--location`, `--member`, `--role` | `--all`, `--condition`, `--condition-from-file` |  |
| `replication get` | Full |  |  | `--location` |
| `replication set` | Partial |  | `--replication-policy-file` | `--config-file`, `--location` |
| `replication update` | Partial | `--location` | `--remove-cmek`, `--set-kms-key` | `--config-file`, `--update-mask` |
| `rotate-secret` | Full | `--location` |  |  |
| `set-iam-policy` | Full | `--location` |  |  |
| `update` | Partial | `--clear-labels`, `--expire-time`, `--location`, `--next-rotation-time`, `--remove-expiration`, `--remove-labels`, `--rotation-period`, `--ttl`, `--update-labels` | `--add-topics`, `--clear-annotations`, `--clear-topics`, `--clear-version-aliases`, `--etag`, `--regional-kms-key-name`, `--remove-annotations`, `--remove-next-rotation-time`, `--remove-regional-kms-key-name`, `--remove-rotation-period`, `--remove-rotation-schedule`, `--remove-topics`, `--remove-version-aliases`, `--remove-version-destroy-ttl`, `--update-annotations`, `--update-version-aliases`, `--version-destroy-ttl` |  |
| `versions access` | Full | `--location`, `--out-file`, `--secret` |  |  |
| `versions add` | Full | `--data-file`, `--location` |  |  |
| `versions describe` | Full | `--location`, `--secret` |  |  |
| `versions destroy` | Partial | `--location`, `--secret` | `--etag` |  |
| `versions disable` | Partial | `--location`, `--secret` | `--etag` |  |
| `versions enable` | Partial | `--location`, `--secret` | `--etag` |  |
| `versions list` | Partial | `--filter`, `--location`, `--uri` | `--limit`, `--page-size`, `--sort-by` | `--secret` |

### gcloud service-directory

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `endpoints create` | Partial | `--location`, `--namespace`, `--service` | `--address`, `--annotations`, `--network`, `--port` | `--config-file` |
| `endpoints delete` | Full | `--location`, `--namespace`, `--service` |  |  |
| `endpoints describe` | Full | `--location`, `--namespace`, `--service` |  |  |
| `endpoints list` | Partial | `--filter`, `--location`, `--namespace`, `--service` | `--page-size`, `--sort-by` |  |
| `endpoints update` | Partial | `--location`, `--namespace`, `--service` | `--address`, `--annotations`, `--port` | `--config-file`, `--update-mask` |
| `locations describe` | Full |  |  |  |
| `locations list` | Full |  |  |  |
| `namespaces add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `namespaces create` | Partial | `--location` | `--labels` | `--config-file` |
| `namespaces delete` | Full | `--location` |  |  |
| `namespaces describe` | Full | `--location` |  |  |
| `namespaces get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `namespaces list` | Partial | `--filter`, `--location` | `--page-size`, `--sort-by` |  |
| `namespaces remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `namespaces set-iam-policy` | Full | `--location` |  |  |
| `namespaces update` | Partial | `--location` | `--labels` | `--config-file`, `--update-mask` |
| `services create` | Partial | `--location`, `--namespace` | `--annotations` | `--config-file` |
| `services delete` | Full | `--location`, `--namespace` |  |  |
| `services describe` | Full | `--location`, `--namespace` |  |  |
| `services list` | Partial | `--filter`, `--location`, `--namespace` | `--page-size`, `--sort-by` |  |
| `services resolve` | Partial | `--location`, `--namespace` | `--endpoint-filter`, `--max-endpoints` |  |
| `services update` | Partial | `--location`, `--namespace` | `--annotations` | `--config-file`, `--update-mask` |

**Missing:** `services add-iam-policy-binding`, `services get-iam-policy`, `services remove-iam-policy-binding`, `services set-iam-policy`

### gcloud service-extensions

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `authz-extensions delete` | Partial | `--location` | `--async` |  |
| `authz-extensions describe` | Full | `--location` |  |  |
| `authz-extensions import` | Partial | `--location`, `--source` | `--async` |  |
| `authz-extensions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `lb-edge-extensions delete` | Partial | `--location` | `--async` |  |
| `lb-edge-extensions describe` | Full | `--location` |  |  |
| `lb-edge-extensions import` | Partial | `--location`, `--source` | `--async` |  |
| `lb-edge-extensions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `lb-route-extensions delete` | Partial | `--location` | `--async` |  |
| `lb-route-extensions describe` | Full | `--location` |  |  |
| `lb-route-extensions import` | Partial | `--location`, `--source` | `--async` |  |
| `lb-route-extensions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `lb-traffic-extensions delete` | Partial | `--location` | `--async` |  |
| `lb-traffic-extensions describe` | Full | `--location` |  |  |
| `lb-traffic-extensions import` | Partial | `--location`, `--source` | `--async` |  |
| `lb-traffic-extensions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `wasm-plugin-versions create` | Partial | `--location` | `--async`, `--description`, `--image`, `--labels`, `--plugin-config`, `--plugin-config-file`, `--plugin-config-uri`, `--wasm-plugin` | `--config-file`, `--plugin` |
| `wasm-plugin-versions delete` | Partial | `--location` | `--async`, `--wasm-plugin` | `--plugin` |
| `wasm-plugin-versions describe` | Partial | `--location` | `--wasm-plugin` | `--plugin` |
| `wasm-plugin-versions list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri`, `--wasm-plugin` | `--plugin` |
| `wasm-plugins delete` | Partial | `--location` | `--async` |  |
| `wasm-plugins describe` | Full | `--location` |  |  |
| `wasm-plugins list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |

**Missing:** `wasm-plugins create`, `wasm-plugins update`

### gcloud service-health

**Stub:** `events describe`, `events list`, `organization-events describe`, `organization-events list`, `organization-impacts describe`, `organization-impacts list`

### gcloud services

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `api-keys create` | Partial | `--allowed-application`, `--allowed-bundle-ids`, `--allowed-ips`, `--allowed-referrers`, `--annotations`, `--api-target`, `--display-name`, `--service-account` | `--async`, `--key-id` | `--allowed-application-sha1` |
| `api-keys delete` | Partial | `--check-existing-usage` | `--async`, `--location` | `--no-check-existing-usage` |
| `api-keys describe` | Partial |  | `--location` |  |
| `api-keys get-key-string` | Partial |  | `--location` |  |
| `api-keys list` | Partial | `--filter`, `--limit`, `--page-size`, `--show-deleted` | `--sort-by`, `--uri` |  |
| `api-keys lookup` | Full |  |  |  |
| `api-keys undelete` | Partial |  | `--async`, `--key-string`, `--location` |  |
| `api-keys update` | Partial | `--allowed-application`, `--allowed-bundle-ids`, `--allowed-ips`, `--allowed-referrers`, `--annotations`, `--api-target`, `--append`, `--check-existing-usage`, `--display-name` | `--async`, `--clear-annotations`, `--location` | `--allowed-application-sha1`, `--no-check-existing-usage`, `--service-account` |
| `disable` | Partial | `--force` | `--async` |  |
| `enable` | Partial |  | `--async` |  |
| `list` | Partial | `--available`, `--enabled`, `--filter`, `--limit`, `--page-size` | `--sort-by` |  |
| `operations describe` | Partial |  | `--full` |  |
| `operations wait` | Full |  |  | `--poll-interval` |
| `peered-dns-domains create` | Partial | `--dns-suffix`, `--network`, `--service` | `--async` |  |
| `peered-dns-domains delete` | Partial | `--network`, `--service` | `--async` |  |
| `peered-dns-domains list` | Full | `--network`, `--service` |  |  |
| `vpc-peerings connect` | Partial | `--network`, `--ranges`, `--service` | `--async` | `--force` |
| `vpc-peerings delete` | Partial | `--network`, `--service` | `--async` |  |
| `vpc-peerings disable-vpc-service-controls` | Partial | `--network`, `--service` | `--async` |  |
| `vpc-peerings enable-vpc-service-controls` | Partial | `--network`, `--service` | `--async` |  |
| `vpc-peerings get-vpc-service-controls` | Full | `--network`, `--service` |  |  |
| `vpc-peerings list` | Full | `--network`, `--service` |  |  |
| `vpc-peerings update` | Partial | `--force`, `--network`, `--ranges`, `--service` | `--async` |  |

**Missing:** `vpc-peerings operations describe`, `vpc-peerings operations wait`

### gcloud source

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `project-configs describe` | Full |  |  |  |
| `project-configs update` | Partial |  | `--add-topic`, `--disable-pushblock`, `--enable-pushblock`, `--message-format`, `--remove-topic`, `--service-account`, `--topic-project`, `--update-topic` | `--config-file`, `--update-mask` |
| `repos create` | Full |  |  | `--config-file` |
| `repos delete` | Partial |  | `--force` |  |
| `repos describe` | Full |  |  |  |
| `repos get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `repos list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` |  |
| `repos set-iam-policy` | Full |  |  |  |
| `repos update` | Partial |  | `--add-topic`, `--message-format`, `--remove-topic`, `--service-account`, `--topic-project`, `--update-topic` | `--config-file`, `--update-mask` |

**Missing:** `repos clone`

### gcloud source-manager

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `branch-rules create` | Partial | `--allow-stale-reviews`, `--async`, `--disabled`, `--include-pattern`, `--minimum-approvals-count`, `--minimum-reviews-count`, `--region`, `--repository`, `--require-code-owner-approval`, `--require-comments-resolved`, `--require-linear-history`, `--require-pull-request` | `--endpoint-mode` |  |
| `branch-rules delete` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `branch-rules describe` | Partial | `--region`, `--repository` | `--endpoint-mode` |  |
| `branch-rules list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `branch-rules update` | Partial | `--allow-stale-reviews`, `--async`, `--disabled`, `--include-pattern`, `--minimum-approvals-count`, `--minimum-reviews-count`, `--region`, `--repository`, `--require-code-owner-approval`, `--require-comments-resolved`, `--require-linear-history`, `--require-pull-request` | `--endpoint-mode` |  |
| `hooks create` | Partial | `--async`, `--disabled`, `--events`, `--region`, `--repository`, `--target-uri` | `--endpoint-mode` |  |
| `hooks delete` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `hooks describe` | Partial | `--region`, `--repository` | `--endpoint-mode` |  |
| `hooks list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `hooks update` | Partial | `--async`, `--disabled`, `--events`, `--region`, `--repository`, `--target-uri` | `--endpoint-mode` |  |
| `instances create` | Partial | `--kms-key`, `--region` | `--async`, `--ca-pool`, `--custom-hostname-api`, `--custom-hostname-git-http`, `--custom-hostname-git-ssh`, `--custom-hostname-html`, `--enable-workforce-identity-federation`, `--endpoint-mode`, `--is-private`, `--max-wait`, `--psc-allowed-projects` | `--config-from-file` |
| `instances delete` | Partial | `--region` | `--async`, `--endpoint-mode`, `--max-wait` |  |
| `instances describe` | Partial | `--region` | `--endpoint-mode` |  |
| `instances list` | Partial | `--filter`, `--limit`, `--page-size`, `--region` | `--endpoint-mode`, `--sort-by`, `--uri` | `--order-by` |
| `issues close` | Partial | `--async`, `--etag`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues comments create` | Partial | `--async`, `--body`, `--issue`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues comments delete` | Partial | `--async`, `--issue`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues comments describe` | Partial | `--issue`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues comments list` | Partial | `--filter`, `--issue`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `issues comments update` | Partial | `--async`, `--body`, `--issue`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues create` | Partial | `--async`, `--body`, `--region`, `--repository`, `--title` | `--endpoint-mode` |  |
| `issues delete` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues describe` | Partial | `--region`, `--repository` | `--endpoint-mode` |  |
| `issues list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `issues open` | Partial | `--async`, `--etag`, `--region`, `--repository` | `--endpoint-mode` |  |
| `issues update` | Partial | `--async`, `--body`, `--region`, `--repository`, `--title` | `--endpoint-mode` |  |
| `locations list` | Partial | `--filter`, `--limit`, `--page-size` | `--sort-by`, `--uri` |  |
| `operations describe` | Partial | `--region` | `--endpoint-mode` |  |
| `operations list` | Partial | `--filter`, `--limit`, `--page-size`, `--region` | `--endpoint-mode`, `--sort-by`, `--uri` |  |
| `pull-requests close` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments batch-create` | Partial | `--async`, `--comments-file`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments create` | Partial | `--async`, `--body`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments delete` | Partial | `--async`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments describe` | Partial | `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments list` | Partial | `--filter`, `--limit`, `--page-size`, `--pull-request`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `pull-requests comments resolve` | Partial | `--async`, `--auto-fill`, `--comments`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments unresolve` | Partial | `--async`, `--auto-fill`, `--comments`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests comments update` | Partial | `--async`, `--body`, `--pull-request`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests create` | Partial | `--async`, `--base-branch`, `--body`, `--head-branch`, `--region`, `--repository`, `--title` | `--endpoint-mode` |  |
| `pull-requests describe` | Partial | `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by`, `--uri` | `--endpoint-mode` |  |
| `pull-requests list-file-diffs` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--repository`, `--sort-by` | `--endpoint-mode` |  |
| `pull-requests merge` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests open` | Partial | `--async`, `--region`, `--repository` | `--endpoint-mode` |  |
| `pull-requests update` | Partial | `--async`, `--body`, `--region`, `--repository`, `--title` | `--endpoint-mode` |  |
| `repos add-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--endpoint-mode` |  |
| `repos create` | Partial | `--default-branch`, `--description`, `--enable-vulnerability-scanning`, `--instance`, `--region` | `--endpoint-mode`, `--gitignores`, `--license`, `--readme`, `--service-account` | `--no-enable-vulnerability-scanning` |
| `repos delete` | Partial | `--region` | `--allow-missing`, `--endpoint-mode` |  |
| `repos describe` | Partial | `--region` | `--endpoint-mode` |  |
| `repos get-iam-policy` | Partial | `--filter`, `--region` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by` |  |
| `repos list` | Partial | `--instance`, `--limit`, `--page-size`, `--region` | `--endpoint-mode` | `--order-by` |
| `repos remove-iam-policy-binding` | Partial | `--member`, `--region`, `--role` | `--endpoint-mode` |  |
| `repos set-iam-policy` | Partial | `--region` | `--endpoint-mode` |  |
| `repos update` | Partial | `--description`, `--enable-vulnerability-scanning`, `--region` | `--endpoint-mode`, `--service-account`, `--validate-only` | `--no-enable-vulnerability-scanning` |

**Missing:** `instances add-iam-policy-binding`, `instances get-iam-policy`, `instances remove-iam-policy-binding`, `instances set-iam-policy`

### gcloud spanner

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backup-schedules create` | Partial | `--database`, `--instance` | `--backup-type`, `--cron`, `--encryption-type`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--retention-duration` | `--config-file` |
| `backup-schedules delete` | Full | `--database`, `--instance` |  |  |
| `backup-schedules describe` | Full | `--database`, `--instance` |  |  |
| `backup-schedules get-iam-policy` | Partial | `--database`, `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by` |  |
| `backup-schedules list` | Partial | `--database`, `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `backup-schedules set-iam-policy` | Full | `--database`, `--instance` |  |  |
| `backup-schedules update` | Partial | `--database`, `--instance` | `--cron`, `--encryption-type`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--retention-duration` | `--config-file`, `--update-mask` |
| `backups add-iam-policy-binding` | Partial | `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `backups copy` | Partial | `--source-backup` | `--async`, `--destination-backup`, `--destination-instance`, `--encryption-type`, `--expiration-date`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--retention-period`, `--source-instance` | `--dest-backup-id`, `--expire-time`, `--instance` |
| `backups create` | Partial | `--database`, `--instance` | `--async`, `--encryption-type`, `--expiration-date`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--retention-period`, `--version-time` | `--config-file` |
| `backups delete` | Full | `--instance` |  |  |
| `backups describe` | Full | `--instance` |  |  |
| `backups get-iam-policy` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by` |  |
| `backups list` | Partial | `--filter`, `--instance`, `--page-size` | `--database`, `--limit`, `--sort-by` |  |
| `backups remove-iam-policy-binding` | Partial | `--all`, `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `backups set-iam-policy` | Full | `--instance` |  |  |
| `backups update-metadata` | Partial | `--instance` | `--expiration-date`, `--retention-period` | `--config-file`, `--update-mask` |
| `databases add-iam-policy-binding` | Partial | `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `databases change-quorum` | Partial | `--instance` | `--dual-region`, `--etag`, `--serving-location`, `--single-region` | `--config-file` |
| `databases create` | Partial | `--instance` | `--async`, `--database-dialect`, `--ddl`, `--ddl-file`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--proto-descriptors-file` | `--extra-statements` |
| `databases ddl describe` | Partial | `--filter`, `--instance` | `--include-proto-descriptors`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `databases ddl update` | Partial | `--ddl-file`, `--instance` | `--async`, `--ddl`, `--proto-descriptors-file` | `--statement` |
| `databases delete` | Full | `--instance` |  |  |
| `databases describe` | Full | `--instance` |  |  |
| `databases execute-sql` | Partial | `--instance`, `--sql` | `--database-role`, `--enable-partitioned-dml`, `--priority`, `--query-mode`, `--read-timestamp`, `--strong`, `--timeout` |  |
| `databases get-iam-policy` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by` |  |
| `databases list` | Partial | `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `databases remove-iam-policy-binding` | Partial | `--all`, `--instance`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `databases restore` | Partial | `--source-backup` | `--async`, `--destination-database`, `--destination-instance`, `--encryption-type`, `--kms-key`, `--kms-keyring`, `--kms-keys`, `--kms-location`, `--kms-project`, `--source-instance` | `--instance` |
| `databases roles list` | Partial | `--database`, `--filter`, `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `databases sessions delete` | Full | `--database`, `--instance` |  |  |
| `databases sessions list` | Partial | `--database`, `--filter`, `--instance`, `--page-size` | `--limit`, `--server-filter`, `--sort-by`, `--uri` |  |
| `databases set-iam-policy` | Full | `--instance` |  |  |
| `databases splits add` | Partial | `--instance` | `--initiator`, `--split-expiration-date`, `--splits-file` | `--config-file` |
| `databases update` | Full | `--async`, `--clear-kms-keys`, `--enable-drop-protection`, `--instance`, `--kms-keys` |  | `--config-file`, `--no-enable-drop-protection`, `--update-mask` |
| `instance-configs create` | Partial |  | `--add-replicas`, `--async`, `--base-config`, `--clone-config`, `--display-name`, `--etag`, `--labels`, `--replicas`, `--skip-replicas`, `--validate-only` | `--config-file` |
| `instance-configs delete` | Partial |  | `--etag`, `--validate-only` |  |
| `instance-configs describe` | Full |  |  |  |
| `instance-configs list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instance-configs update` | Partial |  | `--async`, `--clear-labels`, `--display-name`, `--etag`, `--remove-labels`, `--update-labels`, `--validate-only` | `--config-file`, `--update-mask` |
| `instance-partitions create` | Partial | `--instance` | `--async`, `--autoscaling-high-priority-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-max-processing-units`, `--autoscaling-min-nodes`, `--autoscaling-min-processing-units`, `--autoscaling-storage-target`, `--autoscaling-total-cpu-target`, `--config`, `--description`, `--nodes`, `--processing-units` | `--config-file` |
| `instance-partitions delete` | Full | `--instance` |  |  |
| `instance-partitions describe` | Full | `--instance` |  |  |
| `instance-partitions list` | Partial | `--instance`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instance-partitions update` | Partial | `--instance` | `--async`, `--autoscaling-high-priority-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-max-processing-units`, `--autoscaling-min-nodes`, `--autoscaling-min-processing-units`, `--autoscaling-storage-target`, `--autoscaling-total-cpu-target`, `--description`, `--nodes`, `--processing-units` | `--config-file`, `--update-mask` |
| `instances add-iam-policy-binding` | Partial | `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `instances create` | Partial | `--config`, `--labels`, `--nodes`, `--processing-units` | `--asymmetric-autoscaling-option`, `--async`, `--autoscaling-high-priority-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-max-processing-units`, `--autoscaling-min-nodes`, `--autoscaling-min-processing-units`, `--autoscaling-storage-target`, `--autoscaling-total-cpu-target`, `--default-backup-schedule-type`, `--description`, `--disable-downscaling`, `--edition`, `--expire-behavior`, `--instance-type` | `--config-file`, `--display-name` |
| `instances delete` | Full |  |  |  |
| `instances describe` | Full |  |  |  |
| `instances get-iam-policy` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by` |  |
| `instances get-locations` | Partial |  | `--verbose` |  |
| `instances list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `instances move` | Partial | `--target-config` | `--target-database-move-configs` |  |
| `instances remove-iam-policy-binding` | Partial | `--all`, `--member`, `--role` | `--condition`, `--condition-from-file` | `--condition-description`, `--condition-expression`, `--condition-title` |
| `instances set-iam-policy` | Full |  |  |  |
| `instances update` | Partial | `--clear-labels`, `--nodes`, `--processing-units`, `--remove-labels`, `--update-labels` | `--asymmetric-autoscaling-option`, `--async`, `--autoscaling-high-priority-cpu-target`, `--autoscaling-max-nodes`, `--autoscaling-max-processing-units`, `--autoscaling-min-nodes`, `--autoscaling-min-processing-units`, `--autoscaling-storage-target`, `--autoscaling-total-cpu-target`, `--clear-asymmetric-autoscaling-option`, `--default-backup-schedule-type`, `--description`, `--disable-downscaling`, `--edition`, `--expire-behavior`, `--instance-type` | `--config-file`, `--display-name`, `--update-mask` |
| `operations cancel` | Partial | `--backup`, `--database`, `--instance` | `--instance-config`, `--instance-partition` |  |
| `operations describe` | Partial | `--backup`, `--database`, `--instance` | `--instance-config`, `--instance-partition` |  |
| `operations list` | Partial | `--backup`, `--database`, `--filter`, `--instance`, `--page-size` | `--instance-config`, `--instance-partition`, `--limit`, `--sort-by`, `--type`, `--uri` |  |
| `rows delete` | Full | `--database`, `--instance`, `--keys`, `--table` |  |  |
| `rows insert` | Full | `--data`, `--database`, `--instance`, `--table` |  |  |
| `rows update` | Full | `--data`, `--database`, `--instance`, `--table` |  | `--keys` |

**Stub:** `cli`, `samples list`, `samples run`

**Missing:** `backup-schedules add-iam-policy-binding`, `backup-schedules remove-iam-policy-binding`, `databases splits list`, `samples backend`, `samples init`, `samples workload`

### gcloud sql

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `backups create` | Full | `--async`, `--description`, `--instance`, `--location` |  |  |
| `backups delete` | Full | `--async`, `--instance` |  |  |
| `backups describe` | Full | `--instance` |  |  |
| `backups list` | Partial | `--filter`, `--instance`, `--limit` | `--page-size`, `--sort-by`, `--uri` |  |
| `backups restore` | Partial | `--async`, `--zone` | `--activation-policy`, `--active-directory-dns-servers`, `--active-directory-domain`, `--active-directory-mode`, `--active-directory-organizational-unit`, `--active-directory-secret-manager-key`, `--allowed-psc-projects`, `--assign-ip`, `--audit-bucket-path`, `--audit-retention-interval`, `--audit-upload-interval`, `--authorized-networks`, `--availability-type`, `--backup`, `--backup-instance`, `--backup-location`, `--backup-project`, `--backup-start-time`, `--clear-active-directory`, `--clear-active-directory-dns-servers`, `--clear-disk-encryption`, `--clear-network`, `--collation`, `--connector-enforcement`, `--cpu`, `--database-version`, `--deletion-protection`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--disk-encryption-key`, `--disk-encryption-key-keyring`, `--disk-encryption-key-location`, `--disk-encryption-key-project`, `--edition`, `--enable-bin-log`, `--enable-google-private-path`, `--enable-point-in-time-recovery`, `--enable-private-service-connect`, `--final-backup`, `--final-backup-retention-days`, `--gce-zone`, `--insights-config-enhanced-query-insights-enabled`, `--insights-config-query-insights-enabled`, `--insights-config-query-plans-per-minute`, `--insights-config-query-string-length`, `--insights-config-record-application-tags`, `--insights-config-record-client-address`, `--maintenance-release-channel`, `--maintenance-window-day`, `--maintenance-window-hour`, `--memory`, `--network`, `--region`, `--require-ssl`, `--restore-instance`, `--retained-backups-count`, `--retained-transaction-log-days`, `--secondary-zone`, `--ssl-mode`, `--storage-auto-increase`, `--storage-provisioned-iops`, `--storage-provisioned-throughput`, `--storage-size`, `--storage-type`, `--tier`, `--time-zone`, `--timeout` | `--instance` |
| `blue-green-deployments create` | Full | `--async`, `--description`, `--region`, `--source-instance`, `--target-database-version` |  |  |
| `blue-green-deployments delete` | Full | `--async`, `--delete-old-source`, `--region` |  |  |
| `blue-green-deployments describe` | Full | `--region`, `--show-config-diff` |  |  |
| `blue-green-deployments list` | Partial | `--filter`, `--limit`, `--page-size`, `--region`, `--sort-by` | `--uri` |  |
| `blue-green-deployments switchover` | Full | `--async`, `--region` |  |  |
| `databases create` | Full | `--async`, `--charset`, `--collation`, `--instance` |  |  |
| `databases delete` | Full | `--instance` |  | `--async` |
| `databases describe` | Full | `--instance` |  |  |
| `databases list` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `databases patch` | Partial | `--charset`, `--collation`, `--instance` | `--diff` | `--async`, `--config-file` |
| `export bak` | Partial | `--async`, `--bak-type`, `--database` | `--differential-base`, `--export-log-end-time`, `--export-log-start-time`, `--stripe_count`, `--striped` | `--databases`, `--offload`, `--table` |
| `export csv` | Partial | `--async`, `--database`, `--offload`, `--query` | `--escape`, `--fields-terminated-by`, `--lines-terminated-by`, `--quote` | `--databases`, `--table` |
| `export sql` | Partial | `--async`, `--database`, `--offload`, `--table` | `--clean`, `--if-exists`, `--parallel`, `--threads` | `--databases` |
| `flags list` | Partial | `--database-version`, `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `import bak` | Partial | `--async`, `--bak-type`, `--cert-path`, `--database`, `--pvk-path` | `--keep-encrypted`, `--no-recovery`, `--prompt-for-pvk-password`, `--pvk-password`, `--recovery-only`, `--stop-at`, `--stop-at-mark`, `--striped` | `--encryption-password`, `--user` |
| `import csv` | Partial | `--async`, `--columns`, `--database`, `--table`, `--user` | `--escape`, `--fields-terminated-by`, `--lines-terminated-by`, `--quote` |  |
| `import sql` | Partial | `--async`, `--database`, `--user` | `--clean`, `--if-exists`, `--parallel`, `--threads` |  |
| `instances acquire-ssrs-lease` | Partial |  | `--duration`, `--report-database`, `--service-login`, `--setup-login` | `--config-file` |
| `instances clone` | Partial | `--async` | `--bin-log-file-name`, `--bin-log-position`, `--point-in-time`, `--preferred-secondary-zone`, `--preferred-zone`, `--restore-database-name`, `--source-instance-deletion-time` |  |
| `instances create` | Partial | `--async`, `--database-version`, `--msdtc-enabled`, `--msdtc-rpc-auth-mode`, `--region`, `--root-password`, `--storage-auto-increase-limit`, `--tier`, `--zone` | `--activation-policy`, `--active-directory-dns-servers`, `--active-directory-domain`, `--active-directory-mode`, `--active-directory-organizational-unit`, `--active-directory-secret-manager-key`, `--allowed-psc-projects`, `--assign-ip`, `--audit-bucket-path`, `--audit-retention-interval`, `--audit-upload-interval`, `--authorized-networks`, `--auto-scale-disable-scale-in`, `--auto-scale-enabled`, `--auto-scale-in-cooldown-seconds`, `--auto-scale-max-node-count`, `--auto-scale-min-node-count`, `--auto-scale-out-cooldown-seconds`, `--auto-scale-target-metrics`, `--availability-type`, `--backup`, `--backup-location`, `--backup-start-time`, `--cascadable-replica`, `--clear-active-directory-dns-servers`, `--collation`, `--connection-pool-flags`, `--connector-enforcement`, `--cpu`, `--custom-subject-alternative-names`, `--data-api-access`, `--database-flags`, `--deletion-protection`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--disk-encryption-key`, `--disk-encryption-key-keyring`, `--disk-encryption-key-location`, `--disk-encryption-key-project`, `--edition`, `--enable-auto-upgrade-minor-version`, `--enable-bin-log`, `--enable-connection-pooling`, `--enable-data-cache`, `--enable-dataplex-integration`, `--enable-google-ml-integration`, `--enable-google-private-path`, `--enable-password-policy`, `--enable-point-in-time-recovery`, `--enable-private-service-connect`, `--enable-psc-auto-connection-policy`, `--enable-psc-auto-dns`, `--enable-psc-write-endpoint-dns`, `--enforce-new-sql-network-architecture`, `--entra-id-application-id`, `--entra-id-tenant-id`, `--failover-replica-name`, `--final-backup`, `--final-backup-retention-days`, `--gce-zone`, `--insights-config-enhanced-query-insights-enabled`, `--insights-config-query-insights-enabled`, `--insights-config-query-plans-per-minute`, `--insights-config-query-string-length`, `--insights-config-record-application-tags`, `--insights-config-record-client-address`, `--instance-type`, `--maintenance-release-channel`, `--maintenance-window-day`, `--maintenance-window-hour`, `--master-instance-name`, `--memory`, `--network`, `--node-count`, `--password-policy-complexity`, `--password-policy-disallow-username-substring`, `--password-policy-min-length`, `--password-policy-password-change-interval`, `--password-policy-reuse-interval`, `--performance-capture-config`, `--psc-auto-connections`, `--recreate-replicas-on-primary-crash`, `--replica-type`, `--replication`, `--require-ssl`, `--retain-backups-on-delete`, `--retained-backups-count`, `--retained-transaction-log-days`, `--secondary-zone`, `--server-ca-mode`, `--server-ca-pool`, `--server-certificate-rotation-mode`, `--ssl-mode`, `--storage-auto-increase`, `--storage-provisioned-iops`, `--storage-provisioned-throughput`, `--storage-size`, `--storage-type`, `--tags`, `--threads-per-core`, `--time-zone`, `--timeout` | `--config-file`, `--no-msdtc-enabled` |
| `instances delete` | Partial | `--async` | `--enable-final-backup`, `--final-backup-description`, `--final-backup-expiry-time`, `--final-backup-retention-days` |  |
| `instances describe` | Full |  |  |  |
| `instances export` | Partial | `--async`, `--database` | `--table` | `--databases`, `--offload` |
| `instances failover` | Full | `--async` |  | `--settings-version` |
| `instances import` | Full | `--async`, `--database` |  | `--databases`, `--offload` |
| `instances list` | Partial | `--filter` | `--limit`, `--page-size`, `--show-edition`, `--show-sql-network-architecture`, `--show-transactional-log-storage-state`, `--sort-by`, `--uri` |  |
| `instances patch` | Partial | `--async`, `--msdtc-enabled`, `--msdtc-rpc-auth-mode`, `--skip-precheck`, `--storage-auto-increase-limit`, `--zone` | `--activation-policy`, `--active-directory-dns-servers`, `--active-directory-domain`, `--active-directory-mode`, `--active-directory-organizational-unit`, `--active-directory-secret-manager-key`, `--allowed-psc-projects`, `--assign-ip`, `--audit-bucket-path`, `--audit-retention-interval`, `--audit-upload-interval`, `--authorized-gae-apps`, `--authorized-networks`, `--auto-scale-disable-scale-in`, `--auto-scale-enabled`, `--auto-scale-in-cooldown-seconds`, `--auto-scale-max-node-count`, `--auto-scale-min-node-count`, `--auto-scale-out-cooldown-seconds`, `--auto-scale-target-metrics`, `--availability-type`, `--backup-location`, `--backup-start-time`, `--clear-active-directory`, `--clear-active-directory-dns-servers`, `--clear-allowed-psc-projects`, `--clear-authorized-networks`, `--clear-connection-pool-flags`, `--clear-custom-subject-alternative-names`, `--clear-database-flags`, `--clear-entra-id-config`, `--clear-failover-dr-replica-name`, `--clear-gae-apps`, `--clear-password-policy`, `--clear-psc-auto-connections`, `--clear-psc-network-attachment-uri`, `--connection-pool-flags`, `--connector-enforcement`, `--cpu`, `--custom-subject-alternative-names`, `--data-api-access`, `--database-flags`, `--database-version`, `--deletion-protection`, `--deny-maintenance-period-end-date`, `--deny-maintenance-period-start-date`, `--deny-maintenance-period-time`, `--diff`, `--edition`, `--enable-auto-upgrade-minor-version`, `--enable-bin-log`, `--enable-connection-pooling`, `--enable-data-cache`, `--enable-database-replication`, `--enable-dataplex-integration`, `--enable-google-ml-integration`, `--enable-google-private-path`, `--enable-password-policy`, `--enable-point-in-time-recovery`, `--enable-private-service-connect`, `--enable-psc-auto-connection-policy`, `--enable-psc-auto-dns`, `--enable-psc-write-endpoint-dns`, `--enforce-new-sql-network-architecture`, `--entra-id-application-id`, `--entra-id-tenant-id`, `--failover-dr-replica-name`, `--final-backup`, `--final-backup-retention-days`, `--follow-gae-app`, `--gce-zone`, `--include-replicas-for-major-version-upgrade`, `--insights-config-enhanced-query-insights-enabled`, `--insights-config-query-insights-enabled`, `--insights-config-query-plans-per-minute`, `--insights-config-query-string-length`, `--insights-config-record-application-tags`, `--insights-config-record-client-address`, `--instance-type`, `--maintenance-release-channel`, `--maintenance-version`, `--maintenance-window-any`, `--maintenance-window-day`, `--maintenance-window-hour`, `--memory`, `--network`, `--no-backup`, `--node-count`, `--password-policy-complexity`, `--password-policy-disallow-username-substring`, `--password-policy-min-length`, `--password-policy-password-change-interval`, `--password-policy-reuse-interval`, `--performance-capture-config`, `--pricing-plan`, `--psc-auto-connections`, `--psc-network-attachment-uri`, `--reconcile-psa-networking`, `--recreate-replicas-on-primary-crash`, `--remove-deny-maintenance-period`, `--replication`, `--require-ssl`, `--retain-backups-on-delete`, `--retained-backups-count`, `--retained-transaction-log-days`, `--secondary-zone`, `--server-ca-mode`, `--server-ca-pool`, `--server-certificate-rotation-mode`, `--simulate-maintenance-event`, `--ssl-mode`, `--storage-auto-increase`, `--storage-provisioned-iops`, `--storage-provisioned-throughput`, `--storage-size`, `--storage-type`, `--switch-transaction-logs-to-cloud-storage`, `--threads-per-core`, `--tier`, `--time-zone`, `--upgrade-sql-network-architecture` | `--config-file`, `--no-msdtc-enabled` |
| `instances promote-replica` | Partial | `--async` | `--failover` |  |
| `instances reconcile-networking` | Full | `--async`, `--force`, `--networks`, `--psc-dns` |  |  |
| `instances reencrypt` | Full | `--async` |  |  |
| `instances release-ssrs-lease` | Full |  |  |  |
| `instances reset-ssl-config` | Partial | `--async` | `--mode` |  |
| `instances restart` | Full | `--async` |  |  |
| `instances restore-backup` | Partial | `--async`, `--backup-id` | `--backup-instance` |  |
| `operations cancel` | Full |  |  |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial | `--filter`, `--instance`, `--limit` | `--page-size`, `--sort-by`, `--uri` |  |
| `operations wait` | Partial |  | `--timeout` |  |
| `ssl customer-managed-certs delete` | Partial | `--async`, `--instance` | `--endpoint-mode` |  |
| `ssl customer-managed-certs list` | Partial | `--filter`, `--instance` | `--endpoint-mode`, `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `ssl customer-managed-certs update` | Partial | `--allow-missing`, `--async`, `--client-cert-file`, `--client-key-file`, `--instance`, `--intent`, `--primary-dns`, `--primary-ipv4-address`, `--server-ca-file`, `--update-mask` | `--endpoint-mode` |  |
| `ssl server-ca-certs list` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `ssl server-ca-certs rotate` | Full | `--async`, `--instance` |  | `--next-version` |
| `ssl-certs create` | Full | `--instance` |  | `--async` |
| `ssl-certs delete` | Full | `--async`, `--instance` |  |  |
| `ssl-certs describe` | Full | `--instance` |  |  |
| `ssl-certs list` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `tiers list` | Partial | `--filter` | `--limit`, `--page-size`, `--show-edition`, `--sort-by`, `--uri` |  |
| `users create` | Partial | `--async`, `--host`, `--instance`, `--password`, `--type` | `--database-roles`, `--password-policy-allowed-failed-attempts`, `--password-policy-enable-failed-attempts-check`, `--password-policy-enable-password-verification`, `--password-policy-password-expiration-duration` |  |
| `users delete` | Full | `--async`, `--host`, `--instance` |  |  |
| `users describe` | Full | `--host`, `--instance` |  |  |
| `users list` | Partial | `--filter`, `--instance` | `--limit`, `--page-size`, `--sort-by`, `--uri` | `--host` |
| `users set-password` | Partial | `--async`, `--host`, `--instance`, `--password` | `--discard-dual-password`, `--prompt-for-password`, `--retain-password` |  |

**Missing:** `backups patch`, `connect`, `export tde`, `generate-login-token`, `import tde`, `instances execute-sql`, `instances get-latest-recovery-time`, `instances get-storage-shrink-config`, `instances perform-storage-shrink`, `instances point-in-time-restore`, `instances pre-check-major-version-upgrade`, `instances switchover`, `reschedule-maintenance`, `ssl client-certs create`, `ssl client-certs delete`, `ssl client-certs describe`, `ssl client-certs list`, `ssl entraid-certs create`, `ssl entraid-certs list`, `ssl entraid-certs rollback`, `ssl entraid-certs rotate`, `ssl server-ca-certs create`, `ssl server-ca-certs rollback`, `ssl server-certs create`, `ssl server-certs list`, `ssl server-certs rollback`, `ssl server-certs rotate`, `users assign-roles`, `users set-password-policy`

### gcloud storage

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `batch-operations bucket-operations describe` | Full | `--job` |  | `--location` |
| `batch-operations bucket-operations list` | Partial | `--filter`, `--job`, `--page-size` | `--buckets`, `--limit`, `--sort-by` | `--location` |
| `batch-operations jobs cancel` | Full |  |  | `--location` |
| `batch-operations jobs create` | Partial |  | `--bucket`, `--bucket-filters`, `--bucket-list`, `--clear-all-object-custom-contexts`, `--clear-object-custom-contexts`, `--delete-object`, `--description`, `--dry-run`, `--dry-run-job-id`, `--enable-permanent-object-deletion`, `--included-object-prefixes`, `--insights-dataset-config`, `--log-action-states`, `--log-actions`, `--manifest-location`, `--object-filters`, `--put-metadata`, `--put-object-event-based-hold`, `--put-object-temporary-hold`, `--rewrite-object`, `--set-object-acls-from-file`, `--target-locations`, `--target-project`, `--target-snapshot-time`, `--update-object-custom-contexts`, `--update-object-custom-contexts-file` | `--config-file`, `--location` |
| `batch-operations jobs delete` | Full |  |  | `--location` |
| `batch-operations jobs describe` | Full |  |  | `--location` |
| `batch-operations jobs list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by` | `--location` |
| `buckets describe` | Partial |  | `--additional-headers`, `--raw` |  |
| `buckets list` | Partial | `--filter`, `--raw`, `--uri` | `--additional-headers`, `--limit`, `--page-size`, `--sort-by` | `--prefix`, `--soft-deleted` |
| `cat` | Partial |  | `--additional-headers`, `--decryption-keys`, `--display-url`, `--range` |  |
| `cp` | Partial | `--cache-control`, `--content-type`, `--continue-on-error`, `--no-clobber`, `--recursive`, `--storage-class` | `--additional-headers`, `--all-versions`, `--canned-acl`, `--clear-custom-contexts`, `--clear-custom-metadata`, `--content-disposition`, `--content-encoding`, `--content-language`, `--content-md5`, `--custom-contexts`, `--custom-contexts-file`, `--custom-metadata`, `--custom-time`, `--daisy-chain`, `--decryption-keys`, `--do-not-decompress`, `--encryption-key`, `--gzip-in-flight`, `--gzip-in-flight-all`, `--gzip-local`, `--gzip-local-all`, `--if-generation-match`, `--if-metageneration-match`, `--ignore-symlinks`, `--include-managed-folders`, `--manifest-path`, `--predefined-acl`, `--preserve-acl`, `--preserve-posix`, `--preserve-symlinks`, `--print-created-message`, `--read-paths-from-stdin`, `--remove-custom-contexts`, `--remove-custom-metadata`, `--retain-until`, `--retention-mode`, `--skip-unsupported`, `--update-custom-contexts`, `--update-custom-metadata` |  |
| `du` | Partial | `--readable-sizes`, `--summarize` | `--additional-headers`, `--all-versions`, `--exclude-name-pattern`, `--exclude-name-pattern-file`, `--metadata-filter`, `--total`, `--zero-terminator` |  |
| `folders create` | Partial |  | `--additional-headers`, `--recursive` | `--bucket` |
| `folders delete` | Partial |  | `--additional-headers` | `--bucket` |
| `folders describe` | Partial |  | `--additional-headers`, `--raw` | `--bucket` |
| `folders list` | Partial | `--filter`, `--page-size` | `--additional-headers`, `--limit`, `--raw`, `--sort-by`, `--uri` | `--bucket`, `--prefix` |
| `hash` | Partial |  | `--additional-headers`, `--decryption-keys`, `--hex`, `--skip-crc32c`, `--skip-md5` |  |
| `hmac create` | Full |  |  | `--service-account` |
| `hmac delete` | Full |  |  |  |
| `hmac describe` | Full |  |  |  |
| `hmac list` | Partial | `--filter`, `--service-account` | `--all`, `--limit`, `--long`, `--page-size`, `--sort-by`, `--uri` |  |
| `hmac update` | Partial |  | `--activate`, `--deactivate`, `--etag` | `--state` |
| `ls` | Partial | `--json`, `--long`, `--recursive` | `--additional-headers`, `--all-versions`, `--buckets`, `--decryption-keys`, `--etag`, `--exhaustive`, `--fetch-encrypted-object-hashes`, `--full`, `--metadata-filter`, `--next-page-token`, `--read-paths-from-stdin`, `--readable-sizes`, `--soft-deleted` |  |
| `managed-folders create` | Partial |  | `--additional-headers` | `--bucket` |
| `managed-folders delete` | Partial |  | `--additional-headers`, `--continue-on-error` | `--bucket` |
| `managed-folders describe` | Partial |  | `--additional-headers`, `--raw` | `--bucket` |
| `managed-folders get-iam-policy` | Full |  |  | `--bucket` |
| `managed-folders list` | Partial | `--filter`, `--page-size` | `--additional-headers`, `--limit`, `--raw`, `--sort-by`, `--uri` | `--bucket`, `--prefix` |
| `managed-folders set-iam-policy` | Partial |  | `--continue-on-error`, `--etag` | `--bucket` |
| `mv` | Partial |  | `--additional-headers`, `--all-versions`, `--cache-control`, `--canned-acl`, `--clear-custom-contexts`, `--clear-custom-metadata`, `--content-disposition`, `--content-encoding`, `--content-language`, `--content-md5`, `--content-type`, `--continue-on-error`, `--custom-contexts`, `--custom-contexts-file`, `--custom-metadata`, `--custom-time`, `--daisy-chain`, `--decryption-keys`, `--do-not-decompress`, `--encryption-key`, `--gzip-in-flight`, `--gzip-in-flight-all`, `--gzip-local`, `--gzip-local-all`, `--if-generation-match`, `--if-metageneration-match`, `--ignore-symlinks`, `--include-managed-folders`, `--manifest-path`, `--no-clobber`, `--predefined-acl`, `--preserve-acl`, `--preserve-posix`, `--preserve-symlinks`, `--print-created-message`, `--read-paths-from-stdin`, `--remove-custom-contexts`, `--remove-custom-metadata`, `--retain-until`, `--retention-mode`, `--skip-unsupported`, `--storage-class`, `--update-custom-contexts`, `--update-custom-metadata` | `--recursive` |
| `objects compose` | Partial |  | `--additional-headers`, `--clear-custom-contexts`, `--custom-contexts`, `--custom-contexts-file`, `--delete-source-objects`, `--if-generation-match`, `--if-metageneration-match`, `--retain-until`, `--retention-mode` | `--bucket`, `--config-file` |
| `objects describe` | Partial |  | `--additional-headers`, `--decryption-keys`, `--fetch-encrypted-object-hashes`, `--raw`, `--soft-deleted` | `--bucket` |
| `objects list` | Partial | `--filter`, `--page-size` | `--additional-headers`, `--decryption-keys`, `--exhaustive`, `--fetch-encrypted-object-hashes`, `--limit`, `--metadata-filter`, `--next-page-token`, `--raw`, `--soft-deleted`, `--sort-by`, `--stat`, `--uri` | `--bucket`, `--delimiter`, `--prefix` |
| `objects update` | Partial |  | `--acl-file`, `--add-acl-grant`, `--additional-headers`, `--all-versions`, `--cache-control`, `--canned-acl`, `--clear-cache-control`, `--clear-content-disposition`, `--clear-content-encoding`, `--clear-content-language`, `--clear-content-type`, `--clear-custom-contexts`, `--clear-custom-metadata`, `--clear-custom-time`, `--clear-encryption-key`, `--clear-retention`, `--content-disposition`, `--content-encoding`, `--content-language`, `--content-type`, `--continue-on-error`, `--custom-contexts`, `--custom-contexts-file`, `--custom-metadata`, `--custom-time`, `--decryption-keys`, `--encryption-key`, `--event-based-hold`, `--if-generation-match`, `--if-metageneration-match`, `--override-unlocked-retention`, `--predefined-acl`, `--preserve-acl`, `--read-paths-from-stdin`, `--recursive`, `--remove-acl-grant`, `--remove-custom-contexts`, `--remove-custom-metadata`, `--retain-until`, `--retention-mode`, `--storage-class`, `--temporary-hold`, `--update-custom-contexts`, `--update-custom-metadata` | `--bucket`, `--config-file` |
| `operations cancel` | Full |  |  | `--bucket` |
| `operations describe` | Full |  |  | `--bucket` |
| `operations list` | Partial | `--filter`, `--page-size` | `--limit`, `--server-filter`, `--sort-by` | `--bucket` |
| `restore` | Partial |  | `--all-versions`, `--allow-overwrite`, `--async`, `--created-after-time`, `--created-before-time`, `--deleted-after-time`, `--deleted-before-time`, `--if-generation-match`, `--if-metageneration-match`, `--preserve-acl`, `--read-paths-from-stdin` | `--bucket`, `--generation` |
| `rm` | Partial | `--all-versions`, `--continue-on-error`, `--recursive` | `--additional-headers`, `--exclude-managed-folders`, `--if-generation-match`, `--if-metageneration-match`, `--read-paths-from-stdin` |  |
| `rsync` | Partial | `--delete-unmatched-destination-objects`, `--dry-run`, `--recursive`, `--storage-class` | `--additional-headers`, `--cache-control`, `--canned-acl`, `--checksums-only`, `--clear-custom-contexts`, `--clear-custom-metadata`, `--content-disposition`, `--content-encoding`, `--content-language`, `--content-md5`, `--content-type`, `--continue-on-error`, `--custom-contexts`, `--custom-contexts-file`, `--custom-metadata`, `--custom-time`, `--decryption-keys`, `--do-not-decompress`, `--encryption-key`, `--exclude`, `--gzip-in-flight`, `--gzip-in-flight-all`, `--if-generation-match`, `--if-metageneration-match`, `--ignore-symlinks`, `--include-managed-folders`, `--no-clobber`, `--predefined-acl`, `--preserve-posix`, `--remove-custom-contexts`, `--remove-custom-metadata`, `--skip-if-dest-has-newer-mtime`, `--skip-unsupported`, `--update-custom-contexts`, `--update-custom-metadata` |  |

**Stub:** `diagnose`, `intelligence-configs describe`, `intelligence-configs update`, `intelligence-findings describe`, `intelligence-findings list`, `sign-url`

**Missing:** `buckets add-iam-policy-binding`, `buckets anywhere-caches create`, `buckets anywhere-caches describe`, `buckets anywhere-caches disable`, `buckets anywhere-caches list`, `buckets anywhere-caches resume`, `buckets anywhere-caches update`, `buckets create`, `buckets delete`, `buckets get-iam-policy`, `buckets notifications create`, `buckets notifications delete`, `buckets notifications describe`, `buckets notifications list`, `buckets relocate`, `buckets remove-iam-policy-binding`, `buckets set-iam-policy`, `buckets update`, `insights dataset-configs create`, `insights dataset-configs create-link`, `insights dataset-configs delete`, `insights dataset-configs delete-link`, `insights dataset-configs describe`, `insights dataset-configs list`, `insights dataset-configs update`, `insights inventory-reports create`, `insights inventory-reports delete`, `insights inventory-reports describe`, `insights inventory-reports details describe`, `insights inventory-reports details list`, `insights inventory-reports list`, `insights inventory-reports update`, `intelligence-configs disable`, `intelligence-configs enable`, `intelligence-findings revisions describe`, `intelligence-findings revisions list`, `intelligence-findings summarize`, `managed-folders add-iam-policy-binding`, `managed-folders remove-iam-policy-binding`, `service-agent`

### gcloud support

**Missing:** `support-event-subscriptions create`, `support-event-subscriptions delete`, `support-event-subscriptions describe`, `support-event-subscriptions expunge`, `support-event-subscriptions list`, `support-event-subscriptions undelete`, `support-event-subscriptions update`

### gcloud survey

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `survey` | Full |  |  |  |

### gcloud tasks

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `cmek-config describe` | Full | `--location` |  |  |
| `cmek-config update` | Partial | `--location` | `--clear-kms-key`, `--kms-key-name`, `--kms-keyring`, `--kms-project` | `--clear`, `--kms-key` |
| `locations describe` | Full |  |  |  |
| `locations list` | Partial | `--filter` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `queues add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `queues create` | Partial | `--location` | `--http-header-override`, `--http-method-override`, `--http-oauth-service-account-email-override`, `--http-oauth-token-scope-override`, `--http-oidc-service-account-email-override`, `--http-oidc-token-audience-override`, `--http-uri-override`, `--log-sampling-ratio`, `--max-attempts`, `--max-backoff`, `--max-concurrent-dispatches`, `--max-dispatches-per-second`, `--max-doublings`, `--max-retry-duration`, `--min-backoff`, `--routing-override` | `--config-file` |
| `queues delete` | Full | `--location` |  |  |
| `queues describe` | Full | `--location` |  |  |
| `queues get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `queues list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `queues pause` | Full | `--location` |  |  |
| `queues purge` | Full | `--location` |  |  |
| `queues remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `queues resume` | Full | `--location` |  |  |
| `queues set-iam-policy` | Full | `--location` |  |  |
| `queues update` | Partial | `--location` | `--clear-http-header-override`, `--clear-http-method-override`, `--clear-http-oauth-service-account-email-override`, `--clear-http-oauth-token-scope-override`, `--clear-http-oidc-service-account-email-override`, `--clear-http-oidc-token-audience-override`, `--clear-http-uri-override`, `--clear-log-sampling-ratio`, `--clear-max-attempts`, `--clear-max-backoff`, `--clear-max-concurrent-dispatches`, `--clear-max-dispatches-per-second`, `--clear-max-doublings`, `--clear-max-retry-duration`, `--clear-min-backoff`, `--clear-routing-override`, `--http-header-override`, `--http-method-override`, `--http-oauth-service-account-email-override`, `--http-oauth-token-scope-override`, `--http-oidc-service-account-email-override`, `--http-oidc-token-audience-override`, `--http-uri-override`, `--log-sampling-ratio`, `--max-attempts`, `--max-backoff`, `--max-concurrent-dispatches`, `--max-dispatches-per-second`, `--max-doublings`, `--max-retry-duration`, `--min-backoff`, `--routing-override` | `--config-file`, `--update-mask` |

**Missing:** `batch-create`, `buffer`, `create-app-engine-task`, `create-http-task`, `delete`, `describe`, `list`, `run`

### gcloud topic

**Stub:** `accessibility`, `arg-files`, `cli-trees`, `client-certificate`, `command-conventions`, `configurations`, `datetimes`, `endpoint-override`, `escaping`, `filters`, `flags-file`, `formats`, `gcloudignore`, `offline-help`, `projections`, `resource-keys`, `startup`, `uninstall`

### gcloud transcoder

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `jobs create` | Partial | `--location` | `--batch-mode-priority`, `--file`, `--input-uri`, `--json`, `--labels`, `--mode`, `--optimization`, `--output-uri`, `--template-id` | `--config-file` |
| `jobs delete` | Full | `--location` |  |  |
| `jobs describe` | Full | `--location` |  |  |
| `jobs list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `templates create` | Partial | `--location` | `--file`, `--json`, `--labels` | `--config-file` |
| `templates delete` | Full | `--location` |  |  |
| `templates describe` | Full | `--location` |  |  |
| `templates list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |

### gcloud transfer

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `agent-pools create` | Full | `--bandwidth-limit`, `--display-name`, `--no-async` |  | `--config-file` |
| `agent-pools delete` | Full |  |  |  |
| `agent-pools describe` | Full |  |  |  |
| `agent-pools list` | Partial |  | `--limit`, `--names`, `--page-size` |  |
| `agent-pools update` | Full | `--bandwidth-limit`, `--clear-bandwidth-limit`, `--clear-display-name`, `--display-name` |  |  |
| `agents delete` | Partial | `--all`, `--uninstall` | `--ids` | `--id` |
| `agents install` | Partial | `--count`, `--creds-file`, `--id-prefix`, `--logs-directory`, `--memlock-limit`, `--mount-directories`, `--pool`, `--proxy` | `--docker-network`, `--enable-multipart`, `--hdfs-data-transfer-protection`, `--hdfs-namenode-uri`, `--hdfs-username`, `--kerberos-config-file`, `--kerberos-keytab-file`, `--kerberos-service-principal`, `--kerberos-user-principal` |  |
| `authorize` | Full | `--add-missing`, `--creds-file` |  |  |
| `jobs create` | Partial | `--description`, `--destination-agent-pool`, `--name`, `--no-async`, `--schedule-repeats-every`, `--source-agent-pool`, `--source-creds-file` | `--custom-storage-class`, `--delete-from`, `--do-not-run`, `--enable-posix-transfer-logs`, `--event-stream-expires`, `--event-stream-name`, `--event-stream-starts`, `--exclude-prefixes`, `--include-modified-after-absolute`, `--include-modified-after-relative`, `--include-modified-before-absolute`, `--include-modified-before-relative`, `--include-prefixes`, `--include-storage-classes`, `--intermediate-storage-path`, `--log-action-states`, `--log-actions`, `--manifest-file`, `--match-glob`, `--notification-event-types`, `--notification-payload-format`, `--notification-pubsub-topic`, `--overwrite-when`, `--preserve-metadata`, `--replication`, `--s3-cloudfront-domain`, `--schedule-repeats-until`, `--schedule-starts`, `--source-auth-method`, `--source-endpoint`, `--source-list-api`, `--source-network-protocol`, `--source-request-model`, `--source-signing-region` | `--config-file` |
| `jobs delete` | Full |  |  |  |
| `jobs describe` | Full |  |  |  |
| `jobs list` | Partial |  | `--expand-table`, `--job-names`, `--job-statuses`, `--job-type`, `--limit`, `--page-size` |  |
| `jobs monitor` | Full |  |  |  |
| `jobs run` | Full | `--no-async` |  |  |
| `jobs update` | Partial | `--description`, `--status` | `--clear-custom-storage-class`, `--clear-delete-from`, `--clear-description`, `--clear-destination-agent-pool`, `--clear-event-stream`, `--clear-exclude-prefixes`, `--clear-include-modified-after-absolute`, `--clear-include-modified-after-relative`, `--clear-include-modified-before-absolute`, `--clear-include-modified-before-relative`, `--clear-include-prefixes`, `--clear-include-storage-classes`, `--clear-intermediate-storage-path`, `--clear-log-config`, `--clear-manifest-file`, `--clear-match-glob`, `--clear-notification-config`, `--clear-notification-event-types`, `--clear-preserve-metadata`, `--clear-s3-cloudfront-domain`, `--clear-schedule`, `--clear-source-agent-pool`, `--clear-source-auth-method`, `--clear-source-creds-file`, `--clear-source-endpoint`, `--clear-source-list-api`, `--clear-source-network-protocol`, `--clear-source-request-model`, `--clear-source-signing-region`, `--custom-storage-class`, `--delete-from`, `--destination`, `--destination-agent-pool`, `--enable-posix-transfer-logs`, `--event-stream-expires`, `--event-stream-name`, `--event-stream-starts`, `--exclude-prefixes`, `--include-modified-after-absolute`, `--include-modified-after-relative`, `--include-modified-before-absolute`, `--include-modified-before-relative`, `--include-prefixes`, `--include-storage-classes`, `--intermediate-storage-path`, `--log-action-states`, `--log-actions`, `--manifest-file`, `--match-glob`, `--notification-event-types`, `--notification-payload-format`, `--notification-pubsub-topic`, `--overwrite-when`, `--preserve-metadata`, `--s3-cloudfront-domain`, `--schedule-repeats-every`, `--schedule-repeats-until`, `--schedule-starts`, `--source`, `--source-agent-pool`, `--source-auth-method`, `--source-creds-file`, `--source-endpoint`, `--source-list-api`, `--source-network-protocol`, `--source-request-model`, `--source-signing-region` | `--config-file` |
| `operations cancel` | Full |  |  |  |
| `operations describe` | Full |  |  |  |
| `operations list` | Partial |  | `--expand-table`, `--job-names`, `--limit`, `--operation-names`, `--operation-statuses`, `--page-size` |  |
| `operations pause` | Full |  |  |  |
| `operations resume` | Full |  |  |  |

**Missing:** `operations monitor`

### gcloud vector-search

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `collections create` | Partial | `--location` | `--async`, `--data-schema`, `--description`, `--display-name`, `--encryption-spec-crypto-key-name`, `--labels`, `--request-id`, `--vector-schema` | `--config-file` |
| `collections delete` | Partial | `--force`, `--location` | `--async`, `--request-id` |  |
| `collections describe` | Full | `--location` |  |  |
| `collections export-data-objects` | Partial | `--excluded-fields`, `--included-fields`, `--location` | `--async`, `--gcs-destination-export-uri`, `--gcs-destination-format` | `--config-file` |
| `collections import-data-objects` | Partial | `--location` | `--async`, `--gcs-import-contents-uri`, `--gcs-import-error-uri`, `--gcs-import-output-uri` | `--config-file` |
| `collections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `collections update` | Partial | `--location` | `--async`, `--clear-labels`, `--clear-vector-schema`, `--data-schema`, `--description`, `--display-name`, `--labels`, `--remove-labels`, `--remove-vector-schema`, `--request-id`, `--update-labels`, `--update-vector-schema`, `--vector-schema` | `--config-file`, `--update-mask` |
| `operations cancel` | Full | `--location` |  |  |
| `operations delete` | Full | `--location` |  |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations wait` | Full | `--location` |  | `--timeout` |

**Missing:** `collections data-objects aggregate`, `collections data-objects batch-create`, `collections data-objects batch-delete`, `collections data-objects batch-search`, `collections data-objects batch-update`, `collections data-objects create`, `collections data-objects delete`, `collections data-objects describe`, `collections data-objects query`, `collections data-objects search`, `collections data-objects update`, `collections indexes create`, `collections indexes delete`, `collections indexes describe`, `collections indexes list`, `collections indexes update`

### gcloud version

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `version` | Full |  |  |  |

### gcloud vmware

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `announcements list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--type`, `--uri` |  |
| `datastores create` | Partial | `--location` | `--async`, `--description`, `--filestore`, `--netapp`, `--third-party-nfs-file-share`, `--third-party-nfs-network`, `--third-party-nfs-servers` | `--config-file` |
| `datastores delete` | Partial | `--location` | `--async`, `--etag` |  |
| `datastores describe` | Full | `--location` |  |  |
| `datastores list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `datastores update` | Partial | `--location` | `--async`, `--description` | `--config-file`, `--update-mask` |
| `dns-bind-permission describe` | Full |  |  | `--location` |
| `dns-bind-permission grant` | Partial |  | `--async`, `--service-account`, `--user` | `--config-file`, `--location` |
| `dns-bind-permission revoke` | Partial |  | `--async`, `--service-account`, `--user` | `--config-file`, `--location` |
| `locations list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `network-peerings create` | Partial | `--location` | `--async`, `--description`, `--exchange-subnet-routes`, `--export-custom-routes`, `--export-custom-routes-with-public-ip`, `--import-custom-routes`, `--import-custom-routes-with-public-ip`, `--peer-mtu`, `--peer-network`, `--peer-network-type`, `--peer-project`, `--vmware-engine-network`, `--vmware-engine-network-project` | `--config-file` |
| `network-peerings delete` | Partial | `--location` | `--async` |  |
| `network-peerings describe` | Full | `--location` |  |  |
| `network-peerings list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `network-peerings update` | Partial | `--location` | `--async`, `--description` | `--config-file`, `--update-mask` |
| `network-policies create` | Partial | `--location` | `--async`, `--description`, `--edge-services-cidr`, `--external-ip-access`, `--internet-access`, `--vmware-engine-network` | `--config-file` |
| `network-policies delete` | Partial | `--location` | `--async` |  |
| `network-policies describe` | Full | `--location` |  |  |
| `network-policies list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `network-policies update` | Partial | `--location` | `--async`, `--description`, `--edge-services-cidr`, `--external-ip-access`, `--internet-access` | `--config-file`, `--update-mask` |
| `networks create` | Partial | `--location` | `--async`, `--description`, `--type` | `--config-file` |
| `networks delete` | Partial | `--location` | `--async` |  |
| `networks describe` | Full | `--location` |  |  |
| `networks list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `networks update` | Partial | `--location` | `--async`, `--description` | `--config-file`, `--update-mask` |
| `node-types describe` | Full | `--location` |  |  |
| `node-types list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `operations describe` | Full | `--location` |  |  |
| `operations list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `private-clouds create` | Partial | `--location` | `--async`, `--cluster`, `--description`, `--kms-key`, `--management-range`, `--node-type-config`, `--preferred-zone`, `--secondary-zone`, `--type`, `--vmware-engine-network` | `--config-file` |
| `private-clouds delete` | Partial | `--location` | `--async`, `--delay-hours` |  |
| `private-clouds describe` | Full | `--location` |  |  |
| `private-clouds list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `private-clouds migrate-management-vms` | Partial | `--location` | `--async`, `--cluster` | `--cluster-id`, `--etag`, `--request-id` |
| `private-clouds update` | Partial | `--location` | `--async`, `--description`, `--encryption-type`, `--kms-key` | `--config-file`, `--update-mask` |
| `private-connections create` | Partial | `--location` | `--async`, `--description`, `--routing-mode`, `--service-network`, `--service-project`, `--type`, `--vmware-engine-network` | `--config-file` |
| `private-connections delete` | Partial | `--location` | `--async` |  |
| `private-connections describe` | Full | `--location` |  |  |
| `private-connections list` | Partial | `--filter`, `--location`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `private-connections update` | Partial | `--location` | `--async`, `--description`, `--routing-mode` | `--config-file`, `--update-mask` |

**Missing:** `network-peerings routes list`, `network-policies external-access-rules create`, `network-policies external-access-rules delete`, `network-policies external-access-rules describe`, `network-policies external-access-rules list`, `network-policies external-access-rules update`, `private-clouds clusters create`, `private-clouds clusters delete`, `private-clouds clusters describe`, `private-clouds clusters list`, `private-clouds clusters mount-datastore`, `private-clouds clusters nodes describe`, `private-clouds clusters nodes list`, `private-clouds clusters unmount-datastore`, `private-clouds clusters update`, `private-clouds delete-now`, `private-clouds dns-forwarding describe`, `private-clouds dns-forwarding update`, `private-clouds external-addresses create`, `private-clouds external-addresses delete`, `private-clouds external-addresses describe`, `private-clouds external-addresses list`, `private-clouds external-addresses update`, `private-clouds hcx activationkeys create`, `private-clouds hcx activationkeys describe`, `private-clouds hcx activationkeys list`, `private-clouds logging-servers create`, `private-clouds logging-servers delete`, `private-clouds logging-servers describe`, `private-clouds logging-servers list`, `private-clouds logging-servers update`, `private-clouds management-dns-zone-bindings create`, `private-clouds management-dns-zone-bindings delete`, `private-clouds management-dns-zone-bindings describe`, `private-clouds management-dns-zone-bindings list`, `private-clouds management-dns-zone-bindings repair`, `private-clouds management-dns-zone-bindings update`, `private-clouds nsx credentials describe`, `private-clouds nsx credentials reset`, `private-clouds subnets describe`, `private-clouds subnets list`, `private-clouds subnets update`, `private-clouds undelete`, `private-clouds upgrades describe`, `private-clouds upgrades list`, `private-clouds vcenter credentials describe`, `private-clouds vcenter credentials reset`, `private-connections routes list`

### gcloud workbench

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `executions create` | Partial | `--region` | `--accelerator-count`, `--accelerator-type`, `--async`, `--direct-content`, `--disk-size-gb`, `--disk-type`, `--display-name`, `--enable-internet-access`, `--execution-timeout`, `--gcs-notebook-uri`, `--gcs-output-uri`, `--generation`, `--kernel-name`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--machine-type`, `--network`, `--service-account`, `--subnetwork`, `--subnetwork-region` | `--config-file` |
| `executions delete` | Partial | `--region` | `--async` |  |
| `executions describe` | Full | `--region` |  |  |
| `executions list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances add-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `instances check-instance-upgradability` | Full | `--location` |  |  |
| `instances create` | Partial | `--async`, `--location` | `--accelerator-core-count`, `--accelerator-type`, `--boot-disk-encryption`, `--boot-disk-encryption-key-keyring`, `--boot-disk-encryption-key-location`, `--boot-disk-encryption-key-project`, `--boot-disk-kms-key`, `--boot-disk-size`, `--boot-disk-type`, `--confidential-compute-type`, `--container-repository`, `--container-tag`, `--custom-gpu-driver-path`, `--data-disk-encryption`, `--data-disk-encryption-key-keyring`, `--data-disk-encryption-key-location`, `--data-disk-encryption-key-project`, `--data-disk-kms-key`, `--data-disk-resource-policies`, `--data-disk-size`, `--data-disk-type`, `--disable-proxy-access`, `--disable-public-ip`, `--enable-ip-forwarding`, `--enable-managed-euc`, `--enable-third-party-identity`, `--install-gpu-driver`, `--instance-owners`, `--labels`, `--machine-type`, `--metadata`, `--min-cpu-platform`, `--network`, `--nic-type`, `--reservation-key`, `--reservation-type`, `--reservation-values`, `--service-account-email`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--subnet`, `--subnet-region`, `--tags`, `--vm-image-family`, `--vm-image-name`, `--vm-image-project` | `--config-file` |
| `instances delete` | Full | `--async`, `--location` |  |  |
| `instances describe` | Full | `--location` |  |  |
| `instances diagnose` | Partial | `--async`, `--location` | `--enable-copy-home-files`, `--enable-packet-capture`, `--enable-repair`, `--gcs-bucket`, `--relative-path` |  |
| `instances get-config` | Full | `--location` |  |  |
| `instances get-iam-policy` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by` |  |
| `instances list` | Partial | `--filter`, `--location` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `instances remove-iam-policy-binding` | Full | `--location`, `--member`, `--role` |  |  |
| `instances reset` | Full | `--async`, `--location` |  |  |
| `instances resize-disk` | Partial | `--async`, `--location` | `--boot-disk-size`, `--data-disk-size` | `--disk-type`, `--new-size` |
| `instances restore` | Partial | `--async`, `--location`, `--snapshot` | `--snapshot-project` | `--snapshot-time` |
| `instances rollback` | Full | `--async`, `--location`, `--target-snapshot` |  | `--revision-id` |
| `instances set-iam-policy` | Full | `--location` |  |  |
| `instances start` | Full | `--async`, `--location` |  |  |
| `instances stop` | Full | `--async`, `--location` |  |  |
| `instances update` | Partial | `--async`, `--location` | `--accelerator-core-count`, `--accelerator-type`, `--container-repository`, `--container-tag`, `--custom-gpu-driver-path`, `--data-disk-resource-policies`, `--install-gpu-driver`, `--labels`, `--machine-type`, `--metadata`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--tags` | `--config-file`, `--update-mask` |
| `instances upgrade` | Full | `--async`, `--image-family`, `--location` |  |  |
| `schedules create` | Partial | `--region` | `--accelerator-count`, `--accelerator-type`, `--cron-schedule`, `--disk-size-gb`, `--disk-type`, `--display-name`, `--enable-internet-access`, `--enable-queueing`, `--end-time`, `--execution-display-name`, `--execution-timeout`, `--gcs-notebook-uri`, `--gcs-output-uri`, `--generation`, `--kernel-name`, `--kms-key`, `--kms-keyring`, `--kms-location`, `--kms-project`, `--machine-type`, `--max-concurrent-runs`, `--max-runs`, `--network`, `--service-account`, `--start-time`, `--subnetwork`, `--subnetwork-region` | `--config-file` |
| `schedules delete` | Partial | `--region` | `--async` |  |
| `schedules describe` | Full | `--region` |  |  |
| `schedules list` | Partial | `--filter`, `--region` | `--limit`, `--page-size`, `--sort-by`, `--uri` |  |
| `schedules pause` | Full | `--region` |  |  |
| `schedules resume` | Partial | `--region` | `--enable-catch-up` | `--catch-up` |
| `schedules update` | Partial | `--region` | `--cron-schedule`, `--display-name`, `--enable-queueing`, `--end-time`, `--max-concurrent-runs`, `--max-runs`, `--start-time` | `--config-file`, `--update-mask` |

### gcloud workflows

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `executions cancel` | Full | `--location`, `--workflow` |  |  |
| `executions describe` | Full | `--location`, `--workflow` |  |  |
| `executions list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by`, `--uri` | `--order-by`, `--workflow` |
| `executions wait` | Full | `--location`, `--workflow` |  | `--timeout` |
| `list` | Partial | `--filter`, `--limit`, `--location`, `--page-size` | `--sort-by`, `--uri` |  |
| `run` | Partial | `--call-log-level`, `--data`, `--execution-history-level`, `--labels`, `--location` | `--disable-concurrency-quota-overflow-buffering` |  |

**Stub:** `delete`, `deploy`, `describe`, `execute`

**Missing:** `executions describe-last`, `executions wait-last`

### gcloud workload-identity

**Missing:** `service-agents generate`

### gcloud workspace-add-ons

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `deployments create` | Partial |  | `--deployment-file`, `--deployment-object` | `--config-file` |
| `deployments delete` | Partial |  | `--etag` |  |
| `deployments describe` | Full |  |  |  |
| `deployments install` | Full |  |  |  |
| `deployments install-status` | Full |  |  |  |
| `deployments list` | Partial | `--filter`, `--page-size` | `--limit`, `--sort-by`, `--uri` |  |
| `deployments replace` | Partial |  | `--deployment-file`, `--deployment-object`, `--etag` | `--config-file` |
| `deployments uninstall` | Full |  |  |  |
| `get-authorization` | Full |  |  |  |

### gcloud workstations

| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |
|---|---|---|---|---|
| `clusters create` | Partial | `--endpoint-mode` | `--async`, `--console-base-url`, `--domain`, `--enable-http2`, `--enable-private-endpoint`, `--labels`, `--network`, `--region`, `--subnetwork`, `--tags`, `--workstation-authorization-url`, `--workstation-launch-url` | `--config-file`, `--location` |
| `clusters delete` | Partial | `--endpoint-mode` | `--async`, `--region` | `--location` |
| `clusters describe` | Partial | `--endpoint-mode` | `--region` | `--location` |
| `clusters list` | Partial | `--endpoint-mode`, `--filter`, `--page-size` | `--limit`, `--region`, `--sort-by` | `--location` |
| `clusters update` | Partial | `--endpoint-mode` | `--async`, `--clear-labels`, `--console-base-url`, `--display-name`, `--enable-http2`, `--region`, `--remove-labels`, `--update-labels`, `--workstation-authorization-url`, `--workstation-launch-url` | `--config-file`, `--location`, `--update-mask` |
| `configs create` | Partial | `--cluster`, `--endpoint-mode` | `--accelerator-count`, `--accelerator-type`, `--allowed-ports`, `--async`, `--boost-config`, `--boot-disk-size`, `--container-args`, `--container-command`, `--container-custom-image`, `--container-env`, `--container-predefined-image`, `--container-run-as-user`, `--container-working-dir`, `--disable-public-ip-addresses`, `--disable-ssh-to-vm`, `--disable-tcp-connections`, `--disk-archive-timeout`, `--disk-provisioned-iops`, `--disk-provisioned-throughput`, `--disk-reclaim-policy`, `--disk-size`, `--disk-source-snapshot`, `--disk-type`, `--enable-audit-agent`, `--enable-confidential-compute`, `--enable-nested-virtualization`, `--enable-ssh-to-vm`, `--ephemeral-directory`, `--grant-workstation-admin-role-on-create`, `--idle-timeout`, `--instance-metadata`, `--kms-key`, `--kms-key-service-account`, `--labels`, `--machine-type`, `--max-usable-workstations-count`, `--network-tags`, `--no-persistent-storage`, `--pd-disk-size`, `--pd-disk-type`, `--pd-reclaim-policy`, `--pd-source-snapshot`, `--pool-size`, `--region`, `--replica-zones`, `--running-timeout`, `--service-account`, `--service-account-scopes`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--startup-script-uri`, `--vm-tags` | `--config-file`, `--location` |
| `configs delete` | Partial | `--cluster`, `--endpoint-mode` | `--async`, `--region` | `--location` |
| `configs describe` | Partial | `--cluster`, `--endpoint-mode` | `--region` | `--location` |
| `configs get-iam-policy` | Partial | `--cluster`, `--endpoint-mode`, `--filter` | `--limit`, `--page-size`, `--region`, `--sort-by` | `--location` |
| `configs list` | Partial | `--cluster`, `--endpoint-mode`, `--filter`, `--page-size` | `--limit`, `--region`, `--sort-by` | `--location` |
| `configs set-iam-policy` | Partial | `--cluster`, `--endpoint-mode` | `--region` | `--location` |
| `configs update` | Partial | `--cluster`, `--endpoint-mode` | `--accelerator-count`, `--accelerator-type`, `--allowed-ports`, `--async`, `--boost-config`, `--boot-disk-size`, `--container-args`, `--container-command`, `--container-custom-image`, `--container-env`, `--container-predefined-image`, `--container-run-as-user`, `--container-working-dir`, `--disable-public-ip-addresses`, `--disable-ssh-to-vm`, `--disable-tcp-connections`, `--disk-archive-timeout`, `--disk-provisioned-iops`, `--disk-provisioned-throughput`, `--disk-size`, `--disk-source-snapshot`, `--disk-type`, `--enable-audit-agent`, `--enable-confidential-compute`, `--enable-nested-virtualization`, `--enable-ssh-to-vm`, `--enable-tcp-connections`, `--grant-workstation-admin-role-on-create`, `--idle-timeout`, `--instance-metadata`, `--labels`, `--machine-type`, `--max-usable-workstations-count`, `--network-tags`, `--pd-disk-size`, `--pd-disk-type`, `--pd-source-snapshot`, `--pool-size`, `--region`, `--running-timeout`, `--service-account`, `--service-account-scopes`, `--shielded-integrity-monitoring`, `--shielded-secure-boot`, `--shielded-vtpm`, `--startup-script-uri`, `--vm-tags` | `--config-file`, `--location`, `--update-mask` |

**Stub:** `create`, `delete`, `describe`, `get-iam-policy`, `list`, `list-usable`, `set-iam-policy`, `ssh`, `start`, `start-tcp-tunnel`, `stop`, `update`

## gcloud-go-only commands

Implemented in gcloud-go but not GA commands in gcloud-python's completion tree.

| Command | In gcloud-python |
|---|---|
| `access-approval settings describe` | hidden in gcloud-python, or a gcloud-go addition |
| `access-context-manager levels conditions create` | hidden in gcloud-python, or a gcloud-go addition |
| `access-context-manager levels conditions delete` | hidden in gcloud-python, or a gcloud-go addition |
| `access-context-manager perimeters dry-run reset` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains add-iam-policy-binding` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains remove-iam-policy-binding` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains trusts describe` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains trusts list` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains trusts reconfigure` | hidden in gcloud-python, or a gcloud-go addition |
| `active-directory domains trusts validate` | hidden in gcloud-python, or a gcloud-go addition |
| `ai model-garden models describe` | hidden in gcloud-python, or a gcloud-go addition |
| `alloydb backups update` | hidden in gcloud-python, or a gcloud-go addition |
| `alloydb instances get-connection-info` | hidden in gcloud-python, or a gcloud-go addition |
| `alloydb users describe` | hidden in gcloud-python, or a gcloud-go addition |
| `alloydb users update` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee archives create` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee archives delete` | alpha/beta/preview only in gcloud-python |
| `apigee archives describe` | alpha/beta/preview only in gcloud-python |
| `apigee archives list` | alpha/beta/preview only in gcloud-python |
| `apigee archives update` | alpha/beta/preview only in gcloud-python |
| `apigee developers create` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee developers delete` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee developers update` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee environments create` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee environments delete` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee environments describe` | alpha/beta/preview only in gcloud-python |
| `apigee environments update` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee operations describe` | alpha/beta/preview only in gcloud-python |
| `apigee operations list` | alpha/beta/preview only in gcloud-python |
| `apigee organizations describe` | hidden in gcloud-python, or a gcloud-go addition |
| `apigee organizations provision` | alpha/beta/preview only in gcloud-python |
| `apihub apis export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub apis import` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub attributes export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub attributes import` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub curations export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub curations import` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub dependencies export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub dependencies import` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub deployments export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub deployments import` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub external-apis export` | hidden in gcloud-python, or a gcloud-go addition |
| `apihub external-apis import` | hidden in gcloud-python, or a gcloud-go addition |
| `apphub operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `apphub operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `bigtable backups restore` | hidden in gcloud-python, or a gcloud-go addition |
| `bms instances disable-interactive-serial-console` | hidden in gcloud-python, or a gcloud-go addition |
| `bms instances enable-interactive-serial-console` | hidden in gcloud-python, or a gcloud-go addition |
| `bms ssh-keys create` | hidden in gcloud-python, or a gcloud-go addition |
| `bms ssh-keys delete` | hidden in gcloud-python, or a gcloud-go addition |
| `bms volumes resize` | hidden in gcloud-python, or a gcloud-go addition |
| `bq migration-workflows start` | hidden in gcloud-python, or a gcloud-go addition |
| `builds connections remove-iam-policy-binding` | hidden in gcloud-python, or a gcloud-go addition |
| `composer environments hibernate` | alpha/beta/preview only in gcloud-python |
| `composer environments resume` | alpha/beta/preview only in gcloud-python |
| `config get-value` | hidden in gcloud-python, or a gcloud-go addition |
| `container binauthz policy describe` | alpha/beta/preview only in gcloud-python |
| `container binauthz policy update` | alpha/beta/preview only in gcloud-python |
| `container fleet features create` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet features delete` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet features describe` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet features update` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet fleets create` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet fleets delete` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet fleets describe` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet fleets list` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet fleets update` | hidden in gcloud-python, or a gcloud-go addition |
| `container fleet memberships create` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub features create` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub features delete` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub features describe` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub features update` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub fleets create` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub fleets delete` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub fleets describe` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub fleets list` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub fleets update` | hidden in gcloud-python, or a gcloud-go addition |
| `container hub memberships create` | hidden in gcloud-python, or a gcloud-go addition |
| `data-catalog taxonomies policy-tags create` | hidden in gcloud-python, or a gcloud-go addition |
| `data-catalog taxonomies policy-tags delete` | hidden in gcloud-python, or a gcloud-go addition |
| `data-catalog taxonomies policy-tags update` | hidden in gcloud-python, or a gcloud-go addition |
| `database-migration conversion-workspaces mapping-rules create` | hidden in gcloud-python, or a gcloud-go addition |
| `database-migration conversion-workspaces mapping-rules delete` | hidden in gcloud-python, or a gcloud-go addition |
| `database-migration conversion-workspaces mapping-rules describe` | hidden in gcloud-python, or a gcloud-go addition |
| `deployment-manager types providers` | hidden in gcloud-python, or a gcloud-go addition |
| `dns managed-zones add-iam-policy-binding` | hidden in gcloud-python, or a gcloud-go addition |
| `dns managed-zones remove-iam-policy-binding` | hidden in gcloud-python, or a gcloud-go addition |
| `dns outbound-endpoints create` | alpha/beta/preview only in gcloud-python |
| `dns outbound-endpoints delete` | alpha/beta/preview only in gcloud-python |
| `dns outbound-endpoints describe` | alpha/beta/preview only in gcloud-python |
| `dns outbound-endpoints list` | alpha/beta/preview only in gcloud-python |
| `dns outbound-endpoints update` | alpha/beta/preview only in gcloud-python |
| `domains registrations export` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations import` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations reset-authorization-code` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-authorization-code` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-google-domains-dns-records` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-google-domains-forwarding-config` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-import-transfer-parameters` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-register-parameters` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations retrieve-transfer-parameters` | hidden in gcloud-python, or a gcloud-go addition |
| `domains registrations transfer` | hidden in gcloud-python, or a gcloud-go addition |
| `emulators bigtable env-init` | alpha/beta/preview only in gcloud-python |
| `emulators bigtable start` | alpha/beta/preview only in gcloud-python |
| `emulators datastore env-init` | alpha/beta/preview only in gcloud-python |
| `emulators datastore env-unset` | alpha/beta/preview only in gcloud-python |
| `emulators datastore start` | alpha/beta/preview only in gcloud-python |
| `emulators pubsub env-init` | alpha/beta/preview only in gcloud-python |
| `emulators pubsub start` | alpha/beta/preview only in gcloud-python |
| `endpoints services disable` | hidden in gcloud-python, or a gcloud-go addition |
| `endpoints services enable` | hidden in gcloud-python, or a gcloud-go addition |
| `endpoints services get-config-name` | hidden in gcloud-python, or a gcloud-go addition |
| `endpoints services set-iam-policy` | hidden in gcloud-python, or a gcloud-go addition |
| `endpoints services undeploy` | hidden in gcloud-python, or a gcloud-go addition |
| `filestore operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `filestore operations wait` | hidden in gcloud-python, or a gcloud-go addition |
| `firestore locations describe` | alpha/beta/preview only in gcloud-python |
| `healthcare operations cancel` | alpha/beta/preview only in gcloud-python |
| `iam simulator replays create` | hidden in gcloud-python, or a gcloud-go addition |
| `iam simulator replays describe` | hidden in gcloud-python, or a gcloud-go addition |
| `iam workforce-pools providers create` | hidden in gcloud-python, or a gcloud-go addition |
| `iam workforce-pools providers update` | hidden in gcloud-python, or a gcloud-go addition |
| `iam workload-identity-pools providers create` | hidden in gcloud-python, or a gcloud-go addition |
| `iap tcp add-iam-policy-binding` | alpha/beta/preview only in gcloud-python |
| `iap tcp get-iam-policy` | alpha/beta/preview only in gcloud-python |
| `iap tcp remove-iam-policy-binding` | alpha/beta/preview only in gcloud-python |
| `iap tcp set-iam-policy` | alpha/beta/preview only in gcloud-python |
| `identity groups config export` | alpha/beta/preview only in gcloud-python |
| `identity groups preview` | alpha/beta/preview only in gcloud-python |
| `logging resource-descriptors describe` | hidden in gcloud-python, or a gcloud-go addition |
| `logging tail` | alpha/beta/preview only in gcloud-python |
| `memcache operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `migration vms disk-migrations cancel` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations create` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations delete` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations describe` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations list` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations run` | alpha/beta/preview only in gcloud-python |
| `migration vms disk-migrations update` | alpha/beta/preview only in gcloud-python |
| `migration vms target-projects add` | hidden in gcloud-python, or a gcloud-go addition |
| `migration vms target-projects delete` | hidden in gcloud-python, or a gcloud-go addition |
| `migration vms target-projects describe` | hidden in gcloud-python, or a gcloud-go addition |
| `migration vms target-projects update` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring channels` | alpha/beta/preview only in gcloud-python |
| `monitoring notification-channels create` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring notification-channels delete` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring notification-channels describe` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring notification-channels list` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring notification-channels update` | hidden in gcloud-python, or a gcloud-go addition |
| `monitoring uptime list` | hidden in gcloud-python, or a gcloud-go addition |
| `netapp operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `netapp operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `netapp volumes replications reverse-direction` | hidden in gcloud-python, or a gcloud-go addition |
| `network-connectivity operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `network-connectivity operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `network-connectivity spokes accept` | hidden in gcloud-python, or a gcloud-go addition |
| `network-connectivity spokes create` | alpha/beta/preview only in gcloud-python |
| `network-connectivity spokes reject` | hidden in gcloud-python, or a gcloud-go addition |
| `network-connectivity spokes update` | alpha/beta/preview only in gcloud-python |
| `network-management operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `network-management operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `network-management operations wait` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security authorization-policies create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security authorization-policies describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security authorization-policies update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security authz-policies create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security authz-policies update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security backend-authentication-configs update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security client-tls-policies create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security client-tls-policies describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security client-tls-policies update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies rules create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies rules describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies rules update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security gateway-security-policies update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security security-profiles create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security security-profiles update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security tls-inspection-policies create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security tls-inspection-policies describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security tls-inspection-policies update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security url-lists create` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security url-lists describe` | hidden in gcloud-python, or a gcloud-go addition |
| `network-security url-lists update` | hidden in gcloud-python, or a gcloud-go addition |
| `network-services multicast-consumer-associations export` | hidden in gcloud-python, or a gcloud-go addition |
| `network-services multicast-consumer-associations import` | hidden in gcloud-python, or a gcloud-go addition |
| `network-services multicast-group-consumer-activations export` | hidden in gcloud-python, or a gcloud-go addition |
| `network-services multicast-group-consumer-activations import` | hidden in gcloud-python, or a gcloud-go addition |
| `parametermanager parameters versions access` | hidden in gcloud-python, or a gcloud-go addition |
| `policy-intelligence simulate orgpolicy create` | hidden in gcloud-python, or a gcloud-go addition |
| `policy-intelligence simulate orgpolicy describe` | hidden in gcloud-python, or a gcloud-go addition |
| `policy-intelligence simulate orgpolicy list` | hidden in gcloud-python, or a gcloud-go addition |
| `privateca locations describe` | hidden in gcloud-python, or a gcloud-go addition |
| `privateca operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `privateca operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `recommender insights mark-active` | alpha/beta/preview only in gcloud-python |
| `recommender insights mark-dismissed` | alpha/beta/preview only in gcloud-python |
| `recommender recommendations mark-active` | alpha/beta/preview only in gcloud-python |
| `redis clusters add-token-auth-user` | hidden in gcloud-python, or a gcloud-go addition |
| `scc assets update-security-marks` | hidden in gcloud-python, or a gcloud-go addition |
| `scc bqexports describe` | hidden in gcloud-python, or a gcloud-go addition |
| `scc custom-modules etd create` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules etd delete` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules etd describe` | hidden in gcloud-python, or a gcloud-go addition |
| `scc custom-modules etd describe-effective` | hidden in gcloud-python, or a gcloud-go addition |
| `scc custom-modules etd list` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules etd list-descendant` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules etd list-effective` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules etd update` | alpha/beta/preview only in gcloud-python |
| `scc custom-modules sha describe` | hidden in gcloud-python, or a gcloud-go addition |
| `scc custom-modules sha describe-effective` | hidden in gcloud-python, or a gcloud-go addition |
| `scc manage settings describe` | hidden in gcloud-python, or a gcloud-go addition |
| `scc manage settings update` | hidden in gcloud-python, or a gcloud-go addition |
| `scc muteconfigs describe` | hidden in gcloud-python, or a gcloud-go addition |
| `scc operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `scc operations list` | hidden in gcloud-python, or a gcloud-go addition |
| `scc posture-operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `scc posture-operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `scc posture-operations list` | hidden in gcloud-python, or a gcloud-go addition |
| `scheduler operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `scheduler operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `scheduler operations list` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions authz-extensions export` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions lb-edge-extensions export` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions lb-route-extensions export` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions lb-traffic-extensions export` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions wasm-plugins export` | hidden in gcloud-python, or a gcloud-go addition |
| `service-extensions wasm-plugins import` | hidden in gcloud-python, or a gcloud-go addition |
| `source-manager instances update` | hidden in gcloud-python, or a gcloud-go addition |
| `source-manager locations describe` | hidden in gcloud-python, or a gcloud-go addition |
| `source-manager operations cancel` | hidden in gcloud-python, or a gcloud-go addition |
| `source-manager operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `source-manager operations wait` | hidden in gcloud-python, or a gcloud-go addition |
| `sql connect mysql` | hidden in gcloud-python, or a gcloud-go addition |
| `sql connect psql` | hidden in gcloud-python, or a gcloud-go addition |
| `sql connect sqlserver` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances list-server-cas` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances reschedule-maintenance` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances reset-async-replica-lag` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances start-replica` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances stop-replica` | hidden in gcloud-python, or a gcloud-go addition |
| `sql instances verify-external-sync-settings` | hidden in gcloud-python, or a gcloud-go addition |
| `sql ssl server-ca-certs add` | hidden in gcloud-python, or a gcloud-go addition |
| `sql ssl server-ca-certs remove` | hidden in gcloud-python, or a gcloud-go addition |
| `sql users patch` | hidden in gcloud-python, or a gcloud-go addition |
| `storage folders rename` | hidden in gcloud-python, or a gcloud-go addition |
| `storage service-agent describe` | hidden in gcloud-python, or a gcloud-go addition |
| `vmware announcements describe` | hidden in gcloud-python, or a gcloud-go addition |
| `vmware locations describe` | hidden in gcloud-python, or a gcloud-go addition |
| `vmware operations delete` | hidden in gcloud-python, or a gcloud-go addition |
| `workflows executions create` | hidden in gcloud-python, or a gcloud-go addition |
| `workflows executions delete` | hidden in gcloud-python, or a gcloud-go addition |
