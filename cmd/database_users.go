package cmd

import (
	"context"
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

// Database users on a managed database (astrolift-app#2838). The platform
// creates them as the database's owner. A user has no password: it is logged in
// as only with a login the cloud signs.

type databaseUser struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	Access   string `json:"access"`
	IAMLogin bool   `json:"iamLogin"`
}

const databaseUserFields = `name role access iamLogin`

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
service. Astrolift does it as the database's owner. A user it creates has no
password: it is logged in as only with a login the cloud signs.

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

// mutateDatabaseUser sends one of the three mutations and returns the user it
// answers with, which is nil for a drop.
func mutateDatabaseUser(ctx context.Context, client *api.Client, field, inputType, selection string, input map[string]interface{}) (*databaseUser, error) {
	query := fmt.Sprintf(`mutation DatabaseUser($input: %s!) {
  result: %s(input: $input) { ok errors { code message field } %s }
}`, inputType, field, selection)
	var resp struct {
		Result struct {
			Ok     bool            `json:"ok"`
			Errors []mutationError `json:"errors"`
			Data   *databaseUser   `json:"data"`
		} `json:"result"`
	}
	if err := client.GraphQL(ctx, query, map[string]interface{}{"input": input}, &resp); err != nil {
		if errors.Is(err, api.ErrSchemaMismatch) {
			return nil, errors.New(databaseUsersNeedServer)
		}
		return nil, err
	}
	if !resp.Result.Ok {
		return nil, errors.New(firstDeployError(resp.Result.Errors))
	}
	return resp.Result.Data, nil
}

func validDatabaseAccess(access string) error {
	if access != "read" && access != "write" {
		return fmt.Errorf("access is read or write, not %q", access)
	}
	return nil
}

var databaseUsersCreateCmd = &cobra.Command{
	Use:   "create <service-GUID> <name>",
	Short: "Create a user on a database",
	Long: `Creates a user that can read the database, or read and write it with
--access write. Giving write access needs the secret.approve permission.`,
	Args: cobra.ExactArgs(2),
	RunE: databaseUsersRunE(runDatabaseUsersCreate),
}

func runDatabaseUsersCreate(cmd *cobra.Command, ctx context.Context, client *api.Client, args []string) error {
	access, _ := cmd.Flags().GetString("access")
	if err := validDatabaseAccess(access); err != nil {
		return err
	}
	user, err := mutateDatabaseUser(ctx, client, "createManagedDatabaseUser", "CreateManagedDatabaseUserInput",
		"data { "+databaseUserFields+" }",
		map[string]interface{}{"managedServiceId": args[0], "name": args[1], "access": access})
	if err != nil {
		return fmt.Errorf("creating database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, user)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Created %s (role %s) with %s access.\n", user.Name, user.Role, user.Access)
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
	user, err := mutateDatabaseUser(ctx, client, "setManagedDatabaseUserAccess", "SetManagedDatabaseUserAccessInput",
		"data { "+databaseUserFields+" }",
		map[string]interface{}{"managedServiceId": args[0], "name": args[1], "access": args[2]})
	if err != nil {
		return fmt.Errorf("changing database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, user)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s now has %s access.\n", user.Name, user.Access)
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
	if _, err := mutateDatabaseUser(ctx, client, "dropManagedDatabaseUser", "DropManagedDatabaseUserInput", "",
		map[string]interface{}{"managedServiceId": args[0], "name": args[1]}); err != nil {
		return fmt.Errorf("dropping database user %s: %w", args[1], err)
	}
	if boolFlag(cmd, "json") {
		return renderJSON(cmd, map[string]interface{}{"dropped": args[1]})
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Dropped %s.\n", args[1])
	return nil
}

func init() {
	databaseUsersCreateCmd.Flags().String("access", "read", "What the user can do: read or write")
	databaseUsersDropCmd.Flags().BoolP("yes", "y", false, "Drop without asking")
	databaseUsersCmd.AddCommand(databaseUsersListCmd, databaseUsersCreateCmd, databaseUsersSetAccessCmd, databaseUsersDropCmd)
	databaseCmd.AddCommand(databaseUsersCmd)
	rootCmd.AddCommand(databaseCmd)
}
