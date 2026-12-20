package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/calliopeai/astrolift-cli/internal/config"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

// The credentials Astrolift made and keeps, and rotating any of them
// (astrolift-app#3041). No value is ever returned. What to rotate is chosen
// here from the list, sent back by id, and held to the fingerprint the server
// gave for it, so what was shown is what is rotated.

type credentialReader struct {
	AppSlug         string `json:"appSlug"`
	EnvironmentName string `json:"environmentName"`
}

type credential struct {
	ID          string             `json:"id"`
	Kind        string             `json:"kind"`
	ServiceKind string             `json:"serviceKind"`
	Label       string             `json:"label"`
	ClusterSlug string             `json:"clusterSlug"`
	IssuedAt    time.Time          `json:"issuedAt"`
	RotatedAt   *time.Time         `json:"rotatedAt"`
	CanRotate   bool               `json:"canRotate"`
	Refusal     string             `json:"refusal"`
	Interrupts  bool               `json:"interrupts"`
	Readers     []credentialReader `json:"readers"`
}

type manualCredential struct {
	Count int    `json:"count"`
	What  string `json:"what"`
	Needs string `json:"needs"`
}

type credentialList struct {
	Credentials []credential       `json:"credentials"`
	Fingerprint string             `json:"fingerprint"`
	Manual      []manualCredential `json:"manual"`
}

type credentialRotation struct {
	ID    string `json:"id"`
	State string `json:"status"`
	Items []struct {
		CredentialID string `json:"credentialId"`
		Label        string `json:"label"`
		Status       string `json:"status"`
		Error        string `json:"error"`
	} `json:"items"`
}

const credentialListQuery = `query Credentials($selection: AstroliftCredentialSelection) {
  astroliftCredentials(selection: $selection) {
    credentials { id kind serviceKind label clusterSlug issuedAt rotatedAt canRotate refusal interrupts readers { appSlug environmentName } }
    fingerprint
    manual { count what needs }
  }
}`

const credentialRotationFields = `id status items { credentialId label status error }`

const credentialsNeedServer = "this server does not offer credential rotation; it needs an Astrolift control plane with astrolift-app#3042"

// credentialPollEvery is how often --wait asks again; tests shorten it.
var credentialPollEvery = 5 * time.Second

var credentialsCmd = &cobra.Command{
	Use:   "credentials",
	Short: "See and rotate the credentials Astrolift keeps",
	Long: `Lists the credentials Astrolift made and keeps, such as managed database
passwords, and rotates any of them. No value is ever printed.

For the platform operator: sign in with "astro auth login --scope admin".
An ordinary sign-in is refused.`,
}

const credentialFilterHelp = `
Narrow by --cluster, --org, --team, --project, --app, --environment, --type,
--service, --credential and --not-since, and leave some out with --except.
Different flags narrow the choice. --cluster, --app, --environment, --type,
--service and --credential can be repeated, which widens it.`

var credentialsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List credentials, who uses each and when it was last replaced",
	Long:  "Lists the credentials Astrolift made and keeps, oldest first.\n" + credentialFilterHelp,
	Args:  cobra.NoArgs,
	RunE:  credentialsRunE(runCredentialsList),
}

var credentialsRotateCmd = &cobra.Command{
	Use:   "rotate",
	Short: "Show what a rotation would do, and do it with --yes",
	Long: `Rotates credentials one at a time. Without --yes it only shows what would be
replaced and which apps would be interrupted, with a plan to pass back.

While a database is rotated its apps cannot open new connections, usually for
about a minute and a half, and are then restarted.

With --yes --plan <plan> nothing is rotated unless it is still exactly what was
shown. Rotating with nothing selected needs --everything.
` + credentialFilterHelp,
	Example: `  astro credentials rotate --cluster acme-west --not-since 2026-12-01
  astro credentials rotate --everything --except service:01a2... --yes --wait`,
	Args: cobra.NoArgs,
	RunE: credentialsRunE(runCredentialsRotate),
}

var credentialsStatusCmd = &cobra.Command{
	Use:   "status [rotation-id]",
	Short: "Show a rotation's progress; the latest one by default",
	Args:  cobra.MaximumNArgs(1),
	RunE:  credentialsRunE(runCredentialsStatus),
}

var credentialsStopCmd = &cobra.Command{
	Use:   "stop <rotation-id>",
	Short: "Stop a rotation once the credential in hand is finished",
	Args:  cobra.ExactArgs(1),
	RunE: credentialsRunE(func(cmd *cobra.Command, ctx context.Context, client *api.Client, _ *config.Config, args []string) error {
		return changeCredentialRotation(cmd, ctx, client, "stopCredentialRotation", args[0])
	}),
}

