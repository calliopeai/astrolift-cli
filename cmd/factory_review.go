package cmd

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var factorySpecSlug = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func factoryReviewURL(base, orgID, name, spec, workload, workflow string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" ||
		u.Fragment != "" || u.ForceQuery || (u.Path != "" && u.Path != "/") {
		return "", fmt.Errorf("expected a server origin without credentials, path, query or fragment")
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return "", fmt.Errorf("expected an HTTPS server origin or local development server")
	}
	if !guidPattern.MatchString(orgID) || !guidPattern.MatchString(workload) {
		return "", fmt.Errorf("organization and workload must be UUIDs")
	}
	if len(name) > 48 || !serviceName.MatchString(name) {
		return "", fmt.Errorf("invalid service account name")
	}
	if len(spec) > 150 || !factorySpecSlug.MatchString(spec) {
		return "", fmt.Errorf("expected an environment spec slug")
	}
	u.Path = "/app/cli/auth/factory/"
	query := url.Values{"org_guid": {orgID}, "principal": {name}, "spec": {spec}, "workload": {workload}}
	if workflow != "" {
		if !guidPattern.MatchString(workflow) {
			return "", fmt.Errorf("workflow must be a UUID")
		}
		query.Set("workflow", workflow)
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func factoryReviewCommand() *cobra.Command {
	var spec, workload, workflow string
	var launch bool
	c := &cobra.Command{
		Use:   "review-factory NAME --spec SLUG --workload UUID [--workflow UUID]",
		Short: "Prepare a browser review link for Factory service access",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(orgFlagValue(cmd)) == "" {
				return fmt.Errorf("choose the target organization explicitly with --org")
			}
			client, cfg, server, err := loadActiveClient(cmd.Context(), boolFlag(cmd, "debug"))
			if err != nil {
				return err
			}
			org, err := resolveOrg(cmd, cmd.Context(), client, cfg)
			if err != nil {
				return err
			}
			link, err := factoryReviewURL(server.APIURL, org.ID, args[0], spec, workload, workflow)
			if err != nil {
				return err
			}
			if boolFlag(cmd, "json") {
				return renderJSON(cmd, map[string]string{"organization": org.Slug, "url": link, "status": "browser_review_required"})
			}
			cmd.Printf("Review access in %s and verify the pinned image before approving. No access has been granted.\n%s\n", org.Slug, link)
			if launch {
				return openBrowser(link)
			}
			return nil
		},
	}
	c.Flags().StringVar(&spec, "spec", "", "Pinned environment spec slug")
	c.Flags().StringVar(&workload, "workload", "", "Launcher workload UUID")
	c.Flags().StringVar(&workflow, "workflow", "", "Configured workflow UUID for optional stage dispatch review")
	c.Flags().BoolVar(&launch, "open", false, "Open the link in a browser (ignored with --json)")
	return c
}
