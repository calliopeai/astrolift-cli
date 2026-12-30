# astrolift-cli

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-%3E%3D1.25-00ADD8.svg)](https://go.dev/)

`astro` is the command-line client for the
[Astrolift](https://astrolift.ai) PaaS. App developers use it to register
apps, deploy, manage secrets, and inspect runtime state. Operators use it to
register clusters and configure providers against an Astrolift control plane.

> **Status posture.** The CLI is pre-1.0. Pin a tagged release in CI rather
> than tracking `main`; command and API surfaces may still evolve before 1.0.
> Run `astro <command> --help` or `astro docs show cli` for the exact surface
> shipped by your installed release.

---

## Install

Source and [release archives](https://github.com/calliopeai/astrolift-cli/releases)
are public. Manual `curl` downloads and `scripts/install.sh` need no GitHub
account; a mirror, an authenticated `gh` or a token is optional. Homebrew and
Scoop publication remain unconfigured. The container images are public.

### Docker (no credentials required)

```bash
docker run --rm calliopeai/astrolift-cli:latest version
```

Both registries carry the same multi-arch image and are publicly pullable:

```bash
docker pull calliopeai/astrolift-cli:latest        # Docker Hub
docker pull ghcr.io/calliopeai/astrolift-cli:latest # GHCR
```

For stateful commands, mount your config directory:

```bash
docker run --rm -it \
    -v "${HOME}/.config/astrolift:/home/nonroot/.config/astrolift" \
    calliopeai/astrolift-cli:latest app list
```

The image is `gcr.io/distroless/static-debian12:nonroot`. To copy the binary
out into another image, pin the version:

```dockerfile
FROM calliopeai/astrolift-cli:0.16.0 AS astro-cli
COPY --from=astro-cli /usr/local/bin/astro /usr/local/bin/astro
```

### Installer script

```bash
git clone https://github.com/calliopeai/astrolift-cli.git
cd astrolift-cli
./scripts/install.sh
```

The installer detects your OS and architecture, downloads the matching
archive, **verifies it against `astro-checksums.txt`**, and installs `astro`
into `/usr/local/bin` or `~/.local/bin`. It ends with `Installed man page to
<dir>`; `astro version` then prints `astro X.Y.Z (commit <sha>, built
<timestamp>)`. `GitHub returned 404: release or asset not found` means
`ASTRO_INSTALL_TAG` names a tag that does not exist (tags carry a `v` prefix).
GitHub credentials are optional.
The download paths, in order, are:

1. `ASTRO_INSTALL_BASE_URL` — a mirror you control, or an offline fixture
2. an authenticated `gh` (whatever `gh auth login` is already using)
3. `GITHUB_TOKEN` / `GH_TOKEN` / `ASTRO_GITHUB_TOKEN` — for containers and CI
   images that have no `gh` binary
4. anonymous GitHub API requests when no credentials are available

An optional token raises the GitHub API rate limit. The installer requires
`curl`, `tar`, `install`, and either `sha256sum` or `shasum`. Authentication
and missing-release errors identify the HTTP status without printing tokens.

Set `ASTRO_INSTALL_TAG=vX.Y.Z` to pin a release, `ASTRO_INSTALL_DIR` to choose
the destination and `ASTRO_MAN_DIR` for the man page. `ASTRO_GITHUB_API_URL`
points the installer at a GitHub Enterprise or mirror API.

### Manual release download

```bash
release_url="$(curl -fsSL -o /dev/null -w '%{url_effective}' \
  https://github.com/calliopeai/astrolift-cli/releases/latest)"
tag="${release_url##*/}"
release_base="https://github.com/calliopeai/astrolift-cli/releases/download/${tag}"
curl -fL "$release_base/astro-darwin-arm64.tar.gz" -o astro-darwin-arm64.tar.gz
curl -fL "$release_base/astro-checksums.txt" -o astro-checksums.txt
shasum -a 256 -c <(grep '  astro-darwin-arm64.tar.gz$' astro-checksums.txt)
```

Archives are named `astro-<os>-<arch>.tar.gz` (`.zip` on Windows) for
`darwin`/`linux`/`windows` and `amd64`/`arm64`. Verify against
`astro-checksums.txt`, extract `astro`, and put it on `PATH`. See the
[CLI install reference](https://astrolift.dev/reference/cli/#install) for the
full matrix.

### Staying current

`astro version` prints the release, commit, and build date it was built from;
an unstamped source build reports `astro dev`. `astro update` replaces the
running binary with the latest public release; GitHub credentials are optional.
Once a day `astro` will note on stderr if a newer release exists; set
`ASTROLIFT_NO_UPDATE_CHECK=1` to silence it. The hint never appears with
`--json`, in CI, or on `dev` builds.

### From source

```bash
git clone https://github.com/calliopeai/astrolift-cli.git
cd astrolift-cli
make build              # produces ./astro; needs Go 1.25 or newer
./astro version
```

---

## Quick start

### As an app developer

```bash
# 1. Tell the CLI where your platform lives
astro server add prod https://api.astrolift.example.com
astro auth login
astro version-check
```

`prod` is any slug you choose; the URL is the API URL your operator gave you
(`astro server list` shows it afterwards). Expect `Added server prod -> <url>`
and `Set as current server.`, then `Logged in to <url>.` once the browser flow
finishes, then `CLI X.Y.Z is compatible with <url>.`. ``no current server. run
`astro server add <slug> <api-url>` and `astro auth login` `` means step 1
was skipped; ``loading credentials (run `astro auth login`)`` means sign in;
`version-check` exiting 1 names the server capability this CLI needs, so
`astro update` or ask the operator to upgrade the server. Without a browser,
`astro auth login --no-wait --json` prints the URL for a person to open and
`astro auth wait --session-id <id>` finishes the login.

```bash
# 2. Scaffold an app manifest in your project
cd my-service/
astro app init                  # writes astrolift.toml
```

Expect `Created astrolift.toml`; `astrolift.toml already exists` means the
directory is already initialized. Edit the manifest before registering; the
keys are in the [`astrolift.toml` reference](https://astrolift.dev/reference/astrolift-toml/).

```bash
# 3. Register and deploy
astro app register --project-id <project-uuid> --source-repo myorg/my-service
astro app deploy --image-tag sha-deadbeef --wait   # --env defaults to production

# Platform-built apps resolve the deploy branch and tag the image with its commit.
astro app deploy --wait
astro app deploy --ref release/v2 --wait         # branch, tag, or commit
# Apps with build_mode = "none" use images declared in their saved manifest.
```

`<project-uuid>` is the project GUID from `astro project list --json`;
`myorg/my-service` is the repository the platform's source connection can
read; `sha-deadbeef` is an image tag your CI already pushed. Expect
`Registered app:   <name> (<slug>)` with its ID, project and namespace, then
`Deployment started: <id>`, status transitions, and `Final status: running`.
`Final status: failed` prints a `Reason:` line; read it, then `astro app logs`.
``unauthorized: run `astro auth login` `` means the sign-in expired.

```bash
# 4. Watch it run
astro app list                  # apps in the org
astro app show                  # status, source, workloads, environments
astro app logs                  # recent logs (-f to follow, [workload] to narrow)
astro app events                # platform events
astro app exec -- bash          # interactive shell (wraps `astro exec`)
astro exec --app web -- ps aux  # one-off command in a running pod
astro app tasks run --workload migrate --wait  # run a kind="task" workload as a Job
# astro app rollback            # roll back the running deployment
```

`app logs [workload]` and `app exec [workload]` take a workload as their
positional; the app comes from the global `--app <slug>` or the local
`astrolift.toml`. The full walk-through is the
[app setup guide](https://astrolift.dev/guides/app-setup/).

### Registering before a source connection is configured

Pass `--manifest-raw` to send the local manifest with registration, creating its
workloads even when the platform cannot fetch the repository:

```bash
astro app register --project-id <uuid> --source-repo myorg/my-app --manifest-raw
```

Without the flag, registration uses the existing repository-based behavior.

The inline manifest is a staged draft, so the repo resync reports the app as
diverged until the draft is pushed to the repo or replaced by the repo's
manifest:

```bash
astro app manifest push my-app     # open a pull request with the draft; prints its URL
astro app manifest pull my-app     # replace the draft with the repo's manifest
```

Both prompt unless `--yes` is given. App secrets live in the manifest's
top-level `[env]` table: `push` never writes them to the repo (a draft that
only changes `[env]` has nothing to push), and `pull` keeps them on the pulled
manifest. After the pull request merges, run `pull` to land it.

### Changing who builds the image

`--build-mode` on `register` only sets the mode at creation. To change it on an
app that already exists:

```bash
astro app set-build-mode my-service ci_pushed       # your CI builds and pushes
astro app set-build-mode my-service platform_build  # the platform builds in-cluster
astro app set-build-mode my-service none            # no image at all

# Pick a non-default builder while switching
astro app set-build-mode my-service platform_build --build-strategy buildpacks
```

Reach for `ci_pushed` when the platform builder cannot produce the image — a
source repo it cannot clone, or no builder on the cluster — and your CI already
can. Push the image to the registry first; the next `astro app deploy` rolls out
the tag you pass rather than trying to produce one.

The command sets `build_strategy` alongside the mode, because the deploy
pipeline decides whether to build from the strategy, not the mode. Flipping only
the mode would leave an app that reports `ci_pushed` and still runs a platform
build on every deploy. A Dockerfile path or build context saved at registration
is left untouched, so switching back and forth loses nothing.

### Preparing a box workspace

Use `astro agent env-spec upsert <slug> --agent-type codex --box-workspace`
to prepare the spec's configured repositories, dependencies and MCP before its
box session starts. Use `--box-workspace=false` to turn setup off. Omitting the
flag preserves the existing setting and compatibility with older servers. Box
readiness waits for setup; a slow workspace can exceed the attach timeout.

### Declaring the credentials a spec's runs are issued

Use `astro agent env-spec upsert <slug> --agent-type claude --credential
GITHUB_TOKEN=scm_installation_token:scm:acme/api:read` to have the platform's
credential broker issue each run a short-lived credential under that variable.
The form is `ENV_VAR=kind:scope`; repeat the flag for more than one. The flags
given replace the spec's whole list, `--no-credentials` clears it, and omitting
both leaves it as it was. Setting or changing the list needs `secret.approve`
in the organization (sign in with `--scope admin`). The server refuses a kind
it cannot issue, and an install with approval gates holds a write-level
request until someone other than the requester approves it.

### Deploying a platform-built app

A platform-built app can deploy without an image tag. The platform resolves its
deploy branch and uses that commit for the build. Select another branch, tag or
commit with `--ref`:

```bash
astro app deploy --app my-service
astro app deploy --app my-service --ref release/1.2
```

CI-pushed apps still require `--image-tag`; apps with build mode `none` do not.

### From CI

```bash
# Required env (`astro ci setup <app>` pushes the deploy token to the repo as a CI secret)
export ASTROLIFT_API_URL="https://api.astrolift.example.com"
export ASTROLIFT_DEPLOY_TOKEN="$ASTRO_TOKEN"
export ASTROLIFT_APP_SLUG="my-service"
export ASTROLIFT_IMAGE_TAGS='{"web":"sha-deadbeef"}'

astro ci deploy                 # enqueues + polls until terminal state
# Exit codes: 0 success, 1 deploy failure, 2 config error
```

`astro ci status <deployment-id>` reads the deployment ID printed by `ci deploy` (not its workflow ID).

`ci deploy` defaults to polling. Pass `--no-wait` for fire-and-forget,
or set `ASTROLIFT_DEPLOY_TIMEOUT` (Go duration) to override the
30-minute polling cap.

### NVIDIA Kubernetes Engine

`astro nvke` manages organization-owned NVKE sites through the Astrolift API.
The `controller`, `tenant`, `operator`, and `datastore` groups expose all 88 pinned
native API/resource actions. Complete native parameters, including provider,
release, networking, authentication and opaque concurrency fields, use JSON
files. `catalog` returns the connected server's schemas and exact permissions.

```bash
astro nvke catalog --org acme --json
astro nvke site list --org acme --limit 50 --json
astro nvke datastore create-machine-image --org acme --site SITE_GUID \
  --file create-image.json --request-file image-recovery.json --wait --json
astro nvke operation get OPERATION_GUID --org acme --json
astro nvke operation result OPERATION_GUID --org acme --output private-result.json
```

Input files must be private (`0600` on POSIX or protected Windows ACLs); `--file -`
reads stdin. Requests flush a private recovery identity before admission. Retry
with that same file and unchanged input after a lost reply. Acceptance is distinct
from readiness; a local wait timeout does not cancel remote work. Native results
are sensitive and require an explicit output file, or `--output -` for stdout.
New requests preserve exact UTF-8 JSON text and the reviewed actor. Use
`--inventory` on a native list action to collect a complete saved inventory;
`resource list/get` browse its server-paged metadata. `resource editor` writes a
private edit document, and `--source-operation`, `--source-version` and optional
`--resource-key` bind a native action to that reviewed observation. The server
supplies immutable targets and native preconditions. `operation diagnostics`
reads typed historical status; `operation recover` checks the original receipt
without the native input file or another admission. Existing recovery files keep
their original protocol and cannot change mode.

`access list/enroll/revoke` manages explicit imported workload access grants.
Enrollment uses a successful controller `get-cluster` observation with explicit
site and source versions; revocation uses the reviewed binding version. These
commands never fetch a kubeconfig or change native infrastructure. Downloads
continue to verify live Kubernetes ownership.

`operation maintenance OPERATION_GUID --site SITE_GUID --version VERSION` reads
typed historical renewal/rotation state, workflow identity and retained-lock
evidence. It preserves missing values as null and never starts native work.

`temporal get/configure/verify/enable/disable/remove` manages the separate native
Temporal authority. Configuration requires an explicit address, namespace, queue,
and reviewed site/authority versions. Credentials use a private JSON file or stdin;
omitting the file preserves them and `--clear-credentials` clears them. Verification
proves namespace access only. After a lost configuration reply, inspect metadata
before reviewing another change. `temporal workflow request WORKFLOW` submits the
three pinned native maintenance workflows with an explicit cluster observation,
authority version, private input and durable request file. `temporal workflow
recover` only looks up that original receipt. Lost-node retirement additionally
requires explicit teardown acknowledgement. `temporal workflow history WORKFLOW`
reads exact owner history pages. `temporal workflow reset` admits a reviewed etcd
rotation reset from a private JSON review; `reset recover` only looks up its
original receipt. The server sends at most one native reset RPC and never
repeats an unconfirmed sending intent. Renewal reset is unsupported.

`metrics get/configure/verify/enable/disable/remove` manages a separate metrics
scrape URL and write-only bearer/TLS credentials. `metrics catalog` shows the
pinned credential gauges and vocabulary. `metrics request` requires a successful
controller read plus reviewed site, metrics authority and source versions, and
flushes its private recovery file before admission. `metrics recover` only looks
up that original receipt. `metrics observation/certificates/samples` read a saved
credential observation at its exact operation version, with server pagination and
search for both page views. Missing evidence remains null, numeric values retain
reported decimal precision, and expiry comparison is explicitly at scrape time.
Latest inspection failure and retained certificate expiry remain separate facts.

See [NVKE management](docs/nvke.md) for configuration, pagination, cancellation,
reconciliation, the complete command families and qualification limits.

Remote native tooling is available through `astro nvke agent`. Its `catalog`
returns every command and option declared by the connected server. Configure a
reviewed HTTPS endpoint, persistent instance GUID and bundle manifest SHA-256 with
`configure --site GUID --site-version N --authority-version 0 --endpoint URL
--instance GUID --bundle-sha256 SHA --credentials-file PRIVATE.json`, then refresh
the returned site/authority versions and run `verify`. Credentials use
`caPem`, `clientCertificatePem` and `clientKeyPem`; omission preserves the existing
sealed pair. `get`, `enable`, `disable` and `remove` expose the remaining lifecycle.

`agent request --site GUID --site-version N --authority-version N --file PRIVATE.json
--request-file NEW-RECOVERY.json` sends the complete native command envelope as
text through Astro's encrypted outbox. Use `--acknowledge-infrastructure-change`
for reviewed bootstrap/install/access changes. The recovery file retains identity,
versions and a digest, never the private input. `agent recover --request-file FILE`
looks up the original receipt without re-admitting work or needing the input file.
Optional `--wait` uses a local deadline and does not cancel remote effects.

Use existing `nvke operation get/wait/cancel/result` for agent jobs.
`agent reconcile OPERATION_GUID --site GUID --site-version N --authority-version N
--version N` reads the original uncertain job under reviewed current admin
authority. `agent artifact OPERATION_GUID` with those same reviewed flags,
`--name ARTIFACT --output NEW-PRIVATE-FILE` streams protected chunks, checks size
and SHA-256, and never prints artifact bytes. Failed downloads retain a private
partial file. Increase `--max-bytes` explicitly for diagnostics larger than 64 MiB.
Native process completion needs separate infrastructure readiness checks.

`agent stop OPERATION_GUID --site GUID --site-version N --authority-version N
--version N` uses reviewed current admin authority to stop/fence an uncertain
original job after its observer has closed. A capable agent durably rejects a
delayed submission of a provably never-admitted UUID/intent; legacy or incomplete
admission history cannot certify absence. An admitted job stops only its owned
process group; infrastructure effects can remain uncertain. An unconfirmed reply
requires inspecting and reconciling the original operation. The command never
replays native work or performs infrastructure rollback.

Local operator tools are available under `astro nvke tooling`. `tooling catalog`
shows the immutable runner/source pins offline. `tooling prepare` builds the pinned
native binary; `tooling run` invokes bootstrap, site-spec/render/inspection utilities,
or management-stack installation/check/access setup with native arguments after `--`:

```bash
astro nvke tooling prepare --checkout /path/to/nvke --output /private/nvke-bundle --json
mkdir -m 700 /private/site-workspace
astro nvke tooling run --bundle /private/nvke-bundle --workspace /private/site-workspace \
  --json -- management install --kubeconfig management.kubeconfig \
  --sitespec site.yaml --stack-config stack.json --arch linux/amd64 --dry-run
```

These operator commands support Linux/macOS and require Python 3.12+ plus the upstream
native toolchain (Git/Go for preparation; Kubernetes/Helm and bootstrap prerequisites
for execution). `--python` selects a runtime explicitly. The CLI returns metadata and
private output-file paths; native output is kept in the workspace. Preserve its attempt
records after failure or interruption and inspect retained infrastructure before recovery.

`astro nvke tooling management-apis --bundle DIR --profile PROFILE.json --output NEW.json`
renders source-pinned private operator/tenant API deployments, the additional CRDs,
tenant-scoped RBAC, ClusterIP services and an ingress policy. It requires Python 3.12+
with PyYAML; `--python` can select a virtual environment. The profile supplies a
cluster-unique name, runtime/tenant namespaces and immutable operator/tenant image
references. An empty `clients` list denies pod ingress; allowed clients must bind both
namespace and nonempty pod labels. `--json` returns only the manifest-source revision
and output SHA-256. Output is a new mode-0600 file and is never replaced.

The default management stack's three CRDs must already exist. This command renders
manifests without applying them or installing the management-engine controller.
Upstream API caller authentication is deferred, so private access remains required.

`astro nvke tooling management-controller --bundle DIR --profile PROFILE.json --output NEW.json`
renders the pinned native manager with tenant-scoped NVKECluster/ConfigMap permissions,
cluster-scoped release reads, leader election, preserved pod security and denied ingress.
Its explicit profile binds a digest image, tenant namespace, existing provider-template
ConfigMap and private controller endpoint/authentication mode. All six CRDs must already
exist; the template ConfigMap belongs in the tenant namespace. Python 3.12+ with PyYAML
is required. Both the renderer and its helper module are pinned and isolated from ambient
imports. Output is exclusive and mode 0600. See [NVKE tooling](docs/nvke.md) for profile
fields and the distinction between rendering and qualified installation.
The manifest source pin and image digests do not independently establish binary
build/release provenance. Hosted API/UI installation control and declarative
reconciliation are separate work.

### As an operator

Operator commands configure the platform itself rather than tenant
apps: clusters and the DNS zones apps and previews are served from.

```bash
astro operator cluster ...
astro operator domains ...
```

Operator commands are admin-gated. Provider plugin management and
cross-install federation have no CLI commands yet.

---

## Managed DNS zones

Managed zones supply platform hostnames for tenant apps and preview environments.
They are separate from an app's custom domains (`astro app domains list`). Select
an organization with `--org` or `astro org use`; `--server` selects its registered
endpoint and credentials without changing the saved default. Permissions,
canonical zone names, proof of control and provisioning are enforced by the API.

```bash
astro operator domains list --org acme
astro operator domains show <domain-id> --org acme
astro operator domains check <domain-id> --org acme --json
astro operator domains lookup <domain-id> --hostname api.apps.example.com --record-type A --org acme
astro operator domains probe <domain-id> --hostname api.apps.example.com --tool https --org acme
astro operator domains list --org acme --json | jq '.[] | select(.defaultFor == "none")'
astro operator domains create apps.example.com --dns-driver route53 --org acme
astro operator domains create previews.example.com --dns-driver route53 --default-for preview_envs --org acme
astro operator domains update <domain-id> --default-for both --org acme --json
astro operator domains update <domain-id> --wildcard=false --org acme
```

Creation explicitly sends `defaultFor=tenant_apps`, `organizationScoped=true`
and `isWildcardManaged=false`. `--default-for` accepts `tenant_apps`,
`preview_envs`, `both` or `none`; `none` excludes the zone from automatic default
matching. Existing organization/environment bindings may still use it. Updates
send only supplied settings, so correcting `default_for` preserves DNS config and
wildcard settings. Use the ID returned by `list` for updates; the zone and DNS
driver cannot be changed by the current API.

`--shared` on creation asks for a platform-shared zone; the server requires
platform-operator permission for every shared write. Organization-owned writes
require the server's domain configuration permission. Neither flag bypasses the
server's authorization checks. With the current API, domain writes need an
organization-scoped token with `admin` scope and the owner's actual
`provider_plugin.configure` permission; `astro auth login --scope clusters`
does not grant that permission. Team-scoped tokens cannot act on these
organization resources. Reads use `provider_plugin.read` (`read:clusters`).

`--dns-config <file.json>` accepts a JSON object for provider-specific settings.
It is not printed or read back. On update it replaces the **entire** DNS config;
omit it to preserve the saved config. An existing hosted zone may require proof
of control. The create result and JSON list expose the required TXT record; after
publishing it, run:

```bash
astro operator domains verify apps.example.com --org acme --json
```

Verification returns a nonzero exit status while proof remains pending, even
when the API successfully performed the lookup. JSON includes `zone`, `verified`
and `message`. Creating or verifying a zone may start asynchronous provisioning;
a successful command does not prove delegation, TLS issuance or app readiness.
Use `list` to inspect verification, provisioning, nameservers and validation
records (`--json` exposes the full returned status). The API currently lists at
most 200 visible zones without pagination; a full-sized result emits a warning
on stderr, and cannot establish a complete install-wide audit. Deletion and
provisioning repair commands are not exposed here.

## Inspect bundled permission definitions

```bash
astro perms list
astro perms list --json
```

This command works offline without login. It lists a bundled snapshot of
`core.permissions.Permission` from published backend commit
`20cfdf2f4a8df9f4a3546f2d4a09b61f4d4e3ee4`, not a query of the selected server.
JSON preserves the existing `permissions` array of strings and adds
`catalogueKind: "bundled"`, immutable `source` provenance, `interpretation`, and
`requiresTargetCheck: true`. Resource names in permission slugs are categories,
not the ORG/TEAM/PROJECT/APP instance scopes of a grant.

Use the selected server's role editor and actual supported contract when authoring
roles; a newer, older or extended installation can define different permissions.
The snapshot is not an account-grant list, bearer-token scope list or action
preflight. Missing definitions do not authorize a fallback, and listed definitions
grant nothing. Existing account inspection and diagnostics remain below.

Maintainers refresh the snapshot from an explicitly reviewed immutable backend
Git tree without importing backend code or contacting an installation:

```bash
python3 scripts/vendor-permissions.py refresh --source /path/to/astrolift-app \
  --revision <full-reviewed-backend-commit>
python3 scripts/vendor-permissions.py check --source /path/to/astrolift-app \
  --revision <same-full-reviewed-backend-commit>
```

Commit the generated snapshot with the source-provenance review. A moving `main`
or `HEAD` is refused; dirty checkout files cannot change the selected Git tree.

## Inspect identity and account grants

```bash
astro whoami --org platform
astro whoami --permissions --json
astro perms diagnose
astro perms diagnose my-app --permission app.deploy
astro perms diagnose --permission app.deploy --scope-type PROJECT --scope-id <project-guid>
```

`whoami` reads your current profile from the selected server after verifying the
selected organization. `--permissions` adds the account grants held somewhere in
that organization. `perms diagnose` also reports their role-binding sources and,
with an app slug, the account's grants on that visible app. These are
**informational summaries**: they do not establish that a bearer credential can
act on a target. A grant on a sibling project cannot approve an operation here.

`--permission` requests the server's existing account diagnostic, preserving its
verdict and trace. An app slug resolves to its actual app GUID. Explicit
`--scope-type` and `--scope-id` must be supplied together; supported types are
`ORG`, `TEAM`, `PROJECT`, `APP` and the existing `AGENT` scope. With no target, the
server diagnoses the selected organization context. A retrieved denied verdict
is a successful diagnostic and exits zero; failure to retrieve a matching trace
exits nonzero. This diagnostic does not establish credential limits or evaluate
a mutation's environment and approval requirements, and is never used to
authorize or preflight another command.

With `--json`, data goes to stdout and retrieval errors produce a JSON error on
stderr while returning nonzero. Structured GraphQL errors preserve the server's
message, code, reason, path and declared current/requested version fields when
present. HTTP refusals without a GraphQL error report the status. Raw error
bodies and arbitrary extensions are excluded; `--debug` reports GraphQL status
and byte count without dumping the response. The current bearer value is
redacted if reflected in diagnostic text. Credentials are not displayed or
decoded to guess identity or scopes.

The early-refusal acceptance in app #1867 remains partial: the existing account
diagnostic is not an operation-specific authorization contract. Enforcement
continues on the server; this change introduces no generic command preflight.

## Commands

| Group | Purpose |
|---|---|
| `astro server` | Manage Astrolift installs the CLI knows about (add / list / use / remove). One install = one DNS zone + database. |
| `astro auth` | Browser device-flow login, logout, status, refresh, plus `wait` for the relay path. `login --no-wait` starts the flow, reports the session (`--json` makes it an object), and exits instead of blocking for fifteen minutes; `auth wait --session-id <id>` finishes it once a human has approved. That is how a browserless caller hands a login off. `login --no-browser` waits without launching a browser. |
| `astro app` | App lifecycle (`init`, `register`, `deploy`, `reprovision`, `list`, `show`, `logs`, `exec`, `pods`, `rollback`, `promote`) plus sub-resources. `app secrets` (`list`/`create`/`delete`) drives `setAppSecret`/`deleteAppSecret`; `list` returns metadata only (key, environment, source, who last touched it) and never a value, `create` is an upsert reading the value from `--value`/`--stdin`/a hidden prompt and never echoing it, and both report a queued proposal id instead of an applied write on installs that require secret-change approval. `app services list` and `app domains list` are read-only views of the managed services and custom domains bound to one app (`astroliftManagedServicesPage` / `astroliftAppDomains`); provisioning a managed service is `astro project resources`, and there is no domain create/remove from the CLI yet. `app domains pause <hostname>` and `app domains resume <hostname>` (`setCustomDomainPaused`) take one custom domain out of service: a paused host answers 503 ("Astrolift: app is paused") while the app's other hosts keep serving; both are idempotent, resolve the hostname through `astroliftAppDomains` (case-insensitive, an unknown one lists the app's hostnames) and take `--json`. `app services match` compares the app's declared `[[managed_services]]` with the platform record, prints the planned changes (create, reconfigure, bind, retry, remove, detach, blocked) from `previewManagedServiceMatch`, then applies them with `applyManagedServiceMatch` pinned to the previewed digest after you confirm; `--yes` skips the prompt, and a blocked plan or a plan that moved since preview applies nothing. `app services reprovision <resource-GUID>` re-applies one app-owned managed service through `reprovisionManagedService`, after checking that it belongs to the app. `app events` (also `app events list`) reads `astroliftEventsPage` for the app's deploy/secret/scale/health activity, filterable by `--type`/`--severity`/`--search`. `app tasks run --workload <slug>` launches a `kind = "task"` workload through `runTask` (`--environment`, `--request-id` for retry-safe launches, a command override after `--`); `app tasks status <run-id>` rereads a run later. Both take `--wait`, which polls to `succeeded`/`failed`/`cancelled` within `--timeout` and exits non-zero unless the run succeeded; `--json` prints the run's id, workload, environment, status, timing and exit code, never its command. `app environments list` (alias `env`) lists an app's environments and `app environments create <name>` adds one (`--cluster`). `app manifest push` opens a pull request with the app's staged manifest draft (`pushManifestToRepo`) and prints its URL, never writing the `[env]` app secrets to the repo; `app manifest pull` replaces the draft with the repo's manifest (`syncManifestFromRepo`), keeping the staged `[env]` secrets; both take `--yes`. `register` detects the build context from `--manifest-path`: a manifest in a sub-directory builds from that directory with its `Dockerfile`, and one that sets `build_context` or `dockerfile_path` itself keeps the repository root so those apply. Interactively it shows both and asks `Use this? [Y/n/edit]`; `--build-context` and `--dockerfile` set them, `--yes` or `--no-prompt` takes the detection. `astro app set-build-context <app> <path>` changes an app's context later (`--dockerfile` for its Dockerfile); the managed CI workflow then needs `astro ci setup <app> --skip-webhook --skip-secrets` to build from it. `astro app set-source <app> --source-repo <owner/name>` points an app at its GitHub repository's new name after a rename, or at another repository, through `setAppSource` (platform #2478): the repository must be in the organization's GitHub App installation, the name is stored as GitHub lists it, and autowire runs against it, whose CI-secrets push rotates the deploy token. It prints the previous and new repository and each autowire step, with `astro ci setup <app>` as the retry for a failed one; `--json` prints the result. `astro app move <app> --project <project>` moves an app to another project through `assignAstroliftAppToProject`, as the console's Settings › Assign project does (platform #2479): the app joins that project's team, and the command prints the project and team it left and the ones it is in now; `--project` takes the destination's slug or id. `tokens`, `members`, `jobs`, and `audit` remain unimplemented placeholders. `deploy` requires `--image-tag` for CI-pushed apps; platform builds resolve the deploy branch or `--ref` to a commit, and apps using manifest images can omit it; `--wait` polls to a terminal state. `reprovision` re-renders an app's platform resources from current state and re-applies them against the running image through `reprovisionApp` (Ingress and host rule, certificate, hostname claim, DNS record, edge-auth annotations, network policy, managed-service bindings, environment URL), with no build, no image change and no restart unless the rendered workload changed: `astro app reprovision --app <slug> --env staging --wait`. It prints one line per environment with its reachability and the objects it created and updated, or `unchanged`; without `--env` every environment is reprovisioned. `--wait` polls the app's reachability until it is `reachable` within `--timeout` (default 5m) and exits non-zero on a timeout or when the app needs a reprovision or has no managed domain. `list` and `show` print that reachability next to the status on servers that report it (platform #2573). `show` also prints `Connection:`, the source connection the organization has for the repository's owner: `connected`, `not connected` with the console step that adds one, or `unknown`, which is also how it reads a server that does not report it (platform #2579). `app exec` wraps `astro exec` scoped to the app. `app pods` lists the pods `exec` picks from — the pod name for `--pod` and container names for `-c`, with `--workload`/`--ready` to narrow. `promote --from <env> --to <env>` moves an env's running deployment (image+config) to another via `promoteDeployment`. `app previews` drives per-PR preview environments (`list`, `show`, `logs`, `open`, `teardown`, `pin`, `unpin`); use `--id <GUID>` for an exact read, including previews older than the recent 200-row catalog. `--pr <n>` and `--branch <name>` discover a GUID in that catalog and then reread it. Basic list/show never request pod usage; `show --resources` explicitly requests one live resource-usage snapshot. `show --json` includes the stored environment GUID, name, cluster and versions, or an explicit unavailable/retired binding. `previews logs` carries that exact environment GUID and reviewed versions on every page, refuses stale or retired bindings, and never joins by hostname or environment name; so `--since`/`--tail`/`-f`/`--level`/`--search` behave identically. `previews pin` exempts a preview from garbage collection on both axes — TTL expiry *and* max-active eviction — until someone runs `unpin`, which is what separates it from extending a TTL; `--reason <text>` records why, and `list`/`show` surface the pin. `unpin` clears the whole record (who, when, why), is a no-op on an unpinned preview, and unlike `pin` is allowed on a torn-down one so stale state can always be cleared. |
| `astro exec` | Run a command or interactive shell in a running container (`--app <slug>` [`--workload`/`--pod`/`-c`] `-- <cmd>`). Without `--pod` it opens the primary container of the first ready, Running pod, and when no pod qualifies it says where it looked and lists the pods it found. A non-zero exit is reported on stderr with the pod and container. Streams over the exec WebSocket relay; requires `app.exec_pod`; every session is audited. |
| `astro agent` | Agent dispatch (`dispatch`, `run`, `ls`, `logs`, `cancel`, `inspect`, `artifact`, `register-repo`, `workloads`, `vnc`, `send`, `input-receipt`) plus sub-resources: `env-spec` (dispatch recipe CRUD) and `secret` (write-through VALUE management for an env-spec's secret refs — `set`/`ls`/`rm`; `set` prefers `--stdin`/hidden prompt, never echoes the value). `dispatch <agent-slug>` runs a registered agent `Workload(kind=agent)` once via `runAstroliftAgent` (`--input` JSON/@file → triggerPayload; `--env-spec <slug>` pins the image+secret packet; `--wait`/`--tail`); a bounded backfill is a payload the agent loops on (e.g. `{"mode":"backfill","batches":N,"batch_size":M}`). `run <definition-guid> --request-file <file> --yes` is the reviewed WorkflowDefinition alias; its optional `--wait` follows the returned exact engine identity. Slug-only starts and literal `--input` are refused; use `--inputs-file` (or `--input @file`). `workloads ls` enumerates the org's registered `kind=agent` workloads, carrying both the slug `dispatch` takes and the GUID `workflow create --bind` takes. `vnc <task-id>` resolves a task to the absolute console URL that serves its live VNC viewer (the stored `vnc_url` is a root-relative WebSocket relay path, not openable). `send <task-id> <input>` queues a follow-up prompt for a task that is already running (`--stdin` for multi-line input; `--json`) — the steering channel: the message is applied at the agent's next turn boundary, so a send confirms queue admission; `deliveredAt` records a delivery claim, not execution. The task must be running, and not every agent runtime can accept a follow-up prompt; one that cannot leaves the message queued rather than dropping it. `inspect <task-id>` lists the artifacts a run attached to its result (a JUnit report, coverage, a conformance report or another text file) with their kind, media type, size and SHA-256, and `artifact <task-id> <name>` prints one as stored through `agentTaskArtifact`, or writes it with `-o <file>` (mode 0600). The content is checked against the SHA-256 the server reports before anything is printed or written; a mismatch exits 1. `--json` prints the artifact record, or with `-o` the file it wrote. A server older than platform #2488 leaves the list out, and `artifact` says so in one line. |
| `astro apply` | Declarative agent environment specs: `apply -f <file.toml>` reads `[[env_spec]]` tables and makes the platform match. A missing spec is created, a spec that differs is updated field by field with the diff printed, and an unchanged spec is left alone, so a second apply is a no-op. Only keys present in the file are managed. `--dry-run` prints the plan and changes nothing. |
| `astro box` | Agent-boxes: warm containers an interactive agent session attaches to (`ensure`, `ls`, `rm`, `attach`). Unlike `agent dispatch`, which starts a batch run that ends, a box holds a tmux session open and waits, so the agent survives a dropped connection, an IDE restart, or a closed laptop, and more than one person can watch it. `ensure` is idempotent by design — it is what a button calls, so pressing it twice attaches to the box you already have rather than starting a rival one on a second node; a box that was idle-reaped restarts under the same slug, so a stored address keeps working. Name what to run with `--agent` (a registered agent whose run mode is `persistent`) or `--env-spec` (which is where the image and the secret packet come from). `--idle-timeout` takes `90m`, a number of seconds, or `never`, and is measured from the last pane activity rather than the last attach, so an agent working while you are away keeps its box. `ls` shows warm boxes only (`--all` includes the settled ones, which is how you find out why a box went away). `attach` ensures, waits, and joins the session; detaching leaves the agent running. Note: `attach` does not work yet — the exec relay admits registered apps only and a box is not one, so it fails as a permission error; tracked in calliopeai/astrolift#129. `ensure`, `ls` and `rm` are unaffected. |
| `astro workflow` | Author, validate, import, and export workflow TOML; browse/clone definitions; configure, run, watch, control, and delete organization workflows. `validate --server` is authoritative for the selected install. `run-manifest <file.toml>` collapses `import` → `create --bind` → activation → `run` into one call, resolving each `agent_dispatch` stage's declared agent against the org's registered workloads (`--dry-run` shows the resolved bindings; `--no-run` leaves the imported definition disabled for review). `import --replace` upserts the org's own definition sharing the manifest's slug instead of always creating a new one: in place when the stage kinds are unchanged, so configured Workflows, bindings and schedules keep working untouched, otherwise as a new version with every configured Workflow repointed to it, or a clear refusal (nothing changed) when a repoint would break one's bindings. Launching enables only the newly imported definition through the platform update API and requires workflow update permission. Use `definition <slug>` to review an import and `definition-enable <slug>` to enable it explicitly; `workflow run` never enables existing definitions implicitly. `run-cancel <slug>` stops an in-flight run — cooperatively by default so a run that owns external resources tears them down, or `--terminate --reason <text>` to hard-kill a wedged one; `--run <guid>` picks a run other than the newest, `--yes` is the confirmation (no prompt), and a run that is already terminal is refused before anything is sent. `run-show <slug>` prints a run stage by stage: order, kind, role, status, attempt, timings, and for a `human_gate` its gate state (pending / approved / rejected / closed) plus the approvers the stage declares, so "waiting on approval, and on whom" is read from the platform. `gates` pages through eligible pending gates and exposes their exact identities. `gate --run <guid> --stage <guid> --temporal-run <id> --decision approve|reject --yes` relays an explicit user decision. `gate-status --run <guid> --stage <guid>` recovers it read-only after a lost response; requested and recorded outcomes remain distinct. Slug/newest-gate selection and generic-signal fallback are no longer supported. Repository registration separately reconciles `workflows/**/*.toml`. |
| `astro credentials` | See and rotate the credentials Astrolift made and keeps, such as managed database passwords (`list`, `rotate`, `status`, `stop`, `resume`). For the platform operator: it needs `astro auth login --scope admin`. No value is ever printed. Narrow the choice with `--cluster`, `--org`, `--team`, `--project`, `--app`, `--environment`, `--type`, `--service`, `--credential` or `--not-since 2026-12-01`, and leave some out with `--except`. `rotate` only shows what it would replace and which apps it would interrupt; `rotate --yes` does it, and adding `--plan` with the value it showed refuses if that has changed. With nothing selected it needs `--everything`. It rotates one at a time and stops at the first failure; `resume` goes on from there. `--wait` follows it to the end and exits 1 if it failed or was stopped. `--json` prints each result. Needs a platform at or after #3042. |
| `astro database` | Managed database users (`users list`, `users create`, `users set-access`, `users rotate-password`, `users show-password`, `users drop`), alias `db`. Astrolift creates each user as the database's owner on a managed PostgreSQL service, named by its GUID from `astro app services list` or `astro project resources list`. Astrolift generates each user's password, prints it on `create` and `rotate-password`, and keeps it in the platform's secret store; `show-password` reads it back, which is audited (platform #2949). `create <service-GUID> <name>` gives read access, or read and write with `--access write`, which needs `secret.approve`; `set-access` changes it; `rotate-password` sets and prints a new password, ending the old one; `drop --yes` removes the user and hands what it owned to the owner, so no data goes with it. `--json` prints each result. Needs a platform at or after #2945 and a database the control plane can reach. `owner-login allow|stop <service-GUID>` allows or stops handing the database owner's login to agent runs while the database has no managed users (platform #2949, needs `secret.approve`); that login does not expire and cannot be taken back from a run. |
| `astro ci` | CI-mode commands (`deploy`, `status`, `render`) — no interactive prompts; reads token + slug from env. `setup <app-slug>` wires an app's source repo (webhook, CI secrets, and the CI workflow the platform renders); `--skip-webhook`/`--skip-secrets`/`--skip-workflow` run a subset. `render` prints the manifests the platform would apply (`astroliftRenderedManifest`) for pre-merge review. |
| `astro org` / `astro team` / `astro project` | Org-scoped resource management. `project resources` discovers the selected cluster's full provider catalogue and manages project-owned shared services and their app/agent attachments. `astro project rename <project> --slug <new-slug>` changes a project's slug through `updateProject`, `--name` its display name, or both at once; the platform checks that the slug is free in the project's team. `astro project delete <project> --yes` deletes a project through `softDeleteProject`. The platform refuses while the project still has apps, managed resources or shared secret bundles; the command prints that refusal as given and exits 1, and without `--yes` it sends nothing. Empty a project with `astro app move`, `astro app deregister` and `astro project resources remove` first (platform #2479). Both take the project's slug or id; a slug that two teams use needs the id. |
| `astro role` | Roles and who holds them. `list` (`--system`/`--custom`), `show`, `create <slug> --scope-level ... --permission ...` (or `--from <role>` to duplicate), `update` (custom roles only). `bindings` (`--role`, `--holder <username|group:<id>|me>`), `grant <role> --user <username> \| --group <external id>` at the organization or one `--team`, `--project` or `--app`, with optional `--expires`, and `revoke <binding-id> --yes`. The server enforces who may grant what. |
| `astro operator` | Cluster management, plus `domains list/create/update/verify` for organization-owned and visible platform-shared managed DNS zones. Shared writes require platform-operator permission. |
| `astro cluster bootstrap` | One-shot helm install of the `astrolift-prereqs` chart (cert-manager, ingress, storage, external-dns) against a registered cluster; the bundled chart + per-cloud values are vendored into the binary. |
| `astro operator cluster install-agent` | Install the keep-alive agent through the control plane's private network. Exactly one of `--cluster-id <GUID>` or `--slug` plus `--request-file` is required; a known GUID skips operator inventory discovery, while slug discovery requires `cluster.register`; the private metadata file retains the original cluster/version/provider source proof and request UUID before dispatch. Keep that exact tuple for recovery after lost replies; a missing source proof refuses without replacement. No local kubeconfig or raw agent key is transferred. `agent-install-status --install-id <UUID>` reads the exact operation; optional `--cluster-id` refuses a receipt for another cluster; queued acceptance is distinct from authenticated heartbeat confirmation. Requires the server's `installClusterAgent` API; older servers refuse rather than falling back to local key rotation. |
| `astro brain` | Semantic layers (Mimwell brains): `list`, `show`, `status`, `connect`, `create`, `share`, `unshare`, `host-app`, `rebuild`, `substrate` and `delete`, each naming the semantic layer by its app slug. See [Semantic layers](#semantic-layers). |
| `astro scm` / `astro alert` | `scm list` (configured source-control connections; it needs `scm.read`, which only `astro auth login --scope admin` carries, and a refusal for the sign-in's scopes says so), `scm disconnect <id>` (remove a connection by id from `scm list`), and `alert list` (alert rules; `--all` includes inactive). |
| `astro inbox` | User-scoped agent messages: `list`, exact-GUID `show`, retry-safe `reply`, bounded polling `follow`. |
| `astro status` | Platform status snapshot (`astroliftServerInfo`: version, install identity, region, server time, capabilities). |
| `astro api graphql` | Run a GraphQL document using stored credentials and the explicit `--org` or saved working organization. Unknown organizations fail before the document is sent. Without either organization selection, account-level queries remain unscoped. |
| `astro onboard` | Set an AI coding agent up against the selected install in one call: writes an MCP server entry pointing at the install's gateway, installs the bundled skill catalogue, and drops the offline guides as agent context. Components are selectable with `--only mcp,skills,docs`, the layout with `--target claude\|codex\|both`, and `--dry-run` reports the plan without touching the filesystem. Existing files are reported and left alone unless `--force`. Authentication is reported, never performed. |
| `astro docs` | Open public docs, read embedded release-matched topics, or export portable Markdown and man pages. |
| `astro version-check` / `astro self-update` | `version-check` reads public install discovery without signing in and exits 1 for an unsupported server. `self-update` previews the latest GitHub release (alias for `update --dry-run`); `update` installs it. Neither update command requires platform login. |
| `astro version` | Print the CLI version (set at build time via `-ldflags`). |

Every command supports `--json` for machine-readable output, plus
`--server`, `--api-url`, `--token`, `--org`, `--team`, `--project`, `--app`,
`--no-color`, `--no-prompt`, and `--debug` as global flags. Errors go
to stderr; data goes to stdout.

### Native workflow schedule recovery

A saved workflow configuration does not prove its Temporal schedule is active or
removed. Create, update and delete report `configurationSaved` separately from
`schedule.confirmed`. `--json` preserves the full selected native result even when
an operation exits nonzero. Keep `schedule.workflowId` on partial failure; recover
that configuration instead of creating another one.

```bash
astro workflow create --definition-id <definition-guid> --name "Weekly research" --trigger schedule --cron "0 9 * * 1" --enabled=false --json
astro workflow update <workflow-guid> --enabled=true --json
astro workflow schedule inspect <workflow-guid> --json
astro workflow schedule reconcile <workflow-guid> --expected-version 7 --expected-active=true --json
astro workflow update <workflow-guid> --enabled=false --json
astro workflow delete --workflow-id <workflow-guid> --yes --json
```

Use the `configurationVersion` and `desiredActive` values from your reviewed
inspection in `reconcile`; both flags are required, including an explicit
`--expected-active=false` for cleanup. The server rejects stale reviews. Recovery
updates the existing native schedule and does not start an immediate run. A
successful active receipt requires `confirmed: true, observedState: "active"`;
cleanup requires confirmed `"missing"`. `"not_requested"` describes an inactive
draft with no requested engine operation. `"unknown"`, `"drifted"` and `"paused"`
are not confirmed success. Inspection exits nonzero when engine observation fails
but still emits the returned state and recovery identity.

`update` accepts `--enabled`, `--cron` and `--trigger manual|schedule`; omitted
flags leave the corresponding fields unchanged. An explicit empty `--cron=` clears
it, subject to native validation. Event activation is not offered here. Existing
`create --definition <slug>` and `delete <slug> --yes` remain available; supplying
both a definition GUID and slug asserts that they match. A supplied workflow GUID
never falls back to slug resolution.

The selected server must support the native schedule lifecycle GraphQL contract,
including `workflowSchedule`, `reconcileWorkflowSchedule` and configuration
mutation receipts. An older schema fails explicitly, without dropping receipt
fields or retrying a mutation. Creation through `run-manifest` uses the same
receipt contract. Active schedule writes require native trigger authority in
addition to create/update authority; cleanup after deletion requires delete
authority. Organization and bearer scope restrictions are enforced by the server.

### Exact workflow executions

Use the execution GUID returned by `workflow run`, `workflow run-manifest`,
`workflow definition-start`, or reviewed `agent run` to observe the exact run.
`execution` looks up that record even after it leaves the recent-run list:

```bash
astro --server <server> --org <organization> workflow execution <id> --json
astro --server <server> --org <organization> workflow execution <id> --watch
astro --server <server> --org <organization> workflow execution-stop <id> --yes
astro --server <server> --org <organization> workflow execution-cleanup <id> --yes
astro --server <server> --org <organization> workflow execution-stages <id>
```

Keep the original server and organization when revisiting a run. The returned
execution GUID also works as `<id>`; a configured workflow instance ID from
`workflow runs` is a different identifier. `--workflow-id` and `--run-id` can
require the original Temporal workflow and execution IDs. Stop and cleanup
first verify the exact record, then pin both Temporal IDs in their request.
`execution-stop --terminate --reason <text> --yes` requests hard termination.

The JSON record separates `status` / `isTerminal` from `taskCleanup` (status,
remaining tasks, errors, and retryability). A successful control prints
`requested: true`, meaning the request was acknowledged; it does not mean the
execution has closed or its resources are gone. Cleanup is allowed only after
verified closure and retries one owned task per call; the platform's scheduled
reconciler also retries unfinished cleanup. Watch keeps observing until closure
and cleanup are both verified, for up to 30 minutes. With `--json --watch` only
the final record is printed. An unavailable observation retains the last state
with `observationError` and cannot be used to initiate control. These commands
require a server exposing `workflowExecution` and `controlWorkflowExecution`.

Use `astro --server <registered-slug> --org <organization> box ls --json` to
address one install without changing `astro server use` or another client's
selection. The endpoint and stored credentials both come from that server.
Authentication and onboarding accept the same selector. Unknown servers fail;
an API URL override must match the explicitly selected registered server.
Without `--server`, the saved selection and existing override behavior apply.
Box attachment, removal, and `exec` resolve `--org` before addressing a target.
HTTP requests and terminal WebSocket handshakes carry the selected organization.
API tokens remain tied to their issuing organization; use credentials for the
selected organization. Older control planes may silently ignore a conflicting
organization header, so they require a server update to reject that mismatch.

Run `astro <command> --help` for the full flag set; the help text is
the source of truth.

### Onboarding an AI agent

`astro onboard` assembles what an agent needs against the selected install.
Every piece already existed -- the MCP gateway, API tokens that authenticate
both it and this CLI, a skill catalogue, offline guides in this binary -- but
nothing put them together, so setup meant reading three references and
hand-editing JSON.

```bash
astro onboard --dry-run                 # what would be written
astro onboard                           # mcp + skills + docs, both layouts
astro onboard --only mcp --target codex # just the MCP entry, Codex layout
astro onboard --json                    # machine-readable, for an agent to run itself
```

It writes `.mcp.json` and/or `.codex/mcp.json`, the catalogue under
`.claude/skills/` and/or `.codex/skills/`, and the guides under
`.astrolift/docs/`. Nothing is overwritten without `--force`, and no network
call is made.

Two ways for an agent to authenticate, both reported by `onboard`:

```bash
export ASTROLIFT_TOKEN=alft_at_...   # unattended: mint an API token under
                                     # Settings > API tokens. The same token
                                     # authenticates the CLI and the MCP
                                     # gateway, so nothing else is needed.
astro auth login                     # browser device flow.
```

Relaying that flow from something with no browser, without holding a process
open for fifteen minutes:

```bash
astro auth login --no-wait --json    # -> {"login_url": ..., "session_id": ...}
                                     #    hand login_url to a human
astro auth wait --session-id <id>    # blocks until they finish, then stores
                                     #    the credentials
```

The MCP config references `${ASTROLIFT_TOKEN}` rather than a resolved bearer,
so the file is safe to commit and works for every agent on the machine.

### Organization identity providers

Use `astro auth providers` to manage the same organization records shown in the
portal under **Providers → Identity**. Pass `--org` to choose an organization when
needed. Listing requires `org.read`. Changes require `org.update` and an
administrator-scoped credential. Platform operators can obtain one with
`astro auth login --scope admin`. Organization administrators can use an
API token with the `admin` scope and their existing organization role.

```bash
astro auth providers list
astro auth providers list --json
astro auth providers connections
astro auth providers create oidc --connection workforce-oidc
astro auth providers create github --connection team-github
astro auth providers create saml --connection workforce-saml
astro auth login --organization workforce
astro auth providers create oidc --name Workforce \
  --oidc-discovery-url https://id.example.com/.well-known/openid-configuration \
  --client-id astrolift
astro auth providers edit <id> --if-version <version> --name "Workforce SSO"
astro auth providers activate <id> --yes
astro auth providers delete <inactive-id> --yes
```

Use `--config-file` for provider-specific options and `--client-secret-ref` for
the reference to the OAuth client secret. The secret itself belongs in the
secrets backend. Omitted fields are preserved on edit. Read the version from
`list` before editing. With managed browser SSO enabled, the primary provider
must match an approved installation connection. GitHub OAuth uses a connection
registered for GitHub.com. SAML uses a connection with the installation's
approved signing certificate and metadata URL. Use `--require-mfa` on OIDC or
SAML provider create or edit to require the provider to attest to MFA. Pass
`--require-mfa=false` to clear that requirement.

### Install authentication policy

Platform operators approve and rotate SSO credentials with
`astro auth providers connections approve`. For a new approval, supply
`--organization`, `--protocol`, `--config-file` for public settings,
and `--credential-file` for the client secret or PEM certificate. Pass
`--installation-wide` for the installation's primary sign-in organization
when the connection should also authenticate platform operators.
Use `connections approvals` to read the current version. An approval
with `--if-version <version> --credential-file <file>` rotates the credential
while preserving the connection settings. `connections remove-approval`
removes an inactive approval after confirmation.

Platform operators can manage the authentication controls in **Administration →
Platform settings** or with `astro auth policy`. Use an administrator-scoped
credential.

```bash
astro auth policy list
astro auth policy set LOCAL_PASSWORD_SIGN_IN enabled --yes
astro auth policy set REQUIRE_LOCAL_AUTHENTICATOR true --yes
astro auth policy reset REQUIRE_LOCAL_AUTHENTICATOR --yes
```

When enrollment is required, users without an authenticator can set one up
during password sign-in. They receive recovery codes and then finish sign-in
with a fresh authenticator or recovery code.

### Organization authentication policy

Organization administrators can manage PIN policy and trusted-domain sign-up
for a selected organization.

```sh
astro --org workforce auth policy organization list
astro --org workforce auth policy organization set allow-step-up-pin true
astro --org workforce auth policy organization domains add example.com --requires-review
astro --org workforce auth policy organization set trusted-domain-signup true
```

### Personal step-up PIN

```sh
astro auth step-up-pin status
astro auth step-up-pin set
astro auth step-up-pin clear
```

Set and clear open a browser confirmation for the account that requested the
change. Setting or replacing a PIN requires fresh password or SSO verification.
Enter the PIN in the browser. Use `--no-browser` to open the printed link
yourself or `--no-wait` to return a request ID immediately. Read its result with
`astro auth step-up-pin status <request-id>`.

### Authenticator app

Accounts with a local password can enroll an authenticator from **Settings →
Security → Authentication** or from an authenticated CLI session.

```bash
astro auth authenticator status
astro auth authenticator begin
astro auth authenticator confirm
astro auth authenticator replace
astro auth authenticator confirm-replacement <enrollment-id>
astro auth authenticator regenerate
astro auth authenticator remove
```

Add the setup key to your authenticator app before confirming. Save the
one-time recovery codes printed after confirmation. Password sign-in asks for
an authenticator code or a recovery code. Replacement uses a current code to
prepare the new authenticator. Verify the new app to activate it and issue a
fresh set of recovery codes. The CLI keeps your password and
verification code off the command line. For scripting, `--proof-stdin` reads
the current password on the first line and the code, when required, on the
second line.

### Browser sessions

Inspect and revoke the same browser sessions shown in **Settings → Security**.

```bash
astro auth sessions list
astro auth sessions revoke <id>
astro auth sessions revoke-all --yes
```

Use `astro auth logout` to end the CLI’s own sign-in.

### Organization skill catalog

`astro onboard --only skills` installs bundled skills into a local workspace.
The organization catalog that agents use on the platform is separate, and
`astro skill` manages it against the working org:

```bash
astro skill list                              # org skills plus the global catalog
astro skill list --global                     # only the platform's global skills
astro skill inspect review                    # source, version, tools and content
astro skill repo register team acme/skills --ref main
astro skill repo list
astro skill import https://github.com/acme/skills --branch main
astro skill repo update team --ref v2 --active false
astro skill repo remove team --yes            # imported skills stay in the catalog
```

The ORIGIN column tells the sources apart: `global` for the platform catalog,
`repo_import owner/repo@ref` for imported entries, and `manual` for skills
written in the web UI. `import` writes the catalog (matching slugs update in
place) and the server has no preview, so review the repository first. An
invalid manifest, such as an unknown tool adapter, imports nothing. Every
command takes `--json`.

### Box images and the custom-image permission

`astro box images` lists the images the working organization's environment
specs run, one row per image with the specs that name it. Start one with
`astro box ensure --env-spec <slug>`. `--image <ref>` starts a box on any other
reference; servers that advertise `boxes.custom_image_permission` require the
`agent_box.custom_image` permission for that and refuse otherwise.

`astro auth status --json` reports `capabilities.box.customImage` (true or
false) when the server enforces that permission and the working org is known
without a prompt. When the key is absent, the answer is unknown, not denied.

### Zentinelle connection and gateways

```bash
astro zentinelle status                                   # connection and each cluster's gateway
echo "$CODE" | astro zentinelle connect --url https://zentinelle.example --code-stdin
astro zentinelle cluster register prod                    # deploys the cluster's model gateway
astro zentinelle cluster disable prod                     # or enable
astro zentinelle cluster rotate prod --overlap-seconds 600
astro zentinelle cluster unregister prod --yes
astro zentinelle disconnect --yes                         # --force if Zentinelle is unreachable
```

Each command needs its Zentinelle permission on the server (status needs
`zentinelle.status_view`; connect and the cluster verbs need connect or gateway
management) and shows the server's reason when refused. `status` prints
"Zentinelle is not connected on <server>" when the organization has no
connection. Every command takes `--json`.

Compatible installations can expose Zentinelle token usage, policies and audit
reads. These commands are hidden until connection discovery succeeds and still
require their actual server fields and permissions. A connected flag alone does
not establish a gateway or working meter. Current source/HTTP tests do not prove
an end-to-end deployed token pipeline; unavailable fields or connections refuse.

```bash
astro agent usage triage --since 7d                       # requests and tokens per provider and model
astro agent usage --project intake                        # or --team, or every agent you may see
astro policy ls --agent triage                            # policies in effect; or --project
astro policy show <policy-id> --agent triage
astro audit tail --since 1h --follow                      # the agent evidence and audit stream
astro audit export --since 2026-10-01 --until 2026-10-08 --format csv -o audit.csv
```

Each needs its permission (`zentinelle.usage_view`, `policy_view`,
`audit_view`, `audit_export`) and covers only the agents you hold it on. The
server records each export in the audit log. `audit tail --json` prints one
JSON event per line.

The server checks your sign-in's scopes before your roles, and neither the
default `astro auth login` nor `astro auth login --scope clusters` carries a
Zentinelle permission. With either, `zentinelle status` and these reads are
refused with `api token scope does not allow this permission` even when
`astro perms diagnose --permission zentinelle.status_view` shows your account
holds it. `astro auth login --scope zentinelle` adds the read permissions on
a supporting server; audit export and writes still require the admin scope.
An API token works when its own scopes allow the permission. The refusal names
the applicable sign-in. Under `--json`,
status and the reads report any error as one JSON object on stderr and exit 1:
`error` keeps the server's code, reason and permission, and `credential` adds
the `permission`, the `loginScope` that carries it and a `hint`.

### Semantic layers

A semantic layer is a Mimwell brain registered as an app of kind `mimwell`.
`astro brain` sets one up, hosts it and manages it. Each command names it by
its app slug; one you cannot read reads the same as one that does not exist.

```bash
astro brain list --search acme
astro brain show acme-brain                               # team, project, environments, shares, hosted apps, substrate
astro brain connect acme-brain                            # MCP client config with a fresh 15-minute token
astro brain connect acme-brain --format claude            # a `claude mcp add-json` command
astro brain connect acme-brain --format env --env staging # BRAIN_MCP_URL, BRAIN_TOKEN_HEADER, BRAIN_TOKEN
astro brain connect acme-brain --write .acme-brain.mcp.json
astro brain create acme-brain --project kb --connection acme-gh --repo acme/acme-brain --wait
astro brain status acme-brain                             # running vs head commit, compile time, last ingest
astro brain rebuild acme-brain --ingest                   # run knowledge-refresh.yml; its push deploys
astro brain share acme-brain --team sales --access viewer # or editor: also edits and deploys
astro brain unshare acme-brain --team sales
astro brain share acme-brain --agent triage               # viewer only: the agent's unattended runs read it
astro brain unshare acme-brain --agent triage
astro brain host-app acme-brain --project kb --image ghcr.io/acme/bot:1 --deploy
astro brain substrate acme-brain --authority postgres --persistence postgres
astro brain delete acme-brain --yes                       # archive; the repository is kept
```

- Run `connect` again to refresh: tokens last 15 minutes. `--write` puts the
  output in a file of its own with mode 0600 (for `claude --mcp-config`).
- `create` scaffolds an empty or new repository from the verified Mimwell
  edition in one commit (`--template-ref` pins an edition), registers it and
  deploys it (`--no-deploy` to skip). The slug is the app's slug, with or
  without `-brain` (`acme`, `acme-brain`); one without it is written to the
  brain's config as `deploy.app_slug`, which the edition must have. A GitHub
  App connection cannot create repositories: create the empty repository
  first, or use a user OAuth or PAT connection. The
  substrate flags (`--authority`, `--blobs`, `--vectors`, `--graph`,
  `--persistence`, `--replicas`, `--image`) choose the Mimwell cell.
- `share --access editor` is the app's deployer access, and you must hold it
  yourself. Owners are not granted through `astro brain`. `unshare` stops new
  read tokens at once; tokens already issued last up to 15 minutes.
- `share` and `delete` ask first unless `--yes`, and refuse under
  `--no-prompt` without it. An API token skips the browser step-up, but an
  approval rule on `brain.share` or `brain.delete` still applies; the CLI
  prints the approval request it opened.
- `delete` archives: it scales to zero, drops the semantic layer from the
  register and revokes every hosted app's binding and token. The repository,
  databases and volumes are kept, and `restoreApp` brings it back.
- A server without these operations (older than platform #2424) gets one line
  saying so.

### Signed task completion callbacks

With a compatible server, configure organization callback destinations and a
signing secret, then attach a callback to an agent dispatch:

```bash
astro agent callbacks configure --allow-host hooks.internal.example.org
astro agent callbacks secret-set completion-key --file /secure/path/completion-key
astro agent dispatch report --callback-url https://hooks.internal.example.org/tasks \
  --callback-secret-ref completion-key --correlation-id request-42 --callback-mode NOTIFY
astro agent callbacks show --json
astro agent inspect <task-guid> --json
astro agent callbacks redeliver <task-guid> --json
```

`secret-set` accepts `--stdin` or `--file` and never a literal key argument.
`configure` replaces the allow-list; repeat `--allow-host`, or use `--clear`.
Delivery retries for at least 24 hours with backoff and jitter when a receiver
is unavailable. `inspect` shows delivery state, attempt count, and sanitized
last error; replay sends the final event without rerunning the agent. See
`astro docs show callbacks` for permissions, receiver signatures, deduplication,
key rotation, and retention. `--wait` waits for task execution, not webhook
acknowledgement.

### Documentation for humans and agents

The binary includes a release-matched, network-free reference for the CLI,
control API, MCP, `astrolift.toml`, agent packages, workflow TOML, capability
discovery, app/agent/workflow setup, shared services, and signed completion callbacks:

```bash
astro docs list
astro docs show manifest
astro docs show callbacks
astro docs show capabilities
astro docs show shared-services
astro docs show install-alert-mail
astro docs export ./astrolift-docs
astro docs man ./man/man1
```

`docs export` also creates `llms.txt`, generated Markdown for the live command
tree, and section-1 man pages. Release archives include the generated man
pages. The canonical public site is [astrolift.dev](https://astrolift.dev).
CLI main builds and tagged releases byte-compare the embedded guide subset with
canonical docs main. A weekday drift workflow performs the same cross-repo
check even when the CLI has not changed. Refresh intentional docs changes with
`make vendor-docs` from the metarepo, then commit the snapshot through the
normal signed/DCO review flow.

---

## Configuration + credentials

The CLI stores its state under `~/.config/astrolift/` (`$XDG_CONFIG_HOME/astrolift/`
when that variable is set):

```
~/.config/astrolift/
  config.yaml                  servers, current server, output prefs
  credentials/
    <server-slug>.yaml         protected per-server tokens
```

Credential files use mode `0600` on Linux/macOS. On Windows they use a protected
ACL owned by the current user, granting access only to that user and SYSTEM.
The CLI checks the actual opened file before reading and refuses permissive,
inherited or unrecognized ACLs and symlink/reparse targets. An explicit new
login can replace a current-user-owned legacy Windows credential file with a
protected file; reads never silently migrate or accept its old permissions.

Environment variables take precedence over the config file (CI mode):

| Var | Used by |
|---|---|
| `ASTROLIFT_API_URL` | overrides `current_server`'s API URL |
| `ASTROLIFT_TOKEN` | explicit user API-token override (same precedence as `--token`) |
| `ASTROLIFT_DEPLOY_TOKEN` | bypasses stored credentials (CI tokens) |
| `ASTROLIFT_APP_SLUG` | required by `astro ci deploy` + `astro ci render` |
| `ASTROLIFT_IMAGE_TAGS` | required by `astro ci deploy` (JSON map workload→tag) |
| `ASTROLIFT_IMAGE_TAG` | optional, `astro ci render` (single tag to render against) |
| `ASTROLIFT_ENVIRONMENT` | optional, default `production` |
| `ASTROLIFT_BRANCH` | optional, default `main` |
| `ASTROLIFT_COMMIT_SHA` | optional, falls back to `git rev-parse HEAD` |
| `ASTROLIFT_IDEMPOTENCY_KEY` | optional, suppresses duplicate deploys |
| `ASTROLIFT_DEPLOY_TIMEOUT` | optional, Go duration; default 30m |
| `ASTROLIFT_NO_UPDATE_CHECK` | `1` silences the once-a-day newer-release hint |
| `ASTRO_GITHUB_TOKEN` / `GITHUB_TOKEN` / `GH_TOKEN` | optional, `astro update` and `scripts/install.sh`; raises the GitHub API rate limit |
| `ASTRO_GITHUB_API_URL` | optional, `astro update` and `scripts/install.sh`; GitHub API mirror |
| `XDG_CONFIG_HOME` | optional, config directory root |

---

## How this fits in the Astrolift project

Astrolift is split across a handful of repos. This is the **client
side**:

- **astrolift-cli** (this repo) — `astro` developer + operator CLI
- **[astrolift-opscode](https://github.com/calliopeai/astrolift-opscode)**
  — Terraform + Helm IaC for installing the platform on a cloud you
  control (AWS / GCP / Azure / vanilla k8s)
- **astrolift platform / API** — the control plane the CLI talks to; see
  [astrolift.ai](https://astrolift.ai) and the developer docs at
  [astrolift.dev](https://astrolift.dev)

The CLI is a pure client of the platform API — it never re-implements
business logic. Backend policy lives behind the GraphQL + REST surface;
the CLI's job is to pack arguments, call the API, and render results.

---

## Building + testing

```bash
make build              # compile ./astro with version ldflag
make test               # go test ./... -v -count=1
make fmt                # gofmt + goimports
make lint               # golangci-lint run ./...
make vendor-docs        # refresh the committed offline docs snapshot
make docs               # build a complete portable docs tree under build/
make clean              # remove ./astro, clear test cache
```

The build injects `Version` via `-ldflags` from the nearest git tag
(`git describe --tags --always --dirty`). For a tagged release build
locally:

```bash
goreleaser release --snapshot --clean
```

CI runs the same on tags, plus publishes authenticated GitHub release archives
and Docker images on Docker Hub and GHCR. Cutting a release is a deliberate,
single-command act — see **[RELEASING.md](RELEASING.md)** for the ship
checklist and the cadence policy.

---

## Contributing

PRs welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for the dev loop,
style requirements, and PR conventions.

Issues: please file against
[github.com/calliopeai/astrolift-cli/issues](https://github.com/calliopeai/astrolift-cli/issues).
For security reports, see [SECURITY.md](SECURITY.md) — do not open a
public issue for vulnerabilities.

Community standards: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

---

## Documentation

- **[bootstrap.md](bootstrap.md)** — stack, directory layout,
  conventions, build commands, config + credentials model
- **[CONTRIBUTING.md](CONTRIBUTING.md)** — fork + PR flow + style
- **[RELEASING.md](RELEASING.md)** — release cadence, ship checklist,
  distribution channels
- **[SECURITY.md](SECURITY.md)** — vulnerability disclosure
- **[CLAUDE.md](CLAUDE.md)** / **[AGENTS.md](AGENTS.md)** /
  **[CODEX.md](CODEX.md)** — agent shims
  (all point at `bootstrap.md`)
- **[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)** — community standards
- **[LICENSE](LICENSE)** — MIT

---

## License

MIT. See [LICENSE](LICENSE).

Copyright (c) 2026 Calliope Labs Inc. Calliope AI is a trademark of Calliope
Labs Inc.

Portions of the framework underlying this repo are derived from **[boilerworks](https://github.com/ConflictHQ/boilerworks)** (Copyright (c) Conflict LLC, MIT-licensed). Tip of the hat 🎩

### Temporary apps and the agent inbox

Offline API and usage guides: `astro docs show temporary-apps` and
`astro docs show agent-inbox` (aliases `ttl`, `expiry`, and `inbox`).

`astro app register --ttl 7d` and `astro brain host-app <brain-slug> --ttl 7d`
create temporary apps. `--expires-at <RFC3339>` chooses an absolute time instead.
Registration also honors `[app] expires_in = "7d"` in `astrolift.toml`; an explicit
expiry flag overrides it. Durations accept minutes, hours, days, weeks and
30-day months (`30m`, `4h`, `7d`, `6w`, `3mo`); the server enforces its minimum
and organization maximum. `astro brain create` creates a permanent semantic
layer; TTL applies to an app hosted on that layer.

```bash
astro app extend demo --by 2d
astro app extend demo --until 2026-12-01T12:00:00Z
astro app expiry demo --clear --yes
astro app list --temporary
astro app show demo --json
```

Clearing an expiry requires confirmation, `--yes` under `--no-prompt`, and the
server's `app.update` permission plus its `app.expiry.clear` safety rules.
Confirmation does not bypass fresh verification or organization policy. List
shows `EXPIRES`; JSON list/show includes `expiresAt` and `expiryAvailable`.
An older server reports that expiry is unavailable in one line, and the table
shows `unavailable` instead of guessing permanence. Creation with TTL and expiry
writes require the server's `apps.temporary_expiry` capability.

The inbox uses your existing user credential and selected `--server` / `--org`.
It requires `agents.messages`; the server decides which messages you may read
and answer, including expired questions, approvals and lost agent access.

```bash
astro inbox list --unread --limit 25
astro inbox list --thread <thread-guid> --after <opaque-cursor> --json
astro inbox show <message-guid> --thread <thread-guid> --mark-read
printf '%s' 'Continue with the reviewed plan' | astro inbox reply <message-guid> --stdin --request-id <uuid>
astro inbox reply <message-guid> --choice continue --request-id <uuid>
astro inbox reply <message-guid> --decision allow --request-id <uuid>
astro inbox follow --thread <thread-guid> --json
```

`show` finds the exact message GUID, paging up to 40 pages; narrow an older
lookup with `--thread`. Reads leave read state unchanged unless `--mark-read`
is explicit. `reply` accepts `--body` or `--stdin` (up to 4000 characters and 16000 bytes), repeatable
`--choice` IDs, and approval `--decision allow|deny`. It prints the request UUID
before submission; preserve it and the exact reply to recover a lost response
with `--request-id`. Writes are never automatically resent. The receipt carries
the server's route, `deliveredAt` and `wakeTaskId`; acceptance does not establish
that the agent received or executed it.

`follow` polls every five seconds (`--interval`, at least one second), reconciles
newest-first pages and emits each message once, oldest first, as JSON Lines
under `--json`. It handles interrupt cancellation and retries temporary transport
failures up to four times with bounded backoff. It stops on authorization errors,
a repeated cursor, more than 40 pages without a known message boundary, or
10000 emitted messages; it reports those bounds instead of silently dropping a
gap. Attachment references are displayed in JSON and never fetched or opened.

### Agent log following

`astro agent logs <task-id> --follow` and `astro agent dispatch <agent-slug> --tail`
poll recent pod log snapshots. Following continues when the tail reaches its
line limit, matching overlapping lines instead of relying on a growing count.
If snapshots no longer overlap, the available tail is printed again. The API
has no log cursor: lines that expire between polls cannot be recovered, and
identical full snapshots cannot reveal whether more identical lines were written.
Use `agent logs --tail <n>` to request a larger recent window when needed.

Task dispatch, inspection, logs, replies, cancellation and VNC lookup resolve
`--org` (or the saved working organization) before making task requests. An
unknown organization fails before any task operation is sent.

`astro agent inspect <task-id>` also reports the control plane's recorded failure
reason in text and JSON output. This remains available for failures before a
pod starts, when there are no pod logs to inspect.

When supported by the server, task inspection and box waiting also report the
latest startup reason, such as insufficient CPU capacity. Task and box list JSON
includes the optional `startupDiagnostic` observation (phase, reason, message,
pod name and observation time). A pending observation is recoverable; it does
not end the task or box. Older servers continue to return their existing records.

## Recover queued agent input

Save a UUID and the original message before sending, then use
`astro agent send <task-id> --request-id <uuid> --json -- '<message>'`. If its
response is lost, `astro agent input-receipt <task-id> --request-id <uuid> --json`
reads the exact receipt without enqueueing or consuming input. It prints JSON
`null` when no receipt exists; that does not prove an in-flight send failed.

Retry the original message with the same UUID to recover safely. Changing the
message for that UUID is rejected. An accepted receipt remains recoverable after
the task finishes. The server must support `clientRequestId`; a keyed send never
falls back to an unkeyed mutation. Omitting `--request-id` retains legacy behavior.

A receipt confirms queue admission. `deliveredAt` records a control-plane claim
for runner delivery and does not confirm that the harness executed the input.

### Agent session attachment

`astro agent session attach <task-uuid>` joins an existing task, prints its
history, and follows turns, tool calls, and approval requests. `--snapshot`
prints history and detaches; `--json` emits snapshots and authoritative actions
as newline-delimited JSON. Ctrl-C detaches and leaves the task running.

```sh
astro agent session attach <task-uuid> --org <organization>
astro agent session attach <task-uuid> --steer "Also check the migration"
astro agent session attach <task-uuid> --approve <displayed-tool-id>
astro agent session attach <task-uuid> --deny <displayed-tool-id> --reason "Outside the brief"
astro agent session attach <task-uuid> --action-file answer.json
astro agent session attach <box-uuid> --box --interactive
```

Controller actions require the caller's current permissions and wait for the
host's acceptance or rejection. An acknowledgment timeout leaves delivery
uncertain; inspect the session before resending. Use `--client-id` to reuse an
attachment identity; the host supplies the next sequence for that identity.
The selected server credentials and organization apply to every request.

For boxes, `--interactive` connects keyboard input to the existing tmux session;
Ctrl-] detaches. Missing live gVisor, network fence, or gateway controls refuse
attachment and name the missing prerequisite. Keyboard mode requires a local
terminal and text output. `--action-file` can send a terminal input or resize
without keyboard mode. Independent clients have separate PTY output histories.

If the task host explicitly reports that live attachment is disabled, observer
mode follows the durable task event stream instead. It preserves question and
tool identities, drains all pages, and prints the recorded terminal result.
Controller actions require live attachment. This adapter negotiates AHP 1.0.0
and tests its attachment messages with the official Go SDK transport, whose
published module is pinned at v0.9.0.

`astro agent quarantine ls --json` lists active dispatch quarantines visible to
this credential in the selected organization. `astro agent quarantine clear
<quarantine-uuid> --yes` performs the authorized, audited recovery mutation.
Without `--yes` it asks for confirmation; noninteractive calls must supply the
flag. Clearing permits future dispatch and does not restart a stopped task.

### Prerequisite chart source and integrity

`astrolift-opscode/helm/astrolift-prereqs` is the canonical source. The CLI
commits a release-matched snapshot plus all locked subchart archives for offline
bootstrap. `internal/charts/source.json` records the full published source
revision and SHA-256 inventory; `make vendor-charts-check` verifies every file,
including missing/extra files and archives, without network access.

To update the snapshot, publish/review canonical changes first, use a clean
opscode checkout containing that revision, configure the chart repositories
listed in `Chart.yaml`, then run:

```sh
make vendor-charts PREREQS_REPO=../astrolift-opscode PREREQS_REV=<full-published-commit>
make vendor-charts-check
```

Refresh fetches canonical `origin/main`, requires published ancestry and reads
Git blobs from the exact commit. A missing, dirty, older or unpublished sibling
fails before the embedded copy changes. Dependencies build from `Chart.lock`;
the helper never copies arbitrary sibling working files. Commit the snapshot and
inventory together. The source repository is private: CI checks local integrity,
not authenticated remote parity. A maintainer must independently verify the
inventory against that published Git tree before approving a new pin. Offline
builds do not need source-repository credentials.

### Reviewed pipeline starts and recovery

Pipeline controls use the selected organization and verified current user. List
one bounded server page with `astro pipeline list --limit 50 --json`; pass the
returned `nextCursor` as `--after` to continue. Names are resolved across server
pages and ambiguous names require an exact GUID.

```sh
astro pipeline run <pipeline-guid> --branch main --request-file ./pipeline-request.json --yes --json
astro pipeline reconcile --request-file ./pipeline-request.json --json
astro pipeline show <run-guid> --json
astro pipeline runs --pipeline <pipeline-guid> --limit 20 --json
astro pipeline cancel <run-guid> --yes --json
```

A start saves its UUID and reviewed pipeline/version/branch before dispatch in
an exclusively created private metadata file (mode `0600` on Linux/macOS;
protected current-user/SYSTEM ACL on Windows). Retain that file if the reply is
lost. Reusing it checks the original actor, server and organization and reads
the original request before any submission. A read outage does not submit; a
known reservation is inspected without resubmitting. A successful empty lookup
can submit only the original key and branch with `--yes`, while the pipeline
still matches the saved version. Reconciliation never submits. Do not create a
new request file to retry an uncertain start: a new key means a different run.

Cancellation binds the exact run version and recorded Temporal workflow/run IDs.
An acknowledgement is a request accepted by the engine; inspect `status`,
`cancellationStatus` and `cleanupStatus` independently with `pipeline show`.
Unconfirmed submission or cancellation returns an error and preserves recovery
identity. Request files and control output contain metadata, without inputs,
bearer credentials, job results or log bodies.

### Reviewed environment controls

Restart and scale use a saved review bound to the current server, organization
and actor. Explicit-environment exec waits for the authoritative admitted target
before forwarding input. Review resolves the exact app and workload identity,
including workloads beyond the old 200-row inventory limit:

```sh
astro app workload review web --app api --environment <environment-GUID> > review.json
astro app workload scale web 2 --app api --environment <environment-GUID> --review review.json --yes
astro app workload review web --app api --environment <environment-GUID> > review.json
astro app workload restart web --app api --environment <environment-GUID> --review review.json --yes
astro exec --app api --environment <environment-GUID> --workload web -- sh
astro app exec web --app api --environment <environment-GUID> -- sh
astro docs show environment-actions
```

Review again after any successful write. Stale, deleted, denied, mismatched or
unavailable targets fail without primary-environment fallback. Workload receipts
distinguish patch acceptance from rollout completion. Exec disconnect requires an
explicit new attach and does not replay input; a lost exit receipt leaves the
last input's outcome unknown. Pod UID checking is preflight only, and this client
does not claim mobile-audience, atomic binding or action-admission proof support.

### Bounded workflow authoring and recorded rounds

`workflow init --pattern review_loop` creates an explicit rejection return with
a finite `max_rounds` cap. Supported authoring patterns are `single`, `chained`,
`fan_out` and `review_loop`; supervisor/advisor labels do not select an implemented
executor. Local validation preserves per-stage `max_attempts`, `back_edge` /
`back_edge_json`, `iteration` / `iteration_json` and nested `workflow` targets.
It supports serial `collection` and `format_record` stages, and refuses malformed
local caps. The server remains authoritative for total execution budgets,
collection body ranges, imported source semantics and current target bindings.

```sh
astro status --json
astro workflow init --pattern review_loop -o review.toml
astro workflow validate review.toml
astro workflow validate review.toml --server
astro workflow execution-stages <execution-guid> --json
astro docs show bounded-workflows
astro docs search 'serial collection'
```

The exact stage reader includes recorded rounds, attempt numbers, return causes,
serial item/parent identities and separate parallel branch identities. Text
prints item/branch labels starting at one; JSON preserves the recorded zero-based
indexes. Missing metadata stays unavailable. These reads require a matching
server schema and current workflow-read authority; a schema or authorization
failure does not select another execution or substitute inferred history.
The offline bounded-workflow topic and `astrolift-workflows` skill also travel
with `astro onboard`'s docs/skills components, without a network connection.

### Exact workflow definition review and recovery

Review the exact definition GUID and its JSON Schema before dispatch:

```sh
astro workflow definitions --json
astro workflow definition-review <definition-guid> --json
astro workflow definition-start <definition-guid> --expected-revision <revision> --expected-input-schema-digest <digest> --inputs-file ./inputs.json --request-file ./definition-request.json --yes --json
astro workflow definition-reconcile --request-file ./definition-request.json --json
astro docs show reviewed-starts
```

The expected revision and schema digest flags are optional as a pair; without
them, the CLI binds the current exact review immediately before dispatch. Use
one bounded JSON object file (at most 64 KiB) for typed or complex inputs, and
omit it for a no-input definition. Sensitive schema fields accept opaque secret
references, never literal credentials. Schema validation and defaults remain
server-authoritative. Disabled or unsupported definitions cannot start.

Before dispatch, the CLI flushes an exclusively created private recovery file
(POSIX mode `0600`; Windows current-user ownership and a protected user/SYSTEM
ACL), containing only the original UUID and actor/server/org/definition/revision/
schema metadata. Existing files always perform read-only recovery: input files
are never opened or resubmitted, including after an empty lookup. An absent
record leaves the original outcome unknown; retain the file rather than making
a replacement key. Scope changes refuse recovery. Known unconfirmed engine
submission prints its exact identities and returns an error; reconciliation
can display that uncertainty without writing. Engine acceptance is separate
from execution completion. `agent run <definition-guid>` is an alias with the
same review/recovery rules; `--wait --json` emits one metadata object, retaining
a known unconfirmed receipt on failure. Waiting pins the original receipt and
reports cleanup separately from engine completion. Existing app-bound
`workflow run` is unchanged.

### Search release-matched guides offline

The embedded documentation snapshot comes from canonical `astrolift-docs`
commit [`afb03e8ab489f8ca4d3481d3b77d487e082f7d2a`](https://github.com/calliopeai/astrolift-docs/commit/afb03e8ab489f8ca4d3481d3b77d487e082f7d2a).
Check out that exact source revision and run
`make vendor-docs-check DOCS_SRC=/path/to/astrolift-docs/docs` to verify every
mapped file against it.

```sh
astro docs search 'workflow recovery'
astro docs search '"request file"' --limit 5 --json
astro docs search 'environment exec'
astro docs show reviewed-starts
astro docs show platform-notifications
astro docs show source-to-brain
astro docs show atomic-workflow-review
```

Search reads this binary's embedded public Markdown guides without network,
credentials or a configured server. It matches all case-insensitive terms;
double quotes group a contiguous phrase with normalized whitespace. Results
follow catalogue order with one source line and a snippet of at most 180
characters per matching guide. `--limit` defaults to 10, accepts 1–50 and bounds
output; JSON includes `matches`, `totalMatches` and `truncated`. Queries are
bounded to 512 UTF-8 bytes and 32 terms/phrases. Use `docs show` for a complete
guide and command `--help` for the actual executing command tree.

The `platform-notifications` guide covers genuine recipient-addressed warnings,
bounded catch-up, current authorization and historical expiry snapshots. Use the
existing `astro api graphql` command for its read queries. This topic adds no
API command or CLI notification stream. The bundled agent-inbox guide also
includes personal quiet hours for agent-message email/push; expiry warnings keep
their own delivery preferences.

The `source-to-brain` guide separates the immutable Builder artifact from a fresh
person's hosting request, including project-isolated operator targets and
ephemeral SQLite. The `atomic-workflow-review` guide covers complete native graph
review, separate definition activation and exact schedule consent with unconfirmed
engine state. These are API guides, with no new CLI API commands or runtime
acceptance claim. Use the documented bearer REST calls for Builder and existing
`astro api graphql` for supported workflow operations.

### Scoped managed resource reads

`astro project resources list` preserves its JSON array output and now walks
permission-checked server cursors. `--page --json` returns one bounded
`{items,totalCount,nextCursor}` page; use `--after` only with `--page`.
`--limit` accepts 1–200. Search and kind/status/environment/cluster-GUID filters
are sent to the server. A refused continuation or a walk exceeding the safety
bound returns an error without emitting a partial JSON array. App-owned
`astro app services list` has the same additive `--page` mode.

```sh
astro project resources list --project platform --page --limit 50 --json
astro project resources show <resource-guid> --project platform --json
astro project resources attachments <resource-guid> --project platform --limit 50 --json
astro app services show <resource-guid> --app example-api --json
astro app services match --app example-api --yes
astro app services reprovision <resource-guid> --app example-api
```

Project and app-owned resources remain separate. Basic reads contain metadata,
not configuration values, connection material, provider failure bodies or nested
grants. Names on project show/actions use at most two discovery rows, then
reread the selected exact GUID; deleted GUIDs never follow a same-name replacement.

Existing project-resource update/reprovision/attach/remove commands always carry
the fresh reviewed `contextRevision` through the write. Supply
`--expected-context-revision` to pin an earlier explicit review. Detach keeps its
existing attachment-GUID invocation: it resolves that exact visible owner and
rereads the owner GUID with the captured revision before the write. Optional
`--resource <GUID>` pins the owner explicitly; missing or inaccessible attachments
are refused without a resource scan or name fallback.
Attachments must share the owning project and cluster. An asynchronous operation
receipt proves acceptance/enqueue only; read its operation identity and status
separately. A lost response is unconfirmed and is never automatically retried.


### Exact environment logs and traces reference

The offline `logs-traces` topic covers persisted environment placement,
historical log pagination and bounded trace envelopes. It requires the
compatible server capabilities `observability.exact_environment_logs` and
`observability.scoped_trace_envelopes`.

```sh
astro docs show logs-traces
astro docs search 'collector attribution'
astro api graphql --file environment-logs.graphql --vars-file log-vars.json --json
```

The guide includes read-only query documents and explains trusted trace resource
attribution, shared-cluster placement and explicit unavailable states. Existing
CLI app/preview logs remain historical polling; no live WebSocket or export command
is added. The paired preview guide documents compatible API live/export proof and
original-requester/credential downloads, including limits of old name-only artifacts.

### Server-owned cluster keep-alive installation reference

The offline `cluster-agent-install` guide covers the server-owned
installation API behind the remote installation commands. Check the server
schema and CLI help before using them.

```sh
astro docs show cluster-agent-install
astro docs search 'heartbeat confirmation'
```

The guide covers exact cluster review, a private original request file,
credential-bound recovery and metadata-only status. Only `SUCCEEDED` with
`heartbeatConfirmed: true` establishes installation success. The separate
`logs-traces` guide explains registered CloudWatch role/external-ID threading,
collector/read-policy handoff and the future live ingestion/post-pod-loss checks
required before accepting that setup. Neither guide certifies an installed
collector, a production heartbeat or tracing activation.

### Reviewed server-owned log collector installation

Three remote commands and the offline `cluster-log-collector` guide cover
the reviewed collector installation.

```sh
astro operator cluster log-collector-review --cluster-id CLUSTER_GUID --retention-days 30 --json
astro operator cluster install-log-collector --cluster-id CLUSTER_GUID --request-file collector-install.json --json
astro operator cluster log-collector-status --operation-id OPERATION_GUID --cluster-id CLUSTER_GUID --json
astro docs show cluster-log-collector
```

The CLI requires public handshake `clusters.reviewed_log_collector_install`,
then authenticated exact target authority. Existing server-owned install-agent
now similarly requires `clusters.reviewed_agent_install`. API markers grant no
permission, provider support, node coverage or health. No local kubeconfig or
credential fallback is used.

Review and installation require exactly one of `--cluster-id` or `--slug`. A known
canonical nonzero GUID goes directly to the scoped `cluster.manage` API without
an inventory request. Current membership and credential ceilings still apply;
shared platform clusters also require the platform-operator gate. Slug discovery retains its `cluster.register` requirement;
a narrow cluster-scoped credential should use the known GUID. Knowing a GUID
grants no access. Optional `--cluster-id` on either status command verifies the
returned target before printing a receipt.

The private request file is exclusively created and flushed before dispatch.
After lost replies, the same file preserves original server/org/actor, cluster
GUID/version/source, retention and request UUID. Omitted retention uses the
stored value; explicit changes and missing source refuse without refreshing or
replacing the request. An existing slug-selected file can also be recovered with
its exact stored cluster GUID; its original bytes and tuple remain unchanged.
Files require POSIX `0600` or Windows protected current-user/
SYSTEM ACL.

Only ACTIVATED with post-loss proof timestamps confirms collector installation
and reader activation, not ongoing health or tracing. Reader-policy output is
unattached; external grants require the connection owner's action. The server
supports Linux EC2 EKS nodes, not Fargate/Windows collection. Native fixtures
prove transport/recovery behavior; no production install or ingestion is claimed.

### Shared model hosting knowledge

The release-matched `model-hosting` offline topic covers admin-gated
Hugging Face connections or immutable local sources, separate access/license/
CPU-GPU/vLLM 0.15.1 checks, storage and runtime prerequisites, recorded model-server
readiness and subsequent app subscriptions. Known source IDs grant no authority.
The CLI has no native model-management verbs; use the guide’s bounded metadata
queries with existing `astro api graphql`. Token writes use the write-only UI,
and private upload URLs must remain outside logs and metadata output.

```bash
astro docs show model-hosting
astro docs search '"immutable manifest"' --json
```

`astro docs list` and generated help reflect the executing binary. The guide
does not establish a live installation’s capability, storage setup or model
health.

### NVKE scoped login and automation

`astro auth login --scope nvke-read` requests only NVKE read access.
`astro auth login --scope nvke` requests NVKE read, resource management and
administration, including workload credentials and native maintenance where
your roles permit it. Both profiles carry only NVKE scopes, apply to the
approved organization, and do not carry app access or the platform `admin`
wildcard. The browser names the requested scopes before approval. Refresh keeps
that profile; ordinary CLI sign-ins stay unchanged.

The server must advertise `identity.nvke_scopes`; incompatible servers are refused
before sign-in. For automation, create an expiring API token with `read:nvke`,
`manage:nvke` and/or `admin:nvke` through the token picker. Each scope carries only
its corresponding NVKE permission, so select read separately where required.
Roles, organization membership, revocation and expiry continue to restrict it.

### Zentinelle read-only login

`astro auth login --scope zentinelle` requests the usual CLI scopes plus
`read:zentinelle`: status, policy, observed token usage, conformance and audit
reads. It does not add export or write authority. The browser shows the requested
scopes and account roles still apply. A server without
`identity.zentinelle_read_scope` is refused before login; upgrade that server
instead of falling back to an ordinary token. Administrative/export commands
still require a separately approved admin scope.

### Inspect a brain plan

`astro plan ls --brain <slug> --source <checkout>` lists a committed brain's
story states, target repositories and dependency blockers. Use
`astro plan show <spec-id> --brain <slug> --source <checkout> --json` for one story.
The checkout's origin must match the registered brain. Set `--revision <commit>`
to pin a snapshot, or use `--connection <id> --revision <full-sha>` for authorized
remote source reads. States come from the source manifest, not a live scheduler.
Containers expand to their stories; missing dependencies and cycles are refused.

### Dispatch a brain story

`astro agent dispatch <agent> --spec <node-id> --brain <slug> --source <checkout>
--dry-run` prints a pinned story envelope with its context recipe, linked docs,
acceptance tests and target repository/branch. Remove `--dry-run` to submit it
through normal agent dispatch. `--issue`, `--branch` and `--attempt` select its
review identity. Missing references, blocked dependencies and stories without
a test command are refused. This does not acquire a factory scheduler lease.


### NVKE infrastructure providers

`astro nvke providers` exposes the pinned NICo/LaunchLayer registry and saved
installation, configuration, manager and credential-check observations. Collection
uses an explicitly reviewed enabled management-Kubernetes (`DATASTORE`)
connection; it never selects an ambient kubeconfig or another API surface.
Both `nvke.read` and `nvke.admin` are required to collect and read private history.
READ-only access can recover the original operation metadata.

```sh
astro nvke providers catalog
astro nvke providers request --site <site-guid> --site-version 7 \
  --connection <datastore-connection-guid> --connection-version 3 \
  --request-file ./provider-request.json --wait
astro nvke providers recover --request-file ./provider-request.json --wait
astro nvke providers observation <operation-guid> --site <site-guid> --version 9
astro nvke providers identities <operation-guid> --site <site-guid> --version 9 \
  --provider nico --limit 25 --search ''
```

The new private request file is created exclusively and flushed before admission.
It contains caller/server/organization/site metadata, connection ID/version, native
pin, deadline and request UUID. Native endpoints, credentials and provider names or
inventory are excluded. Keep this original file after a lost reply; retrying it
checks the original receipt before live site/connection metadata. A missing
receipt cannot change the tuple. `recover` never admits another collection and
works after connection removal; successful receipts must report the exact frozen
source. A local wait timeout does not cancel remote collection.

History reads use the exact successful operation/version and admitted source,
without reading a current connection. Times preserve nanoseconds and generations
and counts remain decimal strings. Optional booleans remain null when unknown.
Collection success can retain partial/unknown facts and does not certify provider
readiness; credential health and manager availability are independent. Identity
search covers the full saved list on the server. Pass `nextCursor` as `--after`
with the same provider/search/page size and operation version; do not reuse it for
another view. No historical command probes native services or exports Secret values.

Native provider controllers, credentials and physical infrastructure require
separate qualification; controlled native HTTP fixtures do not establish those
outcomes. `--json` is available on every command.

NVKE operation watchers stop on a read failure and report its safe category
(transport, HTTP/GraphQL refusal, invalid response, unavailable receipt or identity
mismatch). They retain the original operation ID and a read-only
`astro nvke operation get ID` recovery command. No retry or new native admission
is performed; a stopped watcher does not cancel remote execution.

`astro nvke agent install-review OPERATION_GUID --site GUID --site-version N
--authority-version N --version N` prepares an audited review of the original
uncertain management install under current administrator and read permissions.
The reply must match the original operation and current verified agent identity,
bundle and versions. It prints typed readiness facts, decimal-string counters
and null unknowns, with no native inputs or raw diagnostics. A successful review
keeps the original install uncertain and authorizes no continuation or guard
release. Refresh source metadata after a refused or unavailable review.

`astro nvke agent install-plan` exposes read-only remaining-install proposals:

```sh
astro nvke agent install-plan prepare OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --file PRIVATE_PLAN.json --request-file NEW_PRIVATE_RECOVERY.json
astro nvke agent install-plan review OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID
astro nvke agent install-plan items OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-digest SHA256 --limit 25
```

The private preparation body has `format: 1`, the matching `planId`,
`maximumInputBytes` as a positive decimal string, and `request: null` to inherit
original authenticated inputs or a complete native management-install envelope.
Optional `overrides.options` and `overrides.files` merge into that request; null
removes a field. Full native request fields remain available. Files require
private permissions or protected Windows ACLs; `--file -` accepts stdin.

Preparation flushes a metadata-only recovery journal before the API mutation.
Reusing that journal requires the same server, organization, actor, source
versions, plan identity and exact private input bytes. A lost reply retains the
plan UUID; use `review` to recover the saved result without the private input.
`retry-preparation` explicitly asks the server to repeat only its retained
preparation intent and requires the original preparation actor/API token.
An incomplete agent plan remains refused; it is never silently overwritten.

`items` and `workloads` first review the retained plan header, then read one
server page. Both accept `--plan-digest`, `--limit` (1–100), `--search` (up to 200
characters) and `--after` from the exact same source/view/search/limit. Follow
`nextCursor` explicitly; the CLI never silently changes paging scope. Workload
counters remain decimal strings and unknown readiness stays null. Returned
source/agent identity, digests, phase observations and proposed actions are
validated before output; arbitrary peer diagnostics are excluded.

Plan requests use a bounded six-minute HTTP deadline to accommodate native
rendering and source verification; cancelling a local wait does not cancel remote
preparation. These commands require current administrator/read permissions and
the original UNCERTAIN management installation. They do not continue installation, replay the
original native command, mark its failure successful or release its effect fence.
The proposal still requires dependency closure and live skipped-resource checks
before any future reviewed execution path.


`astro nvke agent install-plan charts` prepares or reviews chart artifacts for an
exact prepared plan. This stage never executes an installation or authorizes
continuation:

```sh
astro nvke agent install-plan charts prepare OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --artifact NEW_ARTIFACT_UUID \
  --file PRIVATE_CHART_REQUEST.json --request-file NEW_PRIVATE_RECOVERY.json
astro nvke agent install-plan charts review OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --artifact ARTIFACT_UUID
astro nvke agent install-plan charts retry-preparation OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --artifact ARTIFACT_UUID
```

The private JSON body requires `format: 1`, the matching `artifactId`, `planId`
and `planDigest`, plus positive decimal int64-string `maximumBytes` and
`maximumExpandedBytes`. Optional `timeoutSeconds` is an integer from 1 to 3600
(default 300); `allowPlainHttp` defaults to false and accepts only a boolean.
Unknown or duplicate fields, null controls, numeric byte budgets, identity
mismatches and overflows are refused. Private files and stdin follow the same
permissions/size rules as plan preparation.

Preparation first reviews the parent and validates its exact version/digest. It
then exclusively writes and flushes a metadata-only artifact journal before the
private preparation mutation. The journal binds server, organization, current
actor, original source versions, plan version/digest, artifact UUID and exact-text
SHA-256. Reusing it with changed text, authority or source is refused. Private
request text is not stored in the journal or printed.

After a lost reply, keep the artifact UUID and use `charts review` to recover the
saved result without downloading again. `retry-preparation` explicitly requests
the server's original encrypted intent and requires its original caller/token;
it accepts no private input. No command silently retries preparation. An
incomplete stage remains explicit. Results preserve exact decimal byte strings
and must retain the remaining-verification state and `continuationAuthorized:
false`; foreign, stale, truncated, over-budget or authorizing results are refused.
The new routes require a matching application version. Local transport tests are
separate from the pending combined API/CLI/agent qualification and retained Linux
installation; full closure and reviewed native continuation remain open.

`astro nvke agent install-plan tree` prepares a private execution tree bound to an
exact prepared plan and chart publication:

```sh
astro nvke agent install-plan tree prepare OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --chart-artifact CHART_UUID \
  --chart-artifact-version N --chart-artifact-digest SHA256 --artifact NEW_TREE_UUID \
  --file PRIVATE_TREE_REQUEST.json --request-file NEW_PRIVATE_RECOVERY.json
astro nvke agent install-plan tree review OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --chart-artifact CHART_UUID \
  --chart-artifact-version N --chart-artifact-digest SHA256 --artifact TREE_UUID
astro nvke agent install-plan tree retry-preparation OPERATION_GUID --site SITE_GUID \
  --site-version N --authority-version N --version N --plan PLAN_UUID \
  --plan-version N --plan-digest SHA256 --chart-artifact CHART_UUID \
  --chart-artifact-version N --chart-artifact-digest SHA256 --artifact TREE_UUID
```

The private JSON request contains exactly `format: 1`, `artifactId`, `planId`,
`planDigest`, `chartArtifactId`, `chartArtifactDigest` and a positive decimal
int64-string `maximumBytes`. All identities must match the reviewed source; the
original job, plan, chart publication and tree UUIDs must be distinct. Duplicate,
unknown, case-aliased or null fields, numeric budgets and overflows are refused.
The same private-file and stdin rules as plan preparation apply.

Preparation verifies both publications and flushes a metadata-only recovery
journal before sending the exact private text. The journal also binds the chart
publication version/digest. Changed text or source cannot reuse that journal.
After a lost reply, retain the tree UUID and use `tree review`; it does not rebuild
the tree. `retry-preparation` explicitly uses the server's encrypted original
intent and requires its original caller/token. Neither command accepts new private
text or silently replays preparation.

Results preserve decimal byte strings and validate the complete source tuple,
chart digest, tree digest, file count and byte budget. The tree cannot report fewer
files than published charts or fewer bytes than their archives. Its state remains
`requires-native-rendering-images-and-live-verification` with
`continuationAuthorized: false`. Native rendering, image closure, fresh skipped
resource verification and reviewed continuation remain separate required stages.
These commands require the paired application and operator-agent tree routes.

### Authenticated install render contexts

`astro nvke agent install-plan context` captures one reviewed Helm item's render
context through the original agent and frozen credential. Configure the agent's
private render profile before preparing the parent plan. Obtain the item name
and original ordinal from `install-plan items`, and retain the prepared plan,
chart publication and execution-tree versions and digests.

```sh
astro nvke agent install-plan context prepare OPERATION_GUID \
  --site SITE_GUID --site-version 7 --authority-version 3 --version 4 \
  --plan PLAN_GUID --plan-version 2 --plan-digest PLAN_SHA256 \
  --chart-artifact CHART_GUID --chart-artifact-version 2 --chart-artifact-digest CHART_SHA256 \
  --tree TREE_GUID --tree-version 2 --tree-digest TREE_SHA256 \
  --item nktp --ordinal 6 --artifact CONTEXT_GUID \
  --file private-context.json --request-file private-context-recovery.json
```

The private JSON contains exactly `format: 1`, `artifactId`, `planId`,
`planDigest`, `treeId`, `treeDigest`, `item`, `revision`, `upgrade`,
`maximumBytes`, `maximumArtifactBytes`, `maximumCalls`, `maximumIterations`,
`timeoutSeconds`. IDs, digests and item must match the reviewed flags. Revision
and byte limits are decimal strings; for example revision `"9007199254740993"`
retains its precision. Install mode is `upgrade: false` with revision `"1"`.
The byte limit is 1–536870912, artifact limit 65536–134217728, call limit 1–2048,
iteration limit 1–64 and timeout 1–300 seconds. No helper, credential or endpoint
fields are accepted. Input files and the metadata recovery journal use owner-only
permissions; `--file -` accepts private stdin.

Use `context review` with the same source flags, item, ordinal and artifact UUID
after an unconfirmed result; it takes no private input or journal argument.
`context retry-preparation` explicitly retries the server's retained intent and
requires its original caller/token. A failed or lost response never triggers an
automatic preparation retry. Preserve the original artifact and journal.

The CLI confirms the retained Helm item and ordinal before capture, binds every
parent publication, and outputs only checked metadata and hashes. Historical
context capture leaves the original uncertain install intact. Fresh phase,
resource, credential and image verification and linked native admission remain
required; these commands never authorize continuation.

### Signed install render verification

`astro nvke agent install-plan verification prepare|review|retry-preparation`
revalidates the exact retained context using the original frozen credentials.
It requires the paired App verification mutations and agent verification route.
Retain the original job, plan, chart, tree and context versions and digests.

```sh
astro nvke agent install-plan verification prepare OPERATION_GUID \
  --site SITE_GUID --site-version 7 --authority-version 3 --version 4 \
  --plan PLAN_GUID --plan-version 2 --plan-digest PLAN_SHA256 \
  --chart-artifact CHART_GUID --chart-artifact-version 2 --chart-artifact-digest CHART_SHA256 \
  --tree TREE_GUID --tree-version 2 --tree-digest TREE_SHA256 \
  --context CONTEXT_GUID --context-version 2 --context-digest CONTEXT_SHA256 \
  --item nktp --ordinal 6 --artifact VERIFICATION_GUID \
  --file private-verification.json --request-file private-verification-recovery.json
```

The private JSON contains exactly `format: 1`, `artifactId`, `contextId`,
`contextDigest`, `planId`, `planDigest`, `treeId`, `treeDigest`, `item`,
`maximumBytes`, `maximumCaptureAgeSeconds`, `maximumCalls` and `timeoutSeconds`.
The byte limit is a canonical decimal string in 1–536870912; capture age is
1–3600 seconds, calls 1–2048 and timeout 1–300 seconds. The six original/job and
artifact UUIDs must be distinct. The source IDs, digests and item must match the
reviewed flags. Private files and the metadata journal use owner-only permissions;
`--file -` accepts stdin. The journal precedes preparation and binds the exact
input bytes, caller, server and every reviewed source version/digest.

After an unconfirmed result, use `verification review` with the same source flags
and artifact UUID. It reads the retained historical observation without another
collection. `verification retry-preparation` explicitly retries the server's
retained private intent and requires its original caller/token. Neither accepts
private request text; neither command automatically repeats a failed preparation.
Use a new artifact UUID to request a new observation.

The CLI checks context/capture/chart hashes, source versions, original item ordinal,
verification/index digests and bounded public counts before displaying metadata.
Historical recovery preserves `observedAt`; it does not renew freshness for phase
use. The result retains `continuationAuthorized: false` and
`requires-phase-use-resource-credential-schema-images-and-linked-admission`.
Fresh phase/skipped-resource/original credential checks, schema policy, image closure
and linked native admission remain required. The original uncertain install stays
in place; these commands never authorize native continuation or replay.


### Source-bound registry and local images

`astro nvke agent install-plan image prepare|review|retry-preparation` captures
an OCI registry image through the original agent. Configure the agent's private
image-policy profile before preparing the parent plan; the request selects a
reviewed policy alias. Retain the original operation, plan, chart publication and
execution-tree versions and digests.

```sh
astro nvke agent install-plan image prepare OPERATION_GUID \
  --site SITE_GUID --site-version 7 --authority-version 3 --version 4 \
  --plan PLAN_GUID --plan-version 2 --plan-digest PLAN_SHA256 \
  --chart-artifact CHART_GUID --chart-artifact-version 2 --chart-artifact-digest CHART_SHA256 \
  --tree TREE_GUID --tree-version 2 --tree-digest TREE_SHA256 \
  --artifact IMAGE_GUID --file private-image.json --request-file private-image-recovery.json
```

The private JSON contains exactly `format: 1`, `artifactId`, `planId`,
`planDigest`, `treeId`, `treeDigest`, `reference`, `policy`, `maximumBytes`,
`maximumCalls` and `timeoutSeconds`. IDs and digests must match the reviewed
flags. `maximumBytes` is a canonical decimal string in 1–9223372036854775807;
calls are 1–4096 and timeout is 1–300 seconds. Reference is a registry image
reference without a URL scheme; policy is a reviewed logical alias. Credentials,
output paths and arbitrary transport settings are not accepted. Private files
use owner-only permissions; `--file -` accepts private stdin.

For a digest-pinned OCI layout already retained by the signed execution tree,
use `--source-kind local` on prepare, review and retry. The local JSON replaces
`policy` and `maximumCalls` with exactly `sourceKind: "local"`; it retains
`maximumBytes` and `timeoutSeconds`. The reference must end in `@sha256:` plus
64 lowercase hex digits or `@sha512:` plus 128. Local verification uses no
registry profile or transport and imports no image. The response kind must match
`--source-kind` (default `registry`); local preparation also checks the requested
root digest. Kind changes require a new artifact and journal.

Preparation flushes a metadata-only journal binding the exact private input hash,
caller, server and every source version/digest before sending the request. The
journal contains no image reference, policy or credentials. After an unconfirmed
result, retain the artifact UUID and use `image review` with the same source flags.
It reads historical metadata without a new collection. `image retry-preparation`
explicitly uses the server's retained private intent and requires its original
caller/token. Neither command accepts replacement private text or automatically
repeats preparation.

The CLI checks source bindings, signed artifact/source/capture digests, the OCI
root digest, positive byte/blob counts and observation timestamp before output.
Preparation also checks the reviewed byte limit. Historical recovery does not
renew freshness. The result retains `continuationAuthorized: false` and
`requires-workload-platform-credential-phase-use-and-linked-admission`.
Rendered workload/platform closure, credential equivalence,
fresh use-time verification and linked native admission remain required.


The owned image integration case runs the compiled CLI through the real App API
and Postgres to a source-pinned agent and a private TLS registry fixture. It covers
lost replies, cold-agent historical read and explicit retry with one native image
work attempt, unchanged registry read counts during recovery and unchanged
original operation/parent artifacts. Select the exact pytest case
`test_compiled_cli_tree_prepare_lost_reply_cold_review_and_private_retry[image]`
in `scripts/integration/test_nvke_install_plan_tree.py`; select the compiled binary,
private backend test environment, native bundle, Helm/helper and Opscode source via
the existing integration environment variables. The pinned agent revision and
exact local run evidence are in `scripts/integration/nvke-install-plan-image-app-agent-local.json`.
This fixture does not prove workload/platform closure, live cluster admission or
production installation.


### Reviewed workload inventory

`astro nvke agent install-plan workload prepare|review|retry-preparation` collects
and recovers the all-item inventory for one reviewed execution tree. Use the
same original-operation, plan, chart-artifact and tree UUID/version/digest flags
as image preparation, with a distinct `--artifact` UUID. Preparation requires a
private `--file` JSON request and a private `--request-file` metadata journal.

The JSON contains `format: 1`, `artifactId`, `planId`, `planDigest`, `treeId`,
`treeDigest`, `contextBindings`, `maximumBytes`, `maximumResources` and
`timeoutSeconds`. Each Helm item has an exact
`"item-name": {"contextId": "UUID", "contextDigest": "SHA256"}` binding; native
items use the server's frozen inputs. Byte limits are canonical decimal strings
up to 67,108,864; resource limits are 1–10,000 and timeout is 1–300 seconds.
No helper, kubeconfig, private path or native command enters the request.

The journal is written before acquisition and retains source metadata and the
complete input hash. After a lost reply, preserve its UUID and source versions
and use `workload review`. `retry-preparation` explicitly reuses the server's
retained private intent under the original caller/token. Output contains counts,
digests and observation time. Inventory collection keeps native continuation
unauthorized; signed image closure and linked admission remain separate work.

Registry image acquisition may bind a reviewed workload inventory with
`astro nvke agent install-plan image prepare|review|retry-preparation` and the
complete `--workload <uuid> --workload-version <version> --workload-digest <sha256>`
triple. The private preparation JSON must include the matching `workloadId` and
`workloadDigest`. The CLI reviews that inventory before acquisition and retains
the tuple in its private metadata journal. Historical review and retry must keep
it; omitting it cannot downgrade to graph-only evidence. This mode supports
registry references found in rendered workloads even when absent from
`images.txt`. Local image mode does not accept workload bindings. Image evidence
continues to require platform/credential proof and linked admission.

### Signed image bindings

`astro nvke agent install-plan image-binding prepare|review|retry-preparation`
binds retained image proofs to the reviewed workload inventory. Keep the exact
original-operation, plan, chart and tree flags, add the required
`--workload`, `--workload-version` and `--workload-digest` tuple, and choose a
distinct `--artifact` UUID. The CLI reviews every parent and the workload before
the binding request.

Preparation takes a private `--file` and a private `--request-file` metadata
journal. JSON fields are `format: 1`, `artifactId`, `planId`, `planDigest`,
`treeId`, `treeDigest`, `workloadId`, `workloadDigest`, `imageBindings`,
`maximumBytes`, `maximumImageBytes` and `timeoutSeconds`. Each image reference
selects exactly `{ "sourceKind": "local|registry", "artifactId": "UUID",
"artifactDigest": "PUBLIC_ARTIFACT_SHA256" }`. The source kind is either
`local` or `registry`; use the retained image's public artifact digest. Duplicate
keys, aliases, unknown/private fields and parent UUID collisions are refused.
Output bytes are limited to 67,108,864, image bytes to 9,223,372,036,854,775,807
and timeout to 300 seconds; byte budgets are canonical positive decimal strings.

The journal is durable before the request and contains source metadata and an
input hash. It does not retain image references or proof selections. A lost
reply preserves the original UUID: use `image-binding review`, then an explicit
`retry-preparation` when needed. Recovery uses the server's retained private
intent under its original caller/token. Results contain only digests, counts,
verified bytes and observation time. Binding evidence does not authorize native
continuation or replace operator/platform/credential/import/fresh-use checks.


### Immutable phase payloads and execution trees

`astro nvke agent install-plan image-payload prepare|review|retry-preparation` and
`astro nvke agent install-plan immutable-execution-tree prepare|review|retry-preparation`
prepare and recover artifacts for the original uncertain management installation.
Keep the reviewed operation/site/authority, plan, chart, tree and workload flags
used by `image-binding`, and add `--binding`, `--binding-version` and
`--binding-digest`. The binding digest is the binding's `bindingDigest`, not its
public `artifactDigest`. Choose a distinct `--artifact` UUID. Each command reviews
all parents and the image binding before requesting the selected artifact.

Preparation requires private `--file` input and a private `--request-file`
metadata journal. Both request kinds contain exactly `format: 1`, `artifactId`,
`planId`, `planDigest`, `treeId`, `treeDigest`, `bindingId`, `bindingDigest`,
`maximumBytes` and `timeoutSeconds`. Phase payloads additionally require `item`
and `maximumResources`. Sealed trees instead require `payloadBindings`: one entry
for every original phase, including completed phases, keyed by its exact name.
Each entry contains only `{ "artifactId": "PAYLOAD_UUID", "artifactDigest":
"PUBLIC_PAYLOAD_ARTIFACT_SHA256" }`. Payload UUIDs must be distinct from each
other and all parent/output UUIDs. No private file paths or dispatch controls are
accepted in the request.

Byte budgets are canonical positive decimal strings: at most 67,108,864 for a
phase payload and 9,223,372,036,854,775,807 for a sealed tree. Payload resource
budgets are 1–10,000; timeout is 1–300 seconds. Duplicate keys, aliases, unknown
fields, mismatched sources and malformed summaries are refused. The journal is
saved before API preparation and contains reviewed source metadata and an input
hash; it omits phase names and payload selections. Changed input cannot reuse it.

After a lost response, keep the original artifact UUID and use `review` first.
`retry-preparation` explicitly uses the server's retained encrypted intent under
the original caller/token. Neither command needs a new private input file.
Results expose source digests, bounded counts, sizes and observation times. These
artifacts do not authorize native continuation or release the original uncertainty
fence; fresh platform, credential, import/use and linked admission checks remain.

### Admitted-Pod pull-authority observations

`astro nvke agent install-plan pull-authority prepare|review|retry-preparation`
uses the reviewed operation, plan, chart, tree, workload and image-binding flags.
Select a distinct `--artifact` UUID. Preparation requires private `--file` JSON
and a private `--request-file` metadata journal, saved before the request is sent.

The JSON contains exactly `format: 1`, `artifactId`, `planId`, `planDigest`,
`treeId`, `treeDigest`, `bindingId`, `bindingDigest`, `selectedPods`,
`maximumBytes`, `maximumCalls` and `timeoutSeconds`. `selectedPods` maps explicit
`namespace/pod-name` keys to distinct live Pod UIDs. The byte budget is a canonical
positive decimal string up to 67,108,864; calls are integers up to 32,768 and must
allow two reads per selected Pod plus the cluster identity bracket. Timeout is
1–300 seconds. Duplicate keys, aliases, nulls, paths and unsupported fields refuse.

The journal binds exact input bytes and reviewed source metadata without storing
Pod names or UIDs. Preserve it after a lost reply and use `review`; explicit
`retry-preparation` uses the server's original encrypted intent and caller/token.
Review and retry take no new private input or credential path. Results contain
only source digests, observation time and Pod/account/Secret/missing-reference
counts. Counts are checked against the selected Pod scope and read-call budget.

This observes admitted-Pod references separately from current ServiceAccount
references. It does not prove workload ownership, native kubelet/plugin or
original/proposed registry credential correspondence, successful pulls or linked
admission. Continuation remains false and the original uncertainty fence stays.

### Node/image platform observations

`astro nvke agent install-plan node-platforms prepare|review|retry-preparation`
uses the same reviewed operation, plan, chart, tree, workload and binding flags
as immutable artifact controls. Choose a distinct `--artifact` UUID. Preparation
requires private `--file` JSON and a private `--request-file` metadata journal.

The input contains exactly `format: 1`, `artifactId`, `planId`, `planDigest`,
`treeId`, `treeDigest`, `bindingId`, `bindingDigest`, `nodePlatforms`,
`maximumImageBytes`, `maximumMetadataBytes`, `maximumBytes`,
`maximumObservationBytes`, `maximumHelperBytes`, `maximumCalls`, `maximumPairs`
and `timeoutSeconds`. Each node entry contains exactly `uid`, `runtimeProfile`
and `platform`. Platform requires `os`/`architecture`, with optional `variant`,
`os.version` and string-array `os.features`. Node UIDs must be distinct. Supported
profiles are containerd 2.3.0, 2.3.4, 2.3.7, 2.2.3, 2.1.7 and 1.7.31, named
`containerd/v<version>`.

All byte limits are canonical positive decimal strings. Image/helper budgets
are int64; metadata/observation budgets are at most 64 MiB; output is at most
16 MiB. Calls are at most 65,536 and at least `4 * nodes + 4`; pairs are at most
100,000; timeout is 1–300 seconds. Private input is limited to 1 MiB. Duplicate
keys, aliases, unknown fields, caller helper paths and malformed summaries refuse.

The journal saves only source identities and the exact input hash before API
preparation. It excludes node names, platforms and credentials. After a lost
reply, review the retained artifact first. Explicit retry uses the server's
original encrypted intent and caller/token. No command automatically replays
preparation. Results expose digests, bounded counts and historical observation
time. CPU/importer attestation, scheduling, credentials, availability, fresh phase
use and linked admission remain required; continuation stays unauthorized.

The owned integration case `scripts/integration/test_nvke_node_platform_browser.py`
qualifies the compiled CLI and production browser recovery controller against
real persistence and the authenticated native agent. Select the frontend and
Storybook with `NVKE_TEST_NODE_PLATFORMS_FRONTEND` and
`NVKE_TEST_NODE_PLATFORMS_STORYBOOK`, and all five compiled selectors with
`NVKE_TEST_PLATFORM_HELPERS`. The case retains the existing pinned native-tool
and database fixture requirements. Controlled Node API responses verify transport,
source binding and cold recovery; they do not attest physical CPUs or importer
binaries, scheduling, image availability or native admission.
### Private Secret candidate interpretation

`astro nvke agent install-plan pull-secret-analysis prepare|review|retry-preparation`
adds `--pull-authority`, `--pull-authority-version` and `--pull-authority-digest`
to the exact original/plan/chart/tree/workload/image-binding flags above. Use the
prepared pull observation's `authorityDigest` and a distinct `--artifact` UUID.

Preparation takes private `--file` JSON (or `-` for stdin) and a private
`--request-file` metadata journal. The JSON contains exactly `format: 1`,
`artifactId`, `planId`, `planDigest`, `treeId`, `treeDigest`, `bindingId`,
`bindingDigest`, `pullAuthorityId`, `pullAuthorityDigest`, `imageSelections`,
`maximumBytes`, `maximumHelperBytes` and `timeoutSeconds`. Each of 1–1,024 image
selections contains exactly `podKey` (`namespace/pod-name`), `imagePointer`
(`/spec/containers/N/image`, `/spec/initContainers/N/image` or
`/spec/ephemeralContainers/N/image`) and an explicit boolean
`ensureSecretPulledImages`. Image uses must be distinct. Both byte budgets are
canonical positive decimal strings up to 67,108,864; the per-helper output budget
cannot exceed the total budget. Timeout is an integer from 1–300 seconds.

The fsynced journal binds the parent observation, exact input-byte SHA and source
metadata without retaining image selections or credentials. After a lost reply,
preserve the artifact ID and journal and use `review`. Explicit
`retry-preparation` uses the original encrypted server intent; review and retry
accept no new input file. Changed input bytes or parent metadata refuse reuse.

Output contains only source metadata, capture/interpretation times and image-use,
candidate and missing-reference counts. The feature setting is an explicit
interpretation choice, not observed kubelet configuration. Candidates cover only
admitted Pod Secrets under the pinned native profile; they do not establish node
keyrings/plugins, runtime trust, registry authorization, successful pulls,
availability or linked admission. Continuation stays false.

`astro nvke agent install-plan pull-runtime review OPERATION_GUID` reads historical
Pod/node pull correspondence from already prepared captures. Supply the normal
original source flags and `--pull-authority`, `--pull-authority-version`,
`--pull-authority-digest`, `--artifact` (existing Secret analysis),
`--analysis-version`, `--analysis-digest`, `--node-platform`,
`--node-platform-version` and `--node-platform-digest`. The analysis and node
flags use the analysis authorityDigest and node platformDigest (signed capture
index digests), rather than their public artifactDigest tags. Output includes both exact
public parent records, counts, a correspondence digest and historical times.
The command accepts no private input or recovery journal, never prepares or
retries a capture, and keeps continuation unauthorized. Registry access, actual
image availability, ownership/scheduling and linked native admission require
separate evidence.

The integration helper `scripts/integration/pull_runtime_browser_qualification.py`
accepts an existing real App source and prepared parent records for the owned
HTTP-backed browser story. It snapshots the original operation and all supplied
parent rows, exercises a deliberately lost read response and explicit repeat
read, and requires every row to remain unchanged. It creates no parent records.
Its static/import checks do not establish a connected browser qualification;
that requires running it against the actual App/database/native fixture.
The opt-in `scripts/integration/test_nvke_pull_runtime_browser.py` consumes a
private owned native handoff selected by `NVKE_TEST_PULL_RUNTIME_HOST_HANDOFF`
and a compiled CLI selected by `ASTROLIFT_NVKE_CLI`. It verifies the actual authority, matches the controlled uncertain original,
registers the retained native parents through normal App preparation paths,
compares direct App and compiled CLI results with the native summary, and
requires two successful audited browser reads. Parent registration uses
`scripts/integration/pull_runtime_parent_qualification.py`; no prepared App rows
are fabricated. Original dispatch and physical installation remain outside this
fixture. The connected test is pending qualification.

For host/App qualification against a disposable Linux agent, the integration-only
`DockerAgentBridge` in `scripts/integration/docker_agent_bridge.py` carries opaque
TLS bytes over `docker exec` to the container's loopback listener. It binds one
exact container/run nonce, preserves end-to-end client certificate checks and
uses no published container port or external container network. It does not
create installation admissions. The manual
`scripts/integration/qualify_docker_agent_bridge.py` accepts a prepared private
`--profile`, an `--opscode` checkout and a fresh `--output` prefix; it freezes the
runtime sources, verifies real host mTLS and missing-client refusal, checks run
binding and target immutability, and cleans up its proxy/container. Its passing
record qualifies transport only, not App/PostgreSQL/artifact or lifecycle flows.

Qualification wrappers can use `scripts/integration/qualification_result.py` to
require named literal-true success checks and integer-zero cleanup statuses.
Explicit failure metadata rejects an otherwise zero process status. The retained
host-native v2 report has a false zero marker from exception-variable shadowing;
`qualification/nvke-pull-runtime-browser-integration-local.json` records the
corrective assessment. It is an unsuccessful integrated run, despite its host
SDK matching the native summary. The corrected fixture/tool-binding run remains
separately pending.

### Service accounts

Use an elevated platform operator session in the target organization to create or revoke a managed identity. Listing requires member management access. Creation returns no password or token. The default profile grants no role. The optional `factory-launcher` profile binds launcher permissions at organization scope without inheritance. Credential approval is separate.

```sh
astro --org acme service-account create svc-build
astro --org acme service-account list --json
astro --org acme service-account show svc-build
astro --org acme service-account revoke svc-build --yes
```

Revocation disables the account and invalidates its tokens and leases. Its name stays reserved.

### Review Factory service access

Run the following with your organization, service account, pinned environment and launcher workload ID.

```sh
astro --org acme service-account review-factory svc-build --spec pilot --workload 22222222-2222-2222-2222-222222222222
```

Add `--workflow UUID` to request review of a configured workflow. Verify the listed stages before opting in to dispatch. If the server omits the workflow details, stop and check the server version.

The command resolves the organization and prints a review link. Use `--open` to open the browser or `--json` to print the URL and review status. The link carries only form values. Check the account, organization, workload, image digest and requested permissions in the browser before approving. Older servers show a blank form. Closing the page before approval leaves access unchanged. Always check existing leases before requesting a renewal.