var credentialsResumeCmd = &cobra.Command{
	Use:   "resume <rotation-id>",
	Short: "Go on with what is left of a rotation, trying again what failed",
	Args:  cobra.ExactArgs(1),
	RunE: credentialsRunE(func(cmd *cobra.Command, ctx context.Context, client *api.Client, _ *config.Config, args []string) error {
		return changeCredentialRotation(cmd, ctx, client, "resumeCredentialRotation", args[0])
	}),
}

type credentialsRun func(*cobra.Command, context.Context, *api.Client, *config.Config, []string) error

func credentialsRunE(run credentialsRun) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		client, cfg, _, err := loadActiveClient(cmd.Context(), boolFlag(cmd, "debug"))
		if err != nil {
			return err
		}
		return run(cmd, cmd.Context(), client, cfg, args)
	}
}

func addCredentialFilters(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringSlice("cluster", nil, "Cluster slug")
	f.StringSlice("environment", nil, "Environment name, such as production")
	f.StringSlice("type", nil, "database_password, zentinelle_gateway or service_credential")
	f.StringSlice("service", nil, "Kind of service, such as postgres or redis")
	f.StringSlice("credential", nil, "Credential id, from the list")
	f.StringSlice("except", nil, "Credential id to leave out")
	f.String("not-since", "", "Only those last replaced, or made, before this date (2026-12-01) or time (RFC 3339)")
}

func fetchCredentials(ctx context.Context, client *api.Client, selection map[string]interface{}) (credentialList, error) {
	var resp struct {
		List credentialList `json:"astroliftCredentials"`
	}
	variables := map[string]interface{}{"selection": nil}
	if selection != nil {
		variables["selection"] = selection
	}
	if err := client.GraphQL(ctx, credentialListQuery, variables, &resp); err != nil {
		return credentialList{}, credentialsError("listing credentials", err)
	}
	return resp.List, nil
}

func credentialsError(doing string, err error) error {
	if errors.Is(err, api.ErrSchemaMismatch) {
		return errors.New(credentialsNeedServer)
	}
	return fmt.Errorf("%s: %w", doing, err)
}

func parseNotSince(value string) (time.Time, error) {
	for _, layout := range []string{time.DateOnly, time.RFC3339} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("--not-since is a date such as 2026-12-01 or an RFC 3339 time, not %q", value)
}

// chosenCredentials is what the flags select, oldest first, and whether any
// flag narrowed it. --except alone does not: leaving some out is not choosing
// the rest.
func chosenCredentials(cmd *cobra.Command, ctx context.Context, client *api.Client, cfg *config.Config) (credentialList, bool, error) {
	var none credentialList
	many := func(name string) []string { v, _ := cmd.Flags().GetStringSlice(name); return v }
	// Only a flag given here narrows the choice: a saved default organization
	// must not quietly shrink "everything".
	given := func(name string) string {
		if f := cmd.Flags().Lookup(name); f == nil || !f.Changed {
			return ""
		}
		v, _ := cmd.Flags().GetString(name)
		return strings.TrimSpace(v)
	}
	for _, name := range []string{"org", "team", "project", "app", "not-since"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Changed && given(name) == "" {
			return none, false, fmt.Errorf("--%s is empty", name)
		}
	}
	for _, name := range []string{"cluster", "environment", "type", "service", "credential", "except"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Changed && strings.TrimSpace(strings.Join(many(name), "")) == "" {
			return none, false, fmt.Errorf("--%s is empty", name)
		}
	}
	var before time.Time
	if v := given("not-since"); v != "" {
		var err error
		if before, err = parseNotSince(v); err != nil {
			return none, false, err
		}
	}
	server, err := ownerSelection(cmd, ctx, client, cfg, given)
	if err != nil {
		return none, false, err
	}
	list, err := fetchCredentials(ctx, client, server)
	if err != nil {
		return none, false, err
	}
	in := func(have string, wanted []string) bool {
		for _, w := range wanted {
			if strings.TrimSpace(w) == have {
				return true
			}
		}
		return len(wanted) == 0
	}
	app, environments := given("app"), many("environment")
	known := map[string]bool{}
	kept := []credential{}
	for _, c := range list.Credentials {
		known[c.ID] = true
		reads := app == "" && len(environments) == 0
		for _, r := range c.Readers {
			reads = reads || (app == "" || r.AppSlug == app) && in(r.EnvironmentName, environments)
		}
		except := many("except")
		if !reads || !in(c.ClusterSlug, many("cluster")) || !in(c.Kind, many("type")) ||
			!in(c.ServiceKind, many("service")) || !in(c.ID, many("credential")) ||
			!before.IsZero() && !c.IssuedAt.Before(before) || len(except) > 0 && in(c.ID, except) {
			continue
		}
		kept = append(kept, c)
	}
	// A mistyped id to leave out would otherwise be rotated without a word.
	for _, name := range []string{"credential", "except"} {
		for _, id := range many(name) {
			if !known[strings.TrimSpace(id)] {
				return none, false, fmt.Errorf("--%s %s is not among these credentials; see `astro credentials list`", name, id)
			}
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].IssuedAt.Before(kept[j].IssuedAt) })
	list.Credentials = kept
	narrowed := server != nil || app != "" || !before.IsZero()
	for _, name := range []string{"cluster", "environment", "type", "service", "credential"} {
		narrowed = narrowed || len(many(name)) > 0
	}
	return list, narrowed, nil
}

