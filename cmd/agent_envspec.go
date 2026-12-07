// Package cmd — `astro agent env-spec ...`: CRUD for AgentEnvironmentSpec
// (the dispatch recipe: image, the config repo + manifest_path a Brief is
// assembled from, secret refs, env). Calls the control-plane GraphQL API.
//
// upsert is idempotent: it queries the spec by slug, then updates (slug-keyed,
// org from the token) or creates (needs an org — resolved via resolveOrg, so
// --org / `astro org use` / the picker all apply).
package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

const createSpecMutation = `mutation($input: CreateAgentEnvironmentSpecInput!, $orgId: ID!) {
  createAgentEnvironmentSpec(input: $input, orgId: $orgId) { ok errors { message } data { slug } }
}`

const updateSpecMutation = `mutation($slug: String!, $input: UpdateAgentEnvironmentSpecInput!) {
  updateAgentEnvironmentSpec(slug: $slug, input: $input) { ok errors { message } data { slug } }
}`

const deleteSpecMutation = `mutation($slug: String!) {
  deleteAgentEnvironmentSpec(slug: $slug) { ok errors { message } }
}`

// Sent only with --with-secrets, so a platform without the argument still
// answers a plain delete.
const deleteSpecWithSecretsMutation = `mutation($slug: String!) {
  deleteAgentEnvironmentSpec(slug: $slug, deleteSecretValues: true) { ok errors { message } }
}`

