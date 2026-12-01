package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

// Database users on a managed database (astrolift-app#2838). The platform
// creates them with SQL as the database's owner. A user's password is generated
// by the platform and kept in its secret store; reading it back is audited.

type databaseUser struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Access string `json:"access"`
}

// databaseUserPassword is a user with its password.
type databaseUserPassword struct {
	User     databaseUser `json:"user"`
	Password string       `json:"password"`
}

const databaseUserFields = `name role access`

const databaseUsersQuery = `query DatabaseUsers($id: GUID!) {
  managedDatabaseUsers(managedServiceId: $id) { available reason users { ` + databaseUserFields + ` } }
}`

const databaseUsersNeedServer = "this server does not offer database users; it needs an Astrolift control plane with astrolift-app#2945"

var databaseCmd = &cobra.Command{
	Use:     "database",
	Aliases: []string{"db"},
	Short:   "Work with a managed database",
}

var databaseUsersCmd = &cobra.Command{
	Use:   "users",
	Short: "Create and manage a managed database's users",
	Long: `Lists, creates, changes and drops the users of a managed PostgreSQL
service. Astrolift does it with SQL as the database's owner. It generates each
user's password, prints it on create and on rotate-password, and keeps it in the
platform's secret store, where show-password reads it back.

Name the service by its GUID, from "astro app services list" or
"astro project resources list".`,
}

func databaseUsersRunE(run func(*cobra.Command, context.Context, *api.Client, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		client, _, _, err := loadActiveClient(cmd.Context(), boolFlag(cmd, "debug"))
		if err != nil {
			return err
		}
		return run(cmd, cmd.Context(), client, args)
	}
}

var databaseUsersListCmd = &cobra.Command{
	Use:   "list <service-GUID>",
	Short: "List the users Astrolift manages on a database",
	Args:  cobra.ExactArgs(1),
	RunE:  databaseUsersRunE(runDatabaseUsersList),
}

func runDatabaseUsersList(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	var resp struct {
		Result struct {
			Available bool           `json:"available"`
			Reason    string         `json:"reason"`
			Users     []databaseUser `json:"users"`
		} `json:"managedDatabaseUsers"`
	}
	if err := client.GraphQL(ctx, databaseUsersQuery, map[string]interface{}{"id": args[0]}, &resp); err != nil {
		if errors.Is(err, api.ErrSchemaMismatch) {
			return errors.New(databaseUsersNeedServer)
		}
		return fmt.Errorf("listing database users: %w", err)
	}
	if !resp.Result.Available {
		return fmt.Errorf("database users are not available for this service: %s", resp.Result.Reason)
	}
	users := resp.Result.Users
	if boolFlag(cmd, "json") {
		if users == nil {
			users = []databaseUser{}
		}
		return renderJSON(cmd, users)
	}
	if len(users) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No users. Create one with: astro database users create <service-GUID> <name>")
		return nil
	}
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tROLE\tACCESS")
	for _, user := range users {
		fmt.Fprintf(w, "%s\t%s\t%s\n", user.Name, user.Role, user.Access)
	}
	return w.Flush()
}

// mutateDatabaseUser sends one mutation and decodes its data into out.
func mutateDatabaseUser(ctx context.Context, client *api.Client, field, inputType, selection string, input map[string]interface{}, out interface{}) error {
	query := fmt.Sprintf(`mutation DatabaseUser($input: %s!) {
  result: %s(input: $input) { ok errors { code message field } data { %s } }
}`, inputType, field, selection)
	var resp struct {
		Result struct {
			Ok     bool            `json:"ok"`
			Errors []mutationError `json:"errors"`
			Data   json.RawMessage `json:"data"`
		} `json:"result"`
	}
	if err := client.GraphQL(ctx, query, map[string]interface{}{"input": input}, &resp); err != nil {
		if errors.Is(err, api.ErrSchemaMismatch) {
			return errors.New(databaseUsersNeedServer)
		}
		return err
	}
	if !resp.Result.Ok {
		return errors.New(firstDeployError(resp.Result.Errors))
	}
	return json.Unmarshal(resp.Result.Data, out)
}