// ownerSelection is the part the server narrows: organization, team and project.
func ownerSelection(cmd *cobra.Command, ctx context.Context, client *api.Client, cfg *config.Config, given func(string) string) (map[string]interface{}, error) {
	org, team, project := given("org"), given("team"), given("project")
	if org == "" && team == "" && project == "" {
		return nil, nil
	}
	out := map[string]interface{}{}
	// A team or project slug means nothing without its organization.
	if org != "" || team != "" && !isGUID(team) || project != "" && !isGUID(project) {
		ref, err := resolveOrg(cmd, ctx, client, cfg)
		if err != nil {
			return nil, err
		}
		out["organizationIds"] = []string{ref.ID}
	}
	if team != "" {
		id := team
		if !isGUID(team) {
			var err error
			if id, err = resolveBrainTeamID(ctx, client, team); err != nil {
				return nil, err
			}
		}
		out["teamIds"] = []string{id}
	}
	if project != "" {
		id := project
		if !isGUID(project) {
			ref, err := resolveProjectSelector(ctx, client, project)
			if err != nil {
				return nil, err
			}
			id = ref.ID
		}
		out["projectIds"] = []string{id}
	}
	return out, nil
}

func isGUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func (c credential) usedBy() []string {
	names := make([]string, 0, len(c.Readers))
	for _, r := range c.Readers {
		names = append(names, r.AppSlug+"/"+r.EnvironmentName)
	}
	return names
}

func (c credential) replaced() string {
	if c.RotatedAt != nil {
		return c.RotatedAt.UTC().Format("2006-01-02 15:04")
	}
	return "never (made " + c.IssuedAt.UTC().Format(time.DateOnly) + ")"
}

func printCredentials(out io.Writer, rows []credential) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CREDENTIAL\tCLUSTER\tUSED BY\tREPLACED (UTC)\tROTATION\tID")
	for _, c := range rows {
		rotation, used := "yes", strings.Join(c.usedBy(), ", ")
		if !c.CanRotate {
			rotation = c.Refusal
		}
		if used == "" {
			used = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", c.Label, c.ClusterSlug, used, c.replaced(), rotation, c.ID)
	}
	return w.Flush()
}

func runCredentialsList(cmd *cobra.Command, ctx context.Context, client *api.Client, cfg *config.Config, _ []string) error {
	list, narrowed, err := chosenCredentials(cmd, ctx, client, cfg)
	if err != nil {
		return err
	}
	if boolFlag(cmd, "json") {
		// The fingerprint names the server's answer, not what is left of it here.
		return renderJSON(cmd, map[string]any{"credentials": list.Credentials, "manual": list.Manual})
	}
	out := cmd.OutOrStdout()
	if len(list.Credentials) == 0 {
		fmt.Fprintln(out, "No credentials.")
	} else if err := printCredentials(out, list.Credentials); err != nil {
		return err
	}
	if !narrowed && len(list.Manual) > 0 {
		fmt.Fprintln(out, "\nA person has to replace:")
		for _, m := range list.Manual {
			fmt.Fprintf(out, "  %d %s: %s\n", m.Count, m.What, m.Needs)
		}
	}
	return nil
}

