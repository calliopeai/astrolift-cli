package cmd

import (
	"context"
	"fmt"
	"regexp"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

type serviceAccount struct {
	Username string `json:"username"`
	Profile  string `json:"profile"`
	Active   bool   `json:"active"`
	Revoked  bool   `json:"revoked"`
}

var serviceName = regexp.MustCompile("^svc-[a-z0-9]+(-[a-z0-9]+)*$")

func init() {
	group := &cobra.Command{Use: "service-account", Short: "Manage noninteractive organization identities"}
	for _, action := range []string{"list", "show", "create", "revoke"} {
		sub := &cobra.Command{Use: action + " NAME", Args: cobra.ExactArgs(1), Short: action + " managed service accounts"}
		if action == "list" {
			sub.Use = action
			sub.Args = cobra.NoArgs
		}
		if action == "create" {
			sub.Flags().String("profile", "none", "Permission profile (none or factory-launcher)")
		}
		if action == "revoke" {
			sub.Flags().Bool("yes", false, "Confirm permanent revocation including tokens and leases")
		}
		sub.RunE = func(cmd *cobra.Command, args []string) error {
			var name string
			if len(args) > 0 {
				name = args[0]
				if len(name) > 48 || !serviceName.MatchString(name) {
					return fmt.Errorf("expected svc- followed by lowercase letters, digits and single hyphens (48 characters maximum)")
				}
			}
			if action == "revoke" && !boolFlag(cmd, "yes") {
				return fmt.Errorf("revocation is permanent, confirm with --yes")
			}
			profile, _ := cmd.Flags().GetString("profile")
			if action == "create" && profile != "none" && profile != "factory-launcher" {
				return fmt.Errorf("unknown profile %q", profile)
			}
			return withRoleClient(cmd, func(ctx context.Context, client *api.Client, org orgRef) error {
				return runServiceAccount(cmd, ctx, client, org, action, name, profile)
			})
		}
		group.AddCommand(sub)
	}
	group.AddCommand(factoryReviewCommand())
	rootCmd.AddCommand(group)
}

func runServiceAccount(cmd *cobra.Command, ctx context.Context, client *api.Client, org orgRef, action, name, profile string) error {
	vars := map[string]interface{}{"org": org.ID}
	if name != "" {
		vars["name"] = name
	}
	var resp struct {
		Accounts []serviceAccount `json:"astroliftServiceAccounts"`
		Result   struct {
			OK     bool            `json:"ok"`
			Errors []mutationError `json:"errors"`
			Data   *serviceAccount `json:"data"`
		} `json:"result"`
	}
	const fields = "username profile active revoked"
	const result = "{ok errors{code message field} data{" + fields + "}}"
	query := "query($org:ID!,$name:String){astroliftServiceAccounts(orgId:$org,username:$name){" + fields + "}}"
	switch action {
	case "create":
		vars["profile"] = profile
		query = "mutation($org:ID!,$name:String!,$profile:String!){result:createServiceAccount(orgId:$org,username:$name,profile:$profile)" + result + "}"
	case "revoke":
		query = "mutation($org:ID!,$name:String!){result:revokeServiceAccount(orgId:$org,username:$name)" + result + "}"
	}
	if err := client.GraphQL(ctx, query, vars, &resp); err != nil {
		return err
	}
	rows := resp.Accounts
	if action == "create" || action == "revoke" {
		if !resp.Result.OK || resp.Result.Data == nil {
			return fmt.Errorf("%s service account: %s", action, firstDeployError(resp.Result.Errors))
		}
		rows = []serviceAccount{*resp.Result.Data}
	}
	if action != "list" && (len(rows) != 1 || rows[0].Username != name) {
		return fmt.Errorf("managed account %q not found in %s", name, org.Slug)
	}
	if len(rows) > 200 {
		return fmt.Errorf("more than 200 accounts, use show NAME")
	}
	if boolFlag(cmd, "json") {
		if action == "list" {
			return renderJSON(cmd, rows)
		}
		return renderJSON(cmd, rows[0])
	}
	for _, row := range rows {
		cmd.Printf("%s\t%s\t%s\tactive=%t\trevoked=%t\n", org.Slug, row.Username, row.Profile, row.Active, row.Revoked)
	}
	return nil
}
