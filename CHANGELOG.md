# Changelog

## Unreleased

- Add `astro credentials list|rotate|status|stop|resume` (platform #3042): see the credentials Astrolift keeps, and rotate all of them or any selection. `rotate` only shows what it would do until `--yes`, and `--plan` holds it to what was shown.
- Manage SSO providers, connector approvals, authentication policies, authenticators, step-up PINs, and browser sessions with astro auth.

## 0.18.1 — 2026-12-02

- Add `--with-secrets` to `astro agent env-spec rm` (platform #2953): also delete the stored secret values that only this environment's own references name, so a per-run environment does not leave its secrets in the store. A value another environment references, a managed-service one and a `#field` view are left. Needs `secret.write`; if a value cannot be deleted the environment is kept. Without the flag the command is unchanged, and a platform without the feature is named in one line.

## 0.18.0 — 2026-12-02

- Add `astro database users list|create|set-access|rotate-password|show-password|drop` (platform #2945, `show-password` #2949), alias `astro db`: manage the users of a managed PostgreSQL service, named by its GUID. Astrolift creates each user with SQL as the database's owner, generates its password, prints it on `create` and on `rotate-password`, and keeps it in the platform's secret store; `show-password` reads it back, which is audited. `create` gives read access, or read and write with `--access write`, which needs `secret.approve`. `drop` needs `--yes` and hands what the user owned to the owner. A platform without the feature is named in one line.
- Add `astro database owner-login allow|stop <service-GUID>` (platform #2949): allow or stop handing a database's owner login to agent runs. It applies only while the database has no managed users, and needs `secret.approve`. The owner login does not expire and cannot be taken back from a run.

## 0.17.0 — 2026-12-01

- Add `--credential ENV_VAR=kind:scope` (repeatable) and `--no-credentials` to `astro agent env-spec upsert` (platform #2941): declare the short-lived credentials the platform's broker issues to each run of an environment. The flags given replace the spec's list, omitting both leaves it as it was, and setting or changing it needs `secret.approve`. Needs a platform at or after #2941; an older one is never sent the field unless a flag is given.

- Add `astro nvke agent install-plan node-platforms prepare|review|retry-preparation`, with exact source reviews, explicit runtime/node scope, canonical byte budgets and private metadata recovery journals. Observations keep continuation unauthorized (#214).

- Add organization-owned NVKE management commands: the 88-action controller/tenant/operator/datastore vocabulary, site and credential configuration, native schema discovery, paginated operation metadata, private recovery files, readiness-aware waiting, cancellation and explicit reconciliation. Preserve all native JSON fields and opaque versions. Sensitive results require an explicit private output file or stdout opt-in. Bootstrap/access/telemetry and live controller qualification remain in progress (#211).

- Add `astro agent artifact <task-id> <name>` (platform #2488): print one artifact a run attached to its result (a JUnit report, coverage, a conformance report or another text file) as stored, through `agentTaskArtifact`, or write it with `-o <file>` with mode 0600. The content is checked against the SHA-256 the server reports before anything is printed or written; a mismatch prints nothing and exits 1. `--json` prints the artifact record, or with `-o` the file it wrote. An unknown name points at `astro agent inspect`, which now lists the task's artifacts with their kind, media type, size and SHA-256, also under `--json`. A server older than platform #2488 leaves the list out of `inspect`, and `artifact` says so in one line.
- Add `astro project rename`, `astro project delete` and `astro app move` (platform #2479). `project rename <project>` changes a project's slug (`--slug`), display name (`--name`) or both through `updateProject`, which checks that the slug is free in the project's team. `project delete <project> --yes` deletes a project through `softDeleteProject`; without `--yes` nothing is sent. The platform refuses while the project still has apps, managed resources or shared secret bundles, and the command prints that refusal as given and exits 1. `app move <app-slug> --project <project>` moves an app to another project through `assignAstroliftAppToProject`, as the console's Settings › Assign project does; the app joins that project's team, and the command prints the project and team it left and the ones it is in now. A project is named by slug or id, and a slug that two teams use is refused until it is given as the id. `--json` prints each result.
- Add `astro app set-source <app-slug> --source-repo <owner/name>` (platform #2478): point an app at its GitHub repository's new name after a rename, or at another repository, through `setAppSource`, guarded by the app's version as read. It prints the previous and new repository and each autowire step (CI workflow, webhook, secrets), with `astro ci setup <app-slug>` as the retry when one failed or nothing could be wired; `--json` prints the result. A refusal, such as a repository outside the organization's GitHub App installation, is printed with its field and exits 1.
- `astro app show` prints `Connection:` under `Source:`: whether the organization has a source connection for the repository's owner (`connected`, `not connected` with the console step that adds one, or `unknown`), from `astroliftApp.sourceConnection` (platform #2579). A server without the field still answers the earlier read, and the connection reads as `unknown`, also under `--json`, instead of disappearing. `astro scm list` refused for the sign-in's scopes now says it needs `scm.read`, which only `astro auth login --scope admin` carries, with the same credential advice under `--json` that the Zentinelle reads give; an account refusal is left as the server said it. Registering a repository the platform cannot read is refused by the platform itself, with the missing connection named in the error `astro app register` prints.
- Add `astro app reprovision` (platform #2573): re-render an app's platform resources from current state and re-apply them against the running image through `reprovisionApp`, with no build or image change. It prints each environment's reachability and the objects it created and updated, or `unchanged`. `--env` limits it to one environment, and `--wait` polls the app's `reachabilityStatus` until it is reachable within `--timeout` (default 5m), exiting 1 on a timeout or when the app needs a reprovision or has no managed domain. A server without `reprovisionApp` is named in one line before anything runs. `app list` gains a REACHABILITY column and `app show` a `Reachability:` line; a server without the field reads as before.
- Security sweep (#191): move to Go 1.25 and bump helm 3.16.3→3.20.2, x/crypto 0.27.0→0.55.0, x/net 0.26.0→0.58.0, x/oauth2 0.21.0→0.36.0, gRPC 1.65.0→1.83.2, containerd 1.7.23→1.7.36, klauspost/compress 1.17.2→1.18.7 and gorilla/websocket 1.5.0→1.5.4 (pseudo-version), clearing the open Dependabot alerts. Helm 3.20.2 drops the docker/docker, docker/cli, docker/distribution and moby/spdystream modules, which clears the alerts that had no published fix. The man-page normalizer also handles go-md2man 2.0.6's first-flag layout; `astro-ci-setup(1)` loses an `.RS`/`.RE` indent around its numbered list. Builder and source Dockerfiles use `golang:1.25-alpine`.

## 0.16.0 — 2026-10-26

- Compile ready brain stories into pinned agent-dispatch envelopes with their context recipe, references, acceptance tests and target identity; add a no-dispatch preview (#180).
- Inspect committed brain task DAGs with `astro plan ls/show`: exact Git revision, source identity, story states, expanded dependencies and blockers (#181).

- Fix `ci status` to accept a deployment GUID from `ci deploy` and use the served deployment-status route; HTTP failures no longer print raw server bodies (#185).
- Make `self-update` a login-free preview alias for `update --dry-run`, including JSON output (#183).
- Add explicitly consented Zentinelle read login with an old-server capability refusal; audit export and writes retain their separate authority (#179).


- Retire monetary CLI surfaces (platform #2464): remove organization and project-resource cost commands and monetary model-usage fields. Preview `show --resources` requests only CPU, memory and pod measurements and replaces `--cost`; upgrade with the matching resource-only server schema. Zentinelle usage retains requests and per-model token counts where the actual server API and connection are available.

- Temporary apps (#168): registration and brain-hosted apps accept `--ttl` or `--expires-at`, and registration honors manifest `[app] expires_in`. Add `app extend --by|--until`, confirmed `app expiry --clear`, an EXPIRES column, `app list --temporary`, and JSON expiry/capability state. Expiry writes require `apps.temporary_expiry`; server permissions, fresh verification and organization policy remain authoritative.
- Embed the canonical `temporary-apps` and `agent-inbox` API and usage guides for offline `astro docs` search/show/export.
- Add `astro inbox list|show|reply|follow` for agents' messages addressed to the current person (platform #2434). Reads retain thread/message identity and pagination; explicit `show --mark-read` marks only that message. Replies preserve a request UUID for recovery and distinguish route acceptance from delivery/execution. Follow reconciles paged HTTP reads with deduplication, bounded transient retries, cancellation and explicit window limits. Requires `agents.messages` and the person's existing Astrolift credentials.

## 0.15.0 — 2026-10-25

The release was prepared but not published after the documentation gate refused stale embedded guides. These changes are included in 0.16.0.

- `astro brain connect` builds the MCP URL from the environment URL the server issues and appends `/mcp`, as the web console does. It looked for a `/mcp` URL among the issued endpoints, never found one, and failed with `the server issued no MCP endpoint` on every install (#186).

- `astro agent inspect` and `astro agent logs` gain governance lines when the working organization is connected to Zentinelle. Inspect adds the task's agent's policies in effect and its last 24 hours of blocks, violations and approvals (a `governance` field with `--json`); logs end with that agent's blocks, violations and approvals in the task's time window, each line marked `[governance]` (not under `--follow`). An older server shows nothing new; an unconnected organization or a refused read gives the same one-line reason as `astro policy` and `astro audit` (#113).

- `astro auth login --scope admin` asks for full administrative access (`client_kind=cli-admin`). Only the platform operator can approve it, and the sign-in lasts 12 hours; after that the CLI asks for `astro auth login` again, as it does for any expired session (#174, platform #2448).

- `astro agent dispatch --brain <slug>` (repeatable, at most 10) gives a run semantic layers to read besides its agent's own (`brainSlugs`); duplicates and an eleventh brain are refused before any call. `astro agent inspect` lists the run's brains with their source and when and why each was revoked, and the new `astro agent show <agent-slug>` shows an agent's `brains` and `brainsAllowed`. A server older than platform #2432 refuses `--brain` in one line; inspect leaves the brains out and show says the server is older (#173).

- Cut Release checks the embedded docs against astrolift-docs main before tagging and names the stale files, so a docs merge no longer burns a version number as it did v0.14.0. The Portable docs drift workflow now opens or updates one verified "Refresh embedded docs" PR from `chore/refresh-embedded-docs` when it finds drift (#172).

- `astro brain share <slug> --agent <a>` shares a semantic layer with an agent, viewer only, and `astro brain unshare <slug> --agent <a>` stops it. Runs of that agent nobody launched (schedule, loop, webhook, workflow stage) then read the layer as the agent when the agent also lists it in `brains` or `brains_allowed`; runs a person launches still read as that person. `astro brain show` lists the agents a layer is shared with (`agentShares` with `--json`). Name a team or an agent, not both. On a server older than platform #2449, `show` reads as before and `--agent` refuses in one line before any write (platform #2449).

- `astro version-check` reads the selected server's public install discovery (`astroliftServerInfo` at `/app/gql/config/public/`) instead of `/api/cli/v1/compat/<version>/`, a route the platform never served, so it no longer fails with an HTML 404 page. It sends no credentials and works before `astro auth login`. A server without public install discovery, or one that does not advertise `server_info.handshake` there, is reported as unsupported with that capability named, and the command exits 1. With `--json`, stdout carries the result (`compatible`, `cliVersion`, `server`, `apiUrl`, `serverVersion`, `apiVersion`, `requiredCapability`, `reason`) for an unsupported server too, and a check that cannot finish prints one JSON error on stderr (#178).
- Zentinelle reads say which sign-in they need (#179). The server checks a sign-in's scopes before the account's roles, and neither the default `astro auth login` nor `--scope clusters` carries a Zentinelle permission, so `astro zentinelle status`, `agent usage`, `policy` and `audit` are refused with `api token scope does not allow this permission` even when the account holds the permission. That refusal now names the permission and the sign-in that carries it: only `--scope admin` today, which only the platform operator can approve. An account refusal is shown as the server gave it. Under `--json` these commands report any error as one JSON object on stderr (`error` with the server's code, reason and permission; `credential` with `permission`, `loginScope` and `hint`) and exit 1. The JSON errors of `astro whoami` and `astro perms diagnose` also keep the refused `permission`. `astro auth login --help`, `astro zentinelle --help` and the README say what each sign-in carries. A least-privilege Zentinelle read sign-in needs a server scope first.

## 0.14.1 — 2026-10-16

- The offline manifest guide (`astro docs show manifest`) covers `[ingress] max_body_size` and how each edge handles a request body, matching astrolift-docs main. v0.14.0 was tagged but never published: its release build stopped at this docs check, so 0.14.1 is the first release with `astro brain`.

## 0.14.0 — 2026-10-16

- Add `astro brain` to set up, host and manage semantic layers (Mimwell brains): `list`, `show`, `status`, `connect`, `create`, `share`, `unshare`, `host-app`, `rebuild`, `substrate` and `delete`. `connect` prints an MCP client config (`--format mcp|claude|env`) with a fresh 15-minute read token and writes it to a 0600 file with `--write`; `create` scaffolds a repository from the verified Mimwell edition, registers it and deploys it, and `--wait` follows it; `share --access editor` grants the app's deployer access and owners are never granted here; `share`, `substrate` and `delete` ask first unless `--yes`. A server older than platform #2424 says so in one line.

## 0.13.0 — 2026-10-16

- `astro app register` detects the build context of a monorepo app. A manifest in a sub-directory (`--manifest-path src/web-portal/astrolift.toml`) builds from that directory with its `Dockerfile`; a manifest that sets `build_context` or `dockerfile_path` itself keeps the repository root, so its own paths apply. Interactively, register shows both and asks `Use this? [Y/n/edit]`; `--build-context` and the new `--dockerfile` (`--dockerfile-path` still works) set them without asking, and `--yes`, `--no-prompt` or a stdin that is not a terminal takes the detection. The confirmed context is always sent, so older control planes store the same one. `--build-context` no longer says "platform_build only": the managed GitHub CI workflow builds from it under `ci_pushed` too (#159).

- Add `astro app set-build-context <app> <path> [--dockerfile <path>]` to change where an existing app is built from, through `updateApp` with the version it read. Apps registered before detection build from the repository root and keep doing so until changed. It prints how to push the CI workflow again (`astro ci setup <app> --skip-webhook --skip-secrets`, which leaves the deploy token alone) (#159).

- Add `astro agent usage`, `astro policy ls|show` and `astro audit tail|export` over the control plane's Zentinelle reads: model usage and cost by agent, project or team with `--since`, the policies in effect for an agent or project, and the evidence and audit stream, paged, followed or exported as NDJSON or CSV. The CLI asks the server once per run whether the working organization is connected (`astroliftZentinelleCapability`); until it says so the commands are hidden from help, and running one on an older server or an unconnected organization refuses in one line (#113, platform #1888).

- Add `astro app manifest push [app]` and `astro app manifest pull [app]` to settle a staged manifest draft without the web Config page. `push` opens a pull request with the draft (`pushManifestToRepo`) and prints its URL; it never writes the top-level `[env]` app secrets to the repo, and a draft that only changes `[env]` has nothing to push (platform #2412). `pull` replaces the draft with the repo's manifest (`syncManifestFromRepo`) and keeps the staged `[env]` secrets (platform #2410). Both prompt unless `--yes` is given and refuse without it under `--no-prompt` (#159).

- README matches the binary: it no longer shows `astro app tokens`, `astro operator provider` or `astro operator federation`, which have no usable commands, or release baselines such as v0.7.2 and v0.10.0. It documents `app environments`, `app manifest` and `ci setup`. A test now fails when the README shows a command or flag this build does not have (#159).

## 0.12.0 — 2026-10-15

- `astro exec` and `astro app exec` open the auto-resolved pod's primary container. They took the first entry of `containerStatuses`, but the control plane lists init containers first and the kubelet orders the rest by name, so a pod with an init container, or a sidecar named before the app's container, got the wrong one. A session in a finished init container fails inside the cluster and came back as exit code 1 with nothing printed. Auto-resolution no longer falls back to a pod that is not ready and Running; it refuses, naming the app, environment and workload it looked in and listing the pods it found. A non-zero exit is now reported on stderr with its pod and container, and a session that closes without an exit status is an error instead of exit 0. `--environment` and `astro box attach` pick the primary container the same way.

- Add `astro app environments list|create` (alias `env`). `create <name> [app] [--cluster <slug>]` adds an environment to a registered app through `createAppEnvironment`, which needs a control plane with platform #2398; `list` works against any. Before, environments came only from registration and repo resync.

- Add `astro zentinelle gateway-url <url>` (and `--clear`) and `astro zentinelle connect --gateway-url` to point cluster gateways at a private, in-cluster Zentinelle address; running gateways are redeployed. The field is sent only when used, so older control planes are unaffected (platform #1905).

- `astro app register` prints the server's advisory when no organization GitHub connection is recorded on the source repository's owner. The field is requested only from servers advertising `scm.registration_owner_warning` (platform #2297).

- Add `astro zentinelle status|connect|disconnect` and `astro zentinelle cluster register|unregister|enable|disable|rotate` over the control plane's Zentinelle API, with `--json` and confirmation for the destructive verbs (#113).

- Add `astro box images`, the images environment specs run, and `astro auth status --json`, which reports `capabilities.box.customImage` when the server enforces `agent_box.custom_image` (#86).

- Add `astro skill` for the organization skill catalog: list and inspect skills with their origin and tools, import a repository's astrolift.toml, and register, update or remove skill-repository sources, all against the working org with `--json` (#148).

- Embed the native Bedrock connection guide as `native-models`, with `bedrock`
  and `native-model-connections` aliases. Explain default-off global enablement,
  exact source/placement discovery, shared app policy and workload-identity
  reconciliation without treating metadata or IAM configuration as inference.

- Add an offline `organization` guide, with `org`, `teams` and `membership`
  aliases, covering reviewed membership changes, inherited/provider access,
  permission ceilings and lost-response recovery. Include the matching additive
  GraphQL reference in search, export and agent onboarding (platform #2273).

- Add release-matched model-hosting knowledge for admin Hugging Face connections,
  immutable local imports, pinned vLLM 0.15.1 admission, readiness and app
  subscriptions. Document safe metadata reads through the existing GraphQL CLI
  and explain the required authority, configured storage and observed launch.

- Select reviewed agent and collector installations directly with `--cluster-id`
  for scoped credentials, without operator inventory discovery. Preserve original
  request tuples on recovery and optionally verify status receipts against the
  selected cluster. Slug discovery still requires `cluster.register`.

- Install cluster agents through the server's private network using a durable
  reviewed request file. Recover the original operation after lost replies and
  expose exact installation status with authenticated heartbeat confirmation.
  Preserve the original cluster and provider source proof on every replay;
  refuse a missing source proof without replacing an uncertain request.
  Show incomplete previous-deployment retirement even after the replacement's
  heartbeat is confirmed.
  Refuse local kubeconfig/key-rotation fallback on older servers (#1696).

- Review, install and inspect the exact server-owned CloudWatch collector using
  a private original request tuple; preserve UUID/version/source/retention after
  lost replies. Expose post-pod-loss activation separately from ongoing health.
  Require credential-free public capability discovery before collector or agent
  installation, with no local or broader-credential fallback (#1706, #1696).
- Embed reviewed collector setup, reader-policy handoff, recovery and bounded
  Linux EC2 coverage guidance in the offline documentation.

## 0.11.2 — 2026-10-04

- Bundle searchable install-alert SMTP setup and test knowledge, including current operator/source review, event preferences and recovery without ambiguous resends (#2289).

## 0.11.1 — 2026-10-04

- Restore managed-domain list/create/update compatibility with older servers. Read the domain version only for new exact-domain diagnostic commands, and omit unavailable versions from legacy JSON output (#2287).

## 0.11.0 — 2026-10-04

- Add exact versioned server-side Domains/DNS diagnostic commands and offline Cloudflare connection and SES email-delivery guides, including safe recovery and explicit read-only/provider limits.

## 0.10.1 — 2026-10-03

- Embed an exact-environment logs/traces guide with scoped availability and trusted
  collector attribution; document additive preview live/export source proof and
  original-requester/credential downloads. Existing CLI log polling is unchanged
  (platform #2257, #2260).

## 0.10.0 — 2026-10-02

### Added

- Author bounded workflow back-edges, review loops, nested workflow and serial
  collection stages, and per-stage attempt caps; inspect recorded rounds, attempts,
  and return causes. Bundle the matching canonical guides and skills for offline CLI
  use (#2156).

## 0.9.0 — 2026-10-02

- Read preview GUIDs and their persisted environment identity directly, with
  explicitly requested pricing and reviewed log routes that never infer a
  replacement from a hostname or environment name (#2206).
- Page project resources, resource consumers and app services. Default lists
  retain JSON arrays; `--page` returns one bounded continuation envelope. Show
  credential-free exact owner/placement metadata, require fresh context on
  existing-resource writes, and preserve attachment-only detach through exact
  visible-owner discovery rather than a catalogue scan (#2207).
- Bundle 18 offline guides, adding exact previews and workload measurement scope.
  Keep canonical documentation and the platform skill byte-identical to their
  reviewed source; document collector, instrumentation and redeploy requirements.

- The public release installer supports anonymous latest or pinned downloads when
  no GitHub credentials are configured. Mirrors and authenticated downloads remain
  available; checksums are verified before installation, and access errors identify
  missing releases, rejected authentication or rate limits. The canonical and offline
  installation guides document the same behavior (#134).

## 0.8.0 — 2026-10-02

### Added

- Review and start exact workflow definition GUIDs with revision/schema proofs,
  typed JSON inputs, secret references and actor-scoped saved request identities.
  Recover lost replies without reopening inputs or submitting replacement work.
- Start pipelines with saved request keys, inspect bounded run pages, reconcile
  original submissions and cancel exact recorded versions and engine IDs.
- Review and control explicitly selected app environments. Selected-environment
  shells require current workload/pod/container admission before sending input.
- Search 16 bundled release-matched guides offline with bounded text snippets,
  JSON output and portable command/man-page exports.

### Changed

- `agent run` now accepts an exact definition GUID, `--request-file` and `--yes`.
  Use `--inputs-file` or legacy `--input @file`; new literal inputs and slug-only
  starts are refused. Existing request files perform read-only recovery.
- `agent run --wait` pins the verified receipt's execution and engine identities;
  JSON emits one metadata object and retains known receipts on uncertain outcomes.
  Engine completion and task cleanup remain separate.
- Protect credential and recovery files with POSIX mode `0600` or an actual
  Windows current-user/SYSTEM protected ACL. Explicit login may securely replace
  an owned legacy Windows credential file; recovery files are never replaced.
- Require native Windows ACL and recovery tests before tagging or publishing,
  in addition to Linux verification and canonical documentation parity.

## 0.7.2 — 2026-10-01

### Added

- Register signed final agent-task notifications with `agent dispatch`
  callback URL, signing-secret reference, correlation ID, and FULL/NOTIFY mode.
- Configure organization callback hosts and signing keys through
  `agent callbacks show|configure|secret-set`, and replay a settled final event
  with `agent callbacks redeliver` without executing the agent again.
- Show callback status, attempts, and safe last error on task reads. Ordinary
  dispatch and read-only additive-field fallback preserve older-server support;
  callback commands require the compatible completion-callback API.
- Bundle callback, capability, app, agent, workflow, and shared-service setup
  guides. Offline export and onboarding retain links between bundled guides,
  with public links for unbundled references.

### Changed

- Accept callback signing keys only from a file or standard input, validate their
  UTF-8 size, and suppress reflected signing-key errors.
- Document organization GUID-scoped agent secrets, native app-secret commands,
  workflow activation, and shared-service project/cluster attachment boundaries.
- Describe public GitHub release archives and checksum verification accurately.

- Reconcile the embedded prerequisite chart with canonical opscode chart 0.1.1,
  retaining cert-manager fixes and adding its existing OpenSearch operator/node
  sysctl support. Refresh requires an exact published source revision; offline CI
  verifies the complete committed source/archive inventory instead of silently
  copying an unrelated sibling checkout.

## 0.7.1 — 2026-09-30

### Added

- `astro onboard` installs the bundled skills and offline guides and writes
  MCP configuration for the selected install; `--dry-run` reports the plan
  without changing files or performing authentication.
- `astro api graphql` runs a document with the selected server credentials
  and explicit or saved organization; unknown organizations fail before the
  request is sent.
- `astro box ensure --image` accepts an explicit image for a one-off box.
  This does not supply the cluster image catalog or separate custom-image
  capability requested by CLI #86; that acceptance remains open.
- `astro apply -f <file.toml>` creates or updates declared agent environment
  specs and supports a write-free `--dry-run`; env-spec upsert also exposes
  `--non-root` without changing omitted settings.
- Exact workflow executions can be inspected, watched, stopped and cleaned
  up, including recorded stage history. Workflow imports support `--replace`,
  new manifest imports are activated before launch, and `workflow gate`/`gates`
  expose pending approval gates.
- Project resources expose cost and provider links.

- Add `astro whoami [--permissions]` with server-verified identity in the
  verified selected organization. The optional account grant summary is
  explicitly informational, not target authorization or credential limits.
- Correct `astro perms diagnose [app-slug]` to the actual account grant and
  role-binding queries; `--permission` optionally retrieves the existing
  account diagnostic trace on an app GUID or explicit scope. Preserve denied
  verdicts and reasons without approving or preflighting another operation
  (app #1867 remains partial).
- Preserve safe typed GraphQL/HTTP errors, including declared version metadata,
  and emit structured retrieval errors on stderr for JSON identity/permission
  inspection. Exclude raw error bodies, arbitrary extensions and GraphQL debug
  response dumps; redact the current bearer value from reflected diagnostics.

- Add `agent send --request-id` and `agent input-receipt` to recover queued
  steering after a lost reply without submitting a duplicate instruction.

- `astro agent env-spec upsert --box-workspace[=false]` explicitly changes box
  setup without overwriting it when omitted. Box wait timeouts name workspace
  setup as a possible cause (#112).

- `astro operator domains list|create|update|verify` audits and manages visible
  organization-owned/platform-shared DNS zones (#92). Creation explicitly
  defaults to `tenant_apps`; sparse updates preserve unrelated config. JSON
  exposes ownership, defaults, provisioning and TXT proof, and verification
  exits nonzero while proof is pending. Shared writes remain server-authorized.

- `astro app register --manifest-raw` sends the local manifest when source
  connections cannot fetch the repository (#90).
- `astro app set-build-mode` changes the mode and strategy together without
  overwriting the saved Dockerfile or build context (#89).

- Stop task cancellation and box removal when confirmation input fails, and
  reject an update whose extracted binary cannot be closed successfully.

- Show agent startup diagnostics during task inspection and box waiting, and
  preserve them in task/box JSON. Reads fall back on older servers without
  hiding permission or transport failures or retrying mutations.

- `astro app access show|allow|deny|clear [app] [--group g] [--user email]`
  restricts who may enter an app behind central auth (astrolift-app#2132). A
  change that would lock someone out names them and asks first (`--yes` to
  skip); an app whose astrolift.toml sets `[ingress.access]` is left to the
  repo.

- `astro auth-users list|create|set-password|reset-password|disable|enable|delete|groups|group-create <cluster> ...`
  manages who can sign in to the apps behind a cluster's central auth
  (astrolift-app#2131). Passwords come from a hidden prompt or
  `--password-stdin`, never a flag; `create` without one has the provider
  email a temporary password. `astro auth login --scope clusters` now also
  asks for `manage:auth-users` and `write:app-access`.

- `astro auth login --scope clusters` asks for the CLI's usual scopes plus
  `write:clusters` and `manage:clusters` (astrolift-app#2120), so an operator
  can set a cluster's config or run its recipe without minting an admin token.
  The approval page lists the scopes asked for. Needs a server with #2120.

- Add per-command `--server` selection for registered endpoints and their
  credentials without changing the saved default. Reject conflicting endpoint
  overrides before using credentials. Box attachment, removal, and exec honor
  the selected organization in HTTP requests and terminal WebSocket handshakes
  (#100).

- Implement `astro app secrets` (`list`/`create`/`delete`, over
  `setAppSecret`/`deleteAppSecret`), `astro app events` (`list`, also runs
  bare), `astro app services list`, and `astro app domains list` against the
  real GraphQL API. All four previously printed the generic sub-resource
  placeholder ("Subcommands typically include...") and did nothing. `secrets
  list` returns metadata only and never a value; `create`/`delete` report a
  queued proposal id instead of an applied write on installs that require
  secret-change approval. `services`/`domains` are read-only for now; managed
  service provisioning remains `astro project resources`
  (calliopeai/astrolift-cli#91, calliopeai/astrolift-cli#99).

### Fixed

- `astro auth logout` attempts to end the selected device-flow session at
  the server before clearing local credentials; unreachable servers produce
  a warning while local logout still succeeds.
- Agent log following survives a rolling tail window; task inspection
  exposes recorded failures and task operations retain organization selection.
- Bootstrap launch fields match the API, failed bootstrap releases roll back,
  and prerequisite chart handling installs the CRDs before dependent issuers.

- `astro app deploy` allows omitting `--image-tag` for platform builds and apps
  using manifest images. The API resolves platform builds to a commit before
  scheduling or approval and uses that SHA as the default image tag. `--ref`
  selects a branch, tag, or commit; the response includes the resolved commit.
  CI-pushed apps still require an explicit image tag (#94).

## 0.7.0 — 2026-08-21

### Changed

- `astro app init` scaffolds the web workload with `is_public = true` (plus a
  comment pointing internal services at `false`). A scaffolded hello-world app
  previously registered private — no Service, no Ingress, no route — and the
  platform deployed it unreachable out of the box
  (calliopeai/astrolift-cli#79).

### Fixed

- `astro exec --app <slug>` now names the right verb when the slug turns out to
  be an agent-box: `box-… is an agent-box, not an app. Use: astro box attach
  box-…`. A settled box points at `box ensure` instead, since it needs starting
  rather than attaching.

  A box is not a registered app, so it resolves to no app pods and the old
  message was `no running pods for app` — true about the wrong subject, and
  read by anyone following calliopeai/astrolift#128's own text, which still
  shows the `astro exec --app X -- claude` form. Someone hits that against a
  box that is running fine and concludes it is broken.

  Deliberately a hint on an already-failing path, not a fallback: `exec` is the
  app verb and `box attach` is the box verb, and the split is kept rather than
  papered over. The lookup costs one query, only when the exec was going to
  fail anyway, and stays silent when it cannot be made — an older control plane
  or a missing grant leaves the original error intact rather than replacing it
  with a guess.

## 0.6.1 — 2026-08-18

### Added

- `api.ErrSchemaMismatch`: a sentinel for "the server's schema does not have
  what this query asked for", classified where the GraphQL error array is
  already parsed rather than by re-parsing a formatted message at each call
  site. Callers adapt with `errors.Is`.

  It exists because a GraphQL server rejects the *whole* query on an unknown
  selection instead of returning a partial result, so a client cannot discover
  a field's absence by inspecting the response — recognising the failure is the
  only way, and every caller that wants to adapt would otherwise reimplement
  the same fragile string matching. Having it lets this repo's releases and the
  control plane's move independently, with no cutover to choreograph.

  Deliberately narrow, and tested for the narrowness: a permission denial, a
  not-found, or a transport failure must never wear it, and a batch mixing a
  schema complaint with a real error is not a mismatch either — otherwise a
  caller's fallback path would silently discard the real problem.

### Fixed

- `astro box attach` resolves a box's pod in a way that survives the control
  plane changing underneath it. Three steps, cheapest first: the row's own
  `podName` when it carries one (free, and the normal case on a current
  server); then `agentBoxPods`, gated on `agent_box.attach`, the same grant
  that authorizes the attach; then a blank pod so the existing resolver runs.

  astrolift-app#1482 closes the `astroliftAppPods` door that answered a box
  slug — correctly, since a second door gated on `app.read_logs` was also
  leaking box pods into an unrelated workload breakdown — but 0.6.0 relies on
  it whenever `podName` is blank, which happens before the first sweep after a
  pod comes up and whenever the best-effort stamp swallowed a failure.

  Also passes the resolved container name rather than an empty one.

## 0.6.0 — 2026-08-18

### Added

- Add the `astro box` command group — `ensure`, `ls`, `rm`, `attach` — for
  agent-boxes, the warm containers an interactive agent session attaches to.
  Unlike `agent dispatch`, which starts a batch run that ends, a box holds a
  tmux session open and waits, so the agent survives a dropped connection, an
  IDE restart, or a closed laptop.

  `ensure` is idempotent rather than a create: it is what a button calls, so
  pressing it twice attaches to the box you already have instead of starting a
  rival one on a second node, and a box that was idle-reaped restarts under the
  same slug so a stored address keeps working. Name what to run with `--agent`
  (a registered agent whose run mode is `persistent`) or `--env-spec` (the
  image and the secret packet). `--idle-timeout` accepts `90m`, a number of
  seconds, or `never`; an unset flag sends nothing rather than a zero, because
  zero is the never-reap sentinel and inventing one would quietly pin a node.
  `ls` shows warm boxes only, `--all` includes settled ones.

  `attach` cannot work end to end yet: the control-plane exec relay admits
  registered apps only, and a box is not one, so a healthy box fails as a
  permission error. Tracked in calliopeai/astrolift#129. The failure is left
  raw deliberately — an earlier revision explained the gap and offered a
  `kubectl exec` fallback, which reads correctly today and becomes a lie the
  moment #129 lands, telling someone with a genuine permission denial that the
  platform does not support boxes. Unhelpful beats confidently wrong.

  Requires the `ensureAgentBox` / `destroyAgentBox` / `agentBoxes` / `agentBox`
  surface from astrolift-app#1475.

## 0.5.0 — 2026-08-16

### Added

- Add `astro workflow run-cancel` and `astro workflow run-show`, control and
  stage-level detail for a run that is already in flight. `run-cancel` is
  cooperative by default, so a run that owns external resources tears them
  down; `--terminate --reason <text>` escalates to a hard kill for a wedged
  run. A run that is already terminal is refused before anything is sent, and
  an RBAC denial reads as "not permitted" rather than a transport error.
  `run-show` prints each stage's order, kind, role, status, attempt, and
  timings, and for a `human_gate` its gate state plus the approvers the stage
  declares — "waiting on approval, and on whom" as read-only platform truth.
  Both take the workflow slug and default to the newest run (`--run <guid>`
  selects another): the control plane has no by-guid run resolver. Requires
  the `stageRole` / `stageApprovers` / `humanGateState` / `humanGateNote`
  fields from astrolift-app#1409.

## 0.4.0 — 2026-08-16

### Added

- Add the `astro app previews` command group — `list`, `show`, `logs`, `open`
  and `teardown` — so per-PR preview environments can be driven from the CLI.
  Select one with `--pr <n>`, or `--branch <name>` for a manual preview, which
  carries no PR number. `previews logs` is `app logs` pointed at the
  environment the platform synthesized for the preview, resolved by matching
  the preview hostname rather than guessing an environment name.
- Add `astro agent workloads ls`, which enumerates the org's registered
  `kind=agent` workloads. Each row carries both identifiers the dispatch
  surface needs: the slug `agent dispatch` takes and the GUID
  `workflow create --bind` takes.
- Add `astro agent vnc <task-id>`, resolving a task to an absolute, openable
  console URL. The stored `vnc_url` is a root-relative WebSocket relay path,
  so it could previously only be shown as text.
- Add `astro app pods`, listing the pods `astro exec` picks from, with the pod
  name for `--pod` and container names for `-c`.
- Add `astro workflow run-manifest <file.toml>`, collapsing
  `import` → `create --bind` → `run` into one call and resolving each
  `agent_dispatch` stage against the org's registered agent workloads.
- Add `astro app previews pin` / `unpin`, the operator exemption from preview
  garbage collection. A pin covers both collection rules — TTL expiry and
  max-active eviction — which is what distinguishes it from extending a TTL,
  and it holds until someone unpins. `pin --reason <text>` records why;
  `unpin` clears the whole record and is a no-op on an unpinned preview.
  `previews list` gains a PINNED column and `previews show` reports the pin
  with who set it, when, and why. Requires the `setPreviewPinned` mutation
  from astrolift-app#1407.
- Add `astro agent send <task-id> <input>` to queue a follow-up prompt for a
  running agent task, with `--stdin` for multi-line input and `--json`. The
  message is applied at the agent's next turn boundary, so a send reports
  queued rather than read; `deliveredAt` on the returned record is what
  answers whether the agent has taken it.
- Add project shared-resource catalogue, provisioning, inspection, update,
  reprovision, attachment, detachment, and removal commands with JSON output.
- Support `GITHUB_TOKEN`/`GH_TOKEN` in the release installer, so machines
  without the GitHub CLI can install from the private release repository.
- Print a once-daily, non-blocking hint on stderr when a newer release exists.
  Suppressed by `ASTROLIFT_NO_UPDATE_CHECK=1`, `--json`, CI, and `dev` builds.
- Document the release cadence and ship checklist in `RELEASING.md`, with a
  dispatchable `release.yml` workflow that validates and cuts the tag.

### Fixed

- Fix `astro update`, which asked for a release archive that has never
  existed (`astro_<version>_Darwin_x86_64.tar.gz` rather than
  `astro-darwin-arm64.tar.gz`) and downloaded it anonymously from a private
  repository. It now resolves the published asset name and authenticates.
- Replace dead `astrolift.app` documentation links; that domain has no DNS
  delegation.

### Changed

- Clarify that cancelling an agent run hard-stops its Kubernetes workload.
- Add embedded, release-matched platform guides with offline export and
  generated section-1 man pages through `astro docs`.
- Make `astro app init` emit the current server-accepted manifest shape.
- Repair the release installer asset mapping and verify archive checksums before
  installation, and fail with an actionable message when no GitHub credential
  is available instead of dead-ending on a 404.
- Honor `--api-url`/`ASTROLIFT_API_URL` with `--token`/`ASTROLIFT_TOKEN` as
  explicit, config-free connection overrides.
