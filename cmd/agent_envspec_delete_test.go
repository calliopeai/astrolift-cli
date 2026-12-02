package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

func envSpecDeleteCmd() (*cobra.Command, *strings.Builder) {
	cmd := &cobra.Command{}
	out := &strings.Builder{}
	cmd.SetOut(out)
	return cmd, out
}

func TestEnvSpecDeleteLeavesSecretValuesUnlessAsked(t *testing.T) {
	var queries []string
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		queries = append(queries, req.Query)
		return map[string]interface{}{"deleteAgentEnvironmentSpec": map[string]interface{}{"ok": true, "errors": []interface{}{}}}
	})
	defer srv.Close()
	client := api.NewClient(srv.URL, "tok", false)

	cmd, out := envSpecDeleteCmd()
	if err := deleteEnvSpec(cmd, context.Background(), client, "run-1", false); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if strings.Contains(queries[0], "deleteSecretValues") {
		t.Errorf("a plain delete must not send the argument an older platform lacks: %s", queries[0])
	}
	if err := deleteEnvSpec(cmd, context.Background(), client, "run-1", true); err != nil {
		t.Fatalf("delete --with-secrets: %v", err)
	}
	if !strings.Contains(queries[1], "deleteSecretValues: true") {
		t.Errorf("query = %s", queries[1])
	}
	if !strings.Contains(out.String(), "Deleted env-spec run-1\n") || !strings.Contains(out.String(), "and the secret values only it referenced") {
		t.Errorf("output = %q", out.String())
	}
}

func TestEnvSpecDeleteWithSecretsReportsThePlatformsRefusal(t *testing.T) {
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		return map[string]interface{}{"deleteAgentEnvironmentSpec": map[string]interface{}{"ok": false, "errors": []interface{}{
			map[string]interface{}{"message": "deleting an environment's secret values needs secret.write"},
		}}}
	})
	defer srv.Close()

	cmd, _ := envSpecDeleteCmd()
	err := deleteEnvSpec(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), "run-1", true)
	if err == nil || !strings.Contains(err.Error(), "secret.write") {
		t.Fatalf("expected the refusal, got %v", err)
	}
}