const databaseUserPasswordFields = `user { ` + databaseUserFields + ` } password`

// printDatabaseUserPassword shows the password with the role it belongs to.
func printDatabaseUserPassword(cmd *cobra.Command, lead string, got databaseUserPassword) {
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, lead)
	fmt.Fprintf(out, "  Role:     %s\n", got.User.Role)
	fmt.Fprintf(out, "  Password: %s\n", got.Password)
	fmt.Fprintln(out, "Astrolift keeps the password in its secret store; show-password reads it back.")
}

func validDatabaseAccess(access string) error {
	if access != "read" && access != "write" {
		return fmt.Errorf("access is read or write, not %q", access)
	}
	return nil
}

var databaseUsersCreateCmd = &cobra.Command{
	Use:   "create <service-GUID> <name>",
	Short: "Create a user on a database and print its password",
	Long: `Creates a user that can read the database, or read and write it with
--access write. Giving write access needs the secret.approve permission.

The password is printed, and kept in the platform's secret store. With --json it
is in the output's "password" field.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseUsersCreate),
}

func runDatabaseUsersCreate(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	access, _ := cmd.Flags().GetString("access")
	if err := validDatabaseAccess(access); err != nil {
		return err
	}
	var got databaseUserPassword
	if err := mutateDatabaseUser(ctx, client, "createManagedDatabaseUser", "CreateManagedDatabaseUserInput", databaseUserPasswordFields,
		map[string]interface{}{"managedServiceId": args[0], "name": args[1], "access": access}, &got); err != nil {
		return fmt.Errorf("creating database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, got)
	}
	printDatabaseUserPassword(cmd, fmt.Sprintf("Created %s with %s access.", got.User.Name, got.User.Access), got)
	return nil
}

var databaseUsersSetAccessCmd = &cobra.Command{
	Use:   "set-access <service-GUID> <name> <read|write>",
	Short: "Change what a database user can do",
	Args:  cobra.ExactArgs(3),
	RunE:  databaseUsersRunE(runDatabaseUsersSetAccess),
}

func runDatabaseUsersSetAccess(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	if err := validDatabaseAccess(args[2]); err != nil {
		return err
	}
	var user databaseUser
	if err := mutateDatabaseUser(ctx, client, "setManagedDatabaseUserAccess", "SetManagedDatabaseUserAccessInput", databaseUserFields,
		map[string]interface{}{"managedServiceId": args[0], "name": args[1], "access": args[2]}, &user); err != nil {
		return fmt.Errorf("changing database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, user)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s now has %s access.\n", user.Name, user.Access)
	return nil
}

var databaseUsersRotateCmd = &cobra.Command{
	Use:   "rotate-password <service-GUID> <name>",
	Short: "Set a new password for a database user and print it",
	Long: `Sets a new password. The old one stops working at once, so anything
logged in with it has to be given the new one. Reissuing the password of a user
with write access needs the secret.approve permission.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseUsersRotate),
}

func runDatabaseUsersRotate(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	var got databaseUserPassword
	if err := mutateDatabaseUser(ctx, client, "rotateManagedDatabaseUserPassword", "ManagedDatabaseUserInput", databaseUserPasswordFields,
		map[string]interface{}{"managedServiceId": args[0], "name": args[1]}, &got); err != nil {
		return fmt.Errorf("rotating the password of %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, got)
	}
	printDatabaseUserPassword(cmd, fmt.Sprintf("New password for %s.", got.User.Name), got)
	return nil
}

var databaseUsersShowPasswordCmd = &cobra.Command{
	Use:   "show-password <service-GUID> <name>",
	Short: "Print a database user's stored password",
	Long: `Reads the user's password back from the platform's secret store. The read
is recorded in the audit log. The password of a user with write access needs the
secret.approve permission.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseUsersShowPassword),
}

func runDatabaseUsersShowPassword(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	var got databaseUserPassword
	if err := mutateDatabaseUser(ctx, client, "revealManagedDatabaseUserPassword", "ManagedDatabaseUserInput", databaseUserPasswordFields,
		map[string]interface{}{"managedServiceId": args[0], "name": args[1]}, &got); err != nil {
		return fmt.Errorf("reading the password of %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, got)
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "  Role:     %s\n", got.User.Role)
	fmt.Fprintf(out, "  Password: %s\n", got.Password)
	return nil
}

var databaseUsersDropCmd = &cobra.Command{
	Use:   "drop <service-GUID> <name>",
	Short: "Drop a database user",
	Long: `Drops the user. Tables and other objects it owned go to the database's
owner; no data is dropped with it. Anything logged in as the user is refused
from then on, so this asks for --yes.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseUsersDrop),
}