type specMutationResult struct {
	Ok     bool `json:"ok"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func specMutErr(r specMutationResult, op string) error {
	if r.Ok {
		return nil
	}
	if len(r.Errors) > 0 {
		return fmt.Errorf("%s failed: %s", op, r.Errors[0].Message)
	}
	return fmt.Errorf("%s failed", op)
}

func parsePairs(items []string, what string) (map[string]string, error) {
	out := map[string]string{}
	for _, raw := range items {
		k, v, ok := strings.Cut(raw, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("--%s must be KEY=VALUE, got %q", what, raw)
		}
		out[strings.TrimSpace(k)] = v
	}
	return out, nil
}

var (
	envSpecName         string
	envSpecAgentType    string
	envSpecImageTag     string
	envSpecRuntime      string
	envSpecToolPreset   string
	envSpecConfigRepo   string
	envSpecConfigBranch string
	envSpecManifestPath string
	envSpecAllowInstall bool
	envSpecVNC          bool
	envSpecNonRoot      bool
	envSpecBoxWorkspace bool
	envSpecEnv          []string
	envSpecSecret       []string
	envSpecCredential   []string
	envSpecNoCredential bool
)

// parseCredentialRequests reads --credential ENV_VAR=kind:scope into the rows the
// platform stores. The scope keeps its own colons (scm:owner/repo:write), so
// only the first one after the kind divides them.
func parseCredentialRequests(items []string) ([]map[string]string, error) {
	out := make([]map[string]string, 0, len(items))
	for _, raw := range items {
		envVar, request, ok := strings.Cut(raw, "=")
		kind, scope, cut := strings.Cut(request, ":")
		envVar, kind, scope = strings.TrimSpace(envVar), strings.TrimSpace(kind), strings.TrimSpace(scope)
		if !ok || !cut || envVar == "" || kind == "" || scope == "" {
			return nil, fmt.Errorf("--credential must be ENV_VAR=kind:scope, got %q", raw)
		}
		out = append(out, map[string]string{"kind": kind, "scope": scope, "env_var": envVar})
	}
	return out, nil
}

// applyCredentialRequests sends credentialRequests only when asked: an upsert
// that says nothing leaves the spec's requests as they were, and a control
// plane that predates the field is never sent it.
func applyCredentialRequests(cmd *cobra.Command, input map[string]interface{}) error {
	declared := cmd.Flags().Changed("credential")
	if declared && envSpecNoCredential {
		return fmt.Errorf("--credential and --no-credentials cannot be used together")
	}
	if envSpecNoCredential {
		input["credentialRequests"] = []map[string]string{}
		return nil
	}
	if !declared {
		return nil
	}
	requests, err := parseCredentialRequests(envSpecCredential)
	if err != nil {
		return err
	}
	input["credentialRequests"] = requests
	return nil
}

var agentEnvSpecCmd = &cobra.Command{
	Use:     "env-spec",
	Aliases: []string{"envspec", "spec"},
	Short:   "Manage agent environment specs (image + config repo/manifest + secrets)",
}

var agentEnvSpecUpsertCmd = &cobra.Command{
	Use:   "upsert <slug>",
	Short: "Create or update an agent environment spec (idempotent)",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvSpecUpsert,
}

var agentEnvSpecLsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List agent environment specs in the working org",
	RunE:  runEnvSpecLs,
}

var agentEnvSpecRmCmd = &cobra.Command{
	Use:   "rm <slug>",
	Short: "Delete an agent environment spec",
	Long: `Deletes the environment. Its secret references go with it, but the values
they point at stay in the secret store unless --with-secrets is given.

--with-secrets also deletes the stored values that only this environment's own
references name, which is what a per-run environment should do so its secrets
do not pile up in the store. A value another environment also references, one
that comes from a managed service, and a #field view onto a multi-field secret
are left. It needs the secret.write permission, and if a value cannot be
deleted the environment is kept so the command can be run again.`,
	Args: cobra.ExactArgs(1),
	RunE: runEnvSpecRm,
}

func runEnvSpecUpsert(cmd *cobra.Command, args []string) error {
	slug := args[0]
	ctx := cmd.Context()
	client, cfg, _, err := loadActiveClient(ctx, boolFlag(cmd, "debug"))
	if err != nil {
		return err
	}
	if envSpecAgentType != "claude" && envSpecAgentType != "codex" {
		return fmt.Errorf("--agent-type must be claude or codex, got %q", envSpecAgentType)
	}
	envVars, err := parsePairs(envSpecEnv, "env")
	if err != nil {
		return err
	}
	secretPairs, err := parsePairs(envSpecSecret, "secret")
	if err != nil {
		return err
	}
	secretRefs := make([]map[string]string, 0, len(secretPairs))
	for envVar, uri := range secretPairs {
		secretRefs = append(secretRefs, map[string]string{"env_var": envVar, "uri": uri})
	}
	name := envSpecName
	if name == "" {
		name = slug
	}

	common := map[string]interface{}{
		"name":         name,
		"agentType":    envSpecAgentType,
		"imageTag":     envSpecImageTag,
		"runtime":      envSpecRuntime,
		"toolPreset":   envSpecToolPreset,
		"allowInstall": envSpecAllowInstall,
		"vncEnabled":   envSpecVNC,
		"configRepo":   envSpecConfigRepo,
		"configBranch": envSpecConfigBranch,
		"secretRefs":   secretRefs,
		"envVars":      envVars,
	}
	// Only send configManifestPath when set — older control planes (pre
	// manifest_path) don't define the field and reject it outright.
	if envSpecManifestPath != "" {
		common["configManifestPath"] = envSpecManifestPath
	}
	applyNonRoot(cmd, common)
	applyBoxWorkspace(cmd, common)
	if err := applyCredentialRequests(cmd, common); err != nil {
		return err
	}

	org, err := resolveOrg(cmd, ctx, client, cfg)
	if err != nil {
		return err
	}

	// Already exists? -> update (slug-keyed, org from token).
	var existing struct {
		AgentEnvironmentSpec *struct {
			Slug string `json:"slug"`
		} `json:"agentEnvironmentSpec"`
	}
	if err := client.GraphQL(ctx,
		`query($slug:String!){ agentEnvironmentSpec(slug:$slug){ slug } }`,
		map[string]interface{}{"slug": slug}, &existing); err != nil {
		return err
	}

	if existing.AgentEnvironmentSpec != nil {
		var resp struct {
			Result specMutationResult `json:"updateAgentEnvironmentSpec"`
		}
		if err := client.GraphQL(ctx, updateSpecMutation,
			map[string]interface{}{"slug": slug, "input": common}, &resp); err != nil {
			return err
		}
		if err := specMutErr(resp.Result, "update"); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Updated env-spec %s\n", slug)
		return nil
	}

	// Create in the same organization used for the lookup.
	createInput := map[string]interface{}{"slug": slug}
	for k, v := range common {
		createInput[k] = v
	}
	var resp struct {
		Result specMutationResult `json:"createAgentEnvironmentSpec"`
	}
	if err := client.GraphQL(ctx, createSpecMutation,
		map[string]interface{}{"input": createInput, "orgId": org.ID}, &resp); err != nil {
		return err
	}
	if err := specMutErr(resp.Result, "create"); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Created env-spec %s in org %s\n", slug, org.Slug)
	return nil
}

// applyNonRoot sends runAsNonRoot only when --non-root is given: older control
// planes reject the unknown field, and an upsert that omits the flag leaves the
// spec's mode as it was.
func applyNonRoot(cmd *cobra.Command, input map[string]interface{}) {
	if cmd.Flags().Changed("non-root") {
		input["runAsNonRoot"] = envSpecNonRoot
	}
}

// Omitted flags preserve existing specs and compatibility with older servers.
func applyBoxWorkspace(cmd *cobra.Command, input map[string]interface{}) {
	if cmd.Flags().Changed("box-workspace") {
		input["boxWorkspace"] = envSpecBoxWorkspace
	}
}

func runEnvSpecLs(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	client, cfg, _, err := loadActiveClient(ctx, boolFlag(cmd, "debug"))
	if err != nil {
		return err
	}
	org, err := resolveOrg(cmd, ctx, client, cfg)
	if err != nil {
		return err
	}
	type specRow struct {
		Slug       string `json:"slug"`
		AgentType  string `json:"agentType"`
		ImageTag   string `json:"imageTag"`
		ConfigRepo string `json:"configRepo"`
	}
	var resp struct {
		AgentEnvironmentSpecs []specRow `json:"agentEnvironmentSpecs"`
	}
	// configManifestPath is intentionally not queried: control planes that
	// predate the field reject the whole query. Omit until the backend ships it.
	if err := client.GraphQL(ctx,
		`query($orgId:ID!){ agentEnvironmentSpecs(orgId:$orgId){ slug agentType imageTag configRepo } }`,
		map[string]interface{}{"orgId": org.ID}, &resp); err != nil {
		return err
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, resp.AgentEnvironmentSpecs)
	}
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SLUG\tTYPE\tIMAGE\tCONFIG")
	for _, s := range resp.AgentEnvironmentSpecs {
		img := s.ImageTag
		if img == "" {
			img = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Slug, s.AgentType, img, s.ConfigRepo)
	}
	return w.Flush()
}

func runEnvSpecRm(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	client, _, _, err := loadActiveClient(ctx, boolFlag(cmd, "debug"))
	if err != nil {
		return err
	}
	return deleteEnvSpec(cmd, ctx, client, args[0], boolFlag(cmd, "with-secrets"))
}

// deleteEnvSpec deletes an environment and, with withSecrets, the stored secret
// values that only its own references name (platform #2953).
func deleteEnvSpec(cmd *cobra.Command, ctx context.Context, client *api.Client, slug string, withSecrets bool) error {
	query := deleteSpecMutation
	if withSecrets {
		query = deleteSpecWithSecretsMutation
	}
	var resp struct {
		Result specMutationResult `json:"deleteAgentEnvironmentSpec"`
	}
	if err := client.GraphQL(ctx, query, map[string]interface{}{"slug": slug}, &resp); err != nil {
		if withSecrets && errors.Is(err, api.ErrSchemaMismatch) {
			return errors.New("this server cannot delete an environment's secret values with it; it needs an Astrolift control plane with astrolift-app#2953. Nothing was deleted")
		}
		return err
	}
	if err := specMutErr(resp.Result, "delete"); err != nil {
		return err
	}
	if withSecrets {
		fmt.Fprintf(cmd.OutOrStdout(), "Deleted env-spec %s and the secret values only it referenced\n", slug)
		return nil
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Deleted env-spec %s\n", slug)
	return nil
}

func init() {
	agentEnvSpecRmCmd.Flags().Bool("with-secrets", false, "Also delete the stored secret values only this environment references")
	f := agentEnvSpecUpsertCmd.Flags()
	f.StringVar(&envSpecName, "name", "", "Display name (defaults to slug)")
	f.StringVar(&envSpecAgentType, "agent-type", "", "Agent runtime: claude|codex (required)")
	f.StringVar(&envSpecImageTag, "image-tag", "", "Explicit image URI (wins over --runtime)")
	f.StringVar(&envSpecRuntime, "runtime", "", "Catalog runtime short-name (used if --image-tag blank)")
	f.StringVar(&envSpecToolPreset, "tool-preset", "", "Named tool bundle")
	f.StringVar(&envSpecConfigRepo, "config-repo", "", `"owner/repo" of the config repo`)
	f.StringVar(&envSpecConfigBranch, "config-branch", "main", "Config repo branch")
	f.StringVar(&envSpecManifestPath, "manifest-path", "", "Repo-relative path to the agent's astrolift.toml (or its dir)")
	f.BoolVar(&envSpecAllowInstall, "allow-install", false, "Allow runtime package installs")
	f.BoolVar(&envSpecVNC, "vnc", false, "Enable VNC for this spec")
	f.BoolVar(&envSpecBoxWorkspace, "box-workspace", false, "Prepare the configured repos, dependencies and MCP before starting a box session")
	f.BoolVar(&envSpecNonRoot, "non-root", false, "Run pods as the non-root agent user with all capabilities dropped (excludes --allow-install)")
	f.StringArrayVar(&envSpecEnv, "env", nil, "Non-secret env var KEY=VALUE (repeatable)")
	f.StringArrayVar(&envSpecSecret, "secret", nil, "Secret ref ENV_VAR=secret-store-name (repeatable)")
	f.StringArrayVar(&envSpecCredential, "credential", nil, "Credential the broker issues to each run, ENV_VAR=kind:scope, e.g. GITHUB_TOKEN=scm_installation_token:scm:acme/api:read (repeatable; replaces the spec's list; needs secret.approve)")
	f.BoolVar(&envSpecNoCredential, "no-credentials", false, "Clear the spec's credential requests (needs secret.approve)")
	_ = agentEnvSpecUpsertCmd.MarkFlagRequired("agent-type")

	agentEnvSpecCmd.AddCommand(agentEnvSpecUpsertCmd, agentEnvSpecLsCmd, agentEnvSpecRmCmd)
	agentCmd.AddCommand(agentEnvSpecCmd)
}