func runCredentialsRotate(cmd *cobra.Command, ctx context.Context, client *api.Client, cfg *config.Config, _ []string) error {
	yes, everything := boolFlag(cmd, "yes"), boolFlag(cmd, "everything")
	plan, _ := cmd.Flags().GetString("plan")
	if plan != "" && !yes {
		return errors.New("--plan goes with --yes")
	}
	chosen, narrowed, err := chosenCredentials(cmd, ctx, client, cfg)
	if err != nil {
		return err
	}
	if narrowed == everything {
		if everything {
			return errors.New("ask for --everything or for a selection, not both")
		}
		return errors.New("nothing is selected; narrow it with a flag, or ask for --everything")
	}
	except, _ := cmd.Flags().GetStringSlice("except")
	selection := map[string]interface{}{}
	if everything {
		if len(except) > 0 {
			selection["exceptIds"] = except
		}
	} else {
		ids := make([]string, 0, len(chosen.Credentials))
		for _, c := range chosen.Credentials {
			ids = append(ids, c.ID)
		}
		if len(ids) == 0 {
			return errors.New("no credential matches")
		}
		selection["credentialIds"] = ids
	}
	// Asked again by id: the fingerprint has to name exactly this choice.
	preview, err := fetchCredentials(ctx, client, selection)
	if err != nil {
		return err
	}
	if !yes {
		return printCredentialPlan(cmd, preview)
	}
	if plan != "" && plan != preview.Fingerprint {
		return errors.New("this is no longer what was shown; run it without --yes to see what it would do now")
	}
	if !boolFlag(cmd, "json") {
		if err := printCredentialPlan(cmd, preview); err != nil {
			return err
		}
	}
	rotation, err := mutateCredentialRotation(ctx, client, "startCredentialRotation", "input", "AstroliftStartCredentialRotationInput!",
		map[string]interface{}{"selection": selection, "everything": everything, "fingerprint": preview.Fingerprint})
	if err != nil {
		return err
	}
	return finishCredentialRotation(cmd, ctx, client, rotation)
}

func printCredentialPlan(cmd *cobra.Command, preview credentialList) error {
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, map[string]any{"plan": preview.Fingerprint, "credentials": preview.Credentials})
	}
	out := cmd.OutOrStdout()
	var rotating, skipped []credential
	apps := map[string]bool{}
	for _, c := range preview.Credentials {
		if !c.CanRotate {
			skipped = append(skipped, c)
			continue
		}
		rotating = append(rotating, c)
		if c.Interrupts {
			for _, name := range c.usedBy() {
				apps[name] = true
			}
		}
	}
	if len(rotating) == 0 {
		return errors.New("nothing that was selected can be rotated here")
	}
	fmt.Fprintf(out, "To rotate (%d):\n", len(rotating))
	for _, c := range rotating {
		fmt.Fprintf(out, "  %s  %s\n", c.Label, c.ID)
	}
	if len(apps) > 0 {
		names := make([]string, 0, len(apps))
		for name := range apps {
			names = append(names, name)
		}
		sort.Strings(names)
		fmt.Fprintf(out, "Interrupted while their database is rotated (%d): %s\n", len(names), strings.Join(names, ", "))
	}
	if len(skipped) > 0 {
		fmt.Fprintf(out, "Left as they are, because they cannot be rotated here (%d):\n", len(skipped))
		for _, c := range skipped {
			fmt.Fprintf(out, "  %s: %s\n", c.Label, c.Refusal)
		}
	}
	if !boolFlag(cmd, "yes") {
		fmt.Fprintf(out, "\nNothing has been rotated. To do exactly this, run it again with:\n  --yes --plan %s\n", preview.Fingerprint)
	}
	return nil
}

func mutateCredentialRotation(ctx context.Context, client *api.Client, field, argument, argumentType string, value interface{}) (credentialRotation, error) {
	query := fmt.Sprintf(`mutation CredentialRotation($value: %s) {
  result: %s(%s: $value) { ok errors { code message field } data { %s } }
}`, argumentType, field, argument, credentialRotationFields)
	var resp struct {
		Result struct {
			Ok     bool                `json:"ok"`
			Errors []mutationError     `json:"errors"`
			Data   *credentialRotation `json:"data"`
		} `json:"result"`
	}
	if err := client.GraphQL(ctx, query, map[string]interface{}{"value": value}, &resp); err != nil {
		return credentialRotation{}, credentialsError("changing the rotation", err)
	}
	if !resp.Result.Ok || resp.Result.Data == nil {
		return credentialRotation{}, errors.New(firstDeployError(resp.Result.Errors))
	}
	return *resp.Result.Data, nil
}

func changeCredentialRotation(cmd *cobra.Command, ctx context.Context, client *api.Client, field, id string) error {
	rotation, err := mutateCredentialRotation(ctx, client, field, "id", "GUID!", id)
	if err != nil {
		return err
	}
	return finishCredentialRotation(cmd, ctx, client, rotation)
}