func runDatabaseUsersDrop(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	if yes, _ := cmd.Flags().GetBool("yes"); !yes {
		return fmt.Errorf("dropping %s ends every login as it; pass --yes to go ahead", args[1])
	}
	var user databaseUser
	if err := mutateDatabaseUser(ctx, client, "dropManagedDatabaseUser", "ManagedDatabaseUserInput", databaseUserFields,
		map[string]interface{}{"managedServiceId": args[0], "name": args[1]}, &user); err != nil {
		return fmt.Errorf("dropping database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, user)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Dropped %s.\n", user.Name)
	return nil
}

var databaseOwnerLoginCmd = &cobra.Command{
	Use:   "owner-login <allow|stop> <service-GUID>",
	Short: "Allow or stop handing a database's owner login to agent runs",
	Long: `With "allow", an agent run that asks for it can be handed the database
owner's own login, but only while the database has no managed users. That login
can do anything to the database, does not expire and cannot be taken back from
a run. "stop" turns it off again. Both need the secret.approve permission.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseOwnerLogin),
}

func runDatabaseOwnerLogin(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	if args[0] != "allow" && args[0] != "stop" {
		return fmt.Errorf("say allow or stop, not %q", args[0])
	}
	var allowed bool
	query := `mutation DatabaseOwnerLogin($input: SetManagedDatabaseOwnerAccessInput!) {
  result: setManagedDatabaseOwnerAccess(input: $input) { ok errors { code message field } data }
}`
	var resp struct {
		Result struct {
			Ok     bool            `json:"ok"`
			Errors []mutationError `json:"errors"`
			Data   *bool           `json:"data"`
		} `json:"result"`
	}
	input := map[string]interface{}{"managedServiceId": args[1], "allowed": args[0] == "allow"}
	if err := client.GraphQL(ctx, query, map[string]interface{}{"input": input}, &resp); err != nil {
		if errors.Is(err, api.ErrSchemaMismatch) {
			return errors.New("this server does not offer the owner login for agents; it needs an Astrolift control plane with astrolift-app#2949")
		}
		return fmt.Errorf("changing the owner login: %w", err)
	}
	if !resp.Result.Ok {
		return fmt.Errorf("changing the owner login: %s", firstDeployError(resp.Result.Errors))
	}
	if resp.Result.Data != nil {
		allowed = *resp.Result.Data
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, map[string]interface{}{"managedServiceId": args[1], "ownerLoginAllowed": allowed})
	}
	if allowed {
		fmt.Fprintln(cmd.OutOrStdout(), "Agent runs may be handed this database's owner login while it has no managed users.")
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), "Agent runs are not handed this database's owner login.")
	}
	return nil
}

func init() {
	databaseCmd.AddCommand(databaseOwnerLoginCmd)
	databaseUsersCreateCmd.Flags().String("access", "read", "What the user can do: read or write")
	databaseUsersDropCmd.Flags().BoolP("yes", "y", false, "Drop without asking")
	databaseUsersCmd.AddCommand(databaseUsersListCmd, databaseUsersCreateCmd, databaseUsersSetAccessCmd, databaseUsersRotateCmd, databaseUsersShowPasswordCmd, databaseUsersDropCmd)
	databaseCmd.AddCommand(databaseUsersCmd)
	rootCmd.AddCommand(databaseCmd)
}