func fetchCredentialRotation(ctx context.Context, client *api.Client, id string) (credentialRotation, error) {
	if id == "" {
		var resp struct {
			Rotations []credentialRotation `json:"astroliftCredentialRotations"`
		}
		if err := client.GraphQL(ctx, `query CredentialRotations { astroliftCredentialRotations { `+credentialRotationFields+` } }`, nil, &resp); err != nil {
			return credentialRotation{}, credentialsError("reading rotations", err)
		}
		if len(resp.Rotations) == 0 {
			return credentialRotation{}, errors.New("nothing has been rotated yet")
		}
		return resp.Rotations[0], nil
	}
	var resp struct {
		Rotation *credentialRotation `json:"astroliftCredentialRotation"`
	}
	if err := client.GraphQL(ctx, `query CredentialRotation($id: GUID!) { astroliftCredentialRotation(id: $id) { `+credentialRotationFields+` } }`, map[string]interface{}{"id": id}, &resp); err != nil {
		return credentialRotation{}, credentialsError("reading the rotation", err)
	}
	if resp.Rotation == nil {
		return credentialRotation{}, fmt.Errorf("there is no rotation %s", id)
	}
	return *resp.Rotation, nil
}

func runCredentialsStatus(cmd *cobra.Command, ctx context.Context, client *api.Client, _ *config.Config, args []string) error {
	id := ""
	if len(args) > 0 {
		id = args[0]
	}
	rotation, err := fetchCredentialRotation(ctx, client, id)
	if err != nil {
		return err
	}
	return finishCredentialRotation(cmd, ctx, client, rotation)
}

func (r credentialRotation) open() bool { return r.State == "running" || r.State == "stopping" }

// finishCredentialRotation follows the rotation when asked to, then prints it.
// One that failed is an error, and so is one that stopped early while waiting.
func finishCredentialRotation(cmd *cobra.Command, ctx context.Context, client *api.Client, rotation credentialRotation) error {
	wait := boolFlag(cmd, "wait")
	seen := map[string]string{}
	for {
		if wait && !boolFlag(cmd, "json") {
			for _, item := range rotation.Items {
				if item.Status != "pending" && seen[item.CredentialID] != item.Status {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s: %s\n", item.Status, item.Label)
					seen[item.CredentialID] = item.Status
				}
			}
		}
		if !wait || !rotation.open() {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("stopped waiting; the rotation goes on. See: astro credentials status %s", rotation.ID)
		case <-time.After(credentialPollEvery):
		}
		next, err := fetchCredentialRotation(ctx, client, rotation.ID)
		if err != nil {
			return fmt.Errorf("%w. The rotation goes on; see: astro credentials status %s", err, rotation.ID)
		}
		rotation = next
	}
	done := 0
	for _, item := range rotation.Items {
		if item.Status == "succeeded" {
			done++
		}
	}
	if boolFlag(cmd, "json") {
		if err := renderJSON(cmd, rotation); err != nil {
			return err
		}
	} else {
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Rotation %s: %s, %d of %d rotated\n", rotation.ID, rotation.State, done, len(rotation.Items))
		for _, item := range rotation.Items {
			line := fmt.Sprintf("  %-9s  %s", item.Status, item.Label)
			if item.Error != "" {
				line += ": " + item.Error
			}
			fmt.Fprintln(out, line)
		}
	}
	if rotation.State == "failed" || wait && rotation.State == "stopped" {
		return fmt.Errorf("the rotation %s with %d of %d rotated; go on with: astro credentials resume %s", map[string]string{"failed": "failed", "stopped": "was stopped"}[rotation.State], done, len(rotation.Items), rotation.ID)
	}
	return nil
}

func init() {
	addCredentialFilters(credentialsListCmd)
	addCredentialFilters(credentialsRotateCmd)
	credentialsRotateCmd.Flags().Bool("everything", false, "Rotate everything that can be rotated")
	credentialsRotateCmd.Flags().Bool("yes", false, "Rotate; without it, only show what would happen")
	credentialsRotateCmd.Flags().String("plan", "", "With --yes: refuse unless it is still what was shown")
	for _, c := range []*cobra.Command{credentialsRotateCmd, credentialsStatusCmd, credentialsResumeCmd, credentialsStopCmd} {
		c.Flags().Bool("wait", false, "Wait until the rotation ends")
	}
	credentialsCmd.AddCommand(credentialsListCmd, credentialsRotateCmd, credentialsStatusCmd, credentialsStopCmd, credentialsResumeCmd)
	rootCmd.AddCommand(credentialsCmd)
}
