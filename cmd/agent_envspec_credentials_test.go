package cmd

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"
)

func runCredentialUpsert(t *testing.T, operation string, flags map[string][]string) (map[string]interface{}, error) {
	t.Helper()
	fs := agentEnvSpecUpsertCmd.Flags()
	reset := func() {
		for _, name := range []string{"credential", "no-credentials"} {
			fs.Lookup(name).Changed = false
		}
		envSpecCredential, envSpecNoCredential, envSpecAgentType = nil, false, ""
	}
	reset()
	t.Cleanup(reset)
	envSpecAgentType = "claude"
	for name, values := range flags {
		for _, value := range values {
			if err := fs.Set(name, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	var captured gqlRequest
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		if strings.Contains(req.Query, "astroliftOrganizations") {
			return map[string]interface{}{"astroliftOrganizations": []map[string]string{{"id": "org-guid", "slug": "org", "name": "Org"}}}
		}
		if strings.Contains(req.Query, "query(") {
			if operation == "create" {
				return map[string]interface{}{"agentEnvironmentSpec": nil}
			}
			return map[string]interface{}{"agentEnvironmentSpec": map[string]interface{}{"slug": "dev"}}
		}
		captured = req
		return map[string]interface{}{operation + "AgentEnvironmentSpec": map[string]interface{}{"ok": true, "data": map[string]interface{}{"slug": "dev"}}}
	})
	defer srv.Close()
	appWireCredentials(t, srv.URL)
	originalContext := agentEnvSpecUpsertCmd.Context()
	agentEnvSpecUpsertCmd.SetContext(context.Background())
	agentEnvSpecUpsertCmd.SetOut(&bytes.Buffer{})
	t.Cleanup(func() {
		agentEnvSpecUpsertCmd.SetContext(originalContext)
		agentEnvSpecUpsertCmd.SetOut(nil)
	})
	err := runEnvSpecUpsert(agentEnvSpecUpsertCmd, []string{"dev"})
	if captured.Variables == nil {
		return nil, err
	}
	return captured.Variables["input"].(map[string]interface{}), err
}

func TestEnvSpecCredentialRequestsAreSentOnlyWhenAsked(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		t.Run(operation+"/omitted leaves the spec's requests alone", func(t *testing.T) {
			input, err := runCredentialUpsert(t, operation, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, sent := input["credentialRequests"]; sent {
				t.Fatalf("credentialRequests sent without a flag: %#v", input)
			}
		})
		t.Run(operation+"/declared with the scope's own colons kept", func(t *testing.T) {
			input, err := runCredentialUpsert(t, operation, map[string][]string{"credential": {
				"GITHUB_TOKEN=scm_installation_token:scm:acme/api:write",
				" DB_URL = db_role : db:orders:read ",
			}})
			if err != nil {
				t.Fatal(err)
			}
			want := []interface{}{
				map[string]interface{}{"kind": "scm_installation_token", "scope": "scm:acme/api:write", "env_var": "GITHUB_TOKEN"},
				map[string]interface{}{"kind": "db_role", "scope": "db:orders:read", "env_var": "DB_URL"},
			}
			if !reflect.DeepEqual(input["credentialRequests"], want) {
				t.Fatalf("credentialRequests = %#v", input["credentialRequests"])
			}
		})
		t.Run(operation+"/cleared", func(t *testing.T) {
			input, err := runCredentialUpsert(t, operation, map[string][]string{"no-credentials": {"true"}})
			if err != nil {
				t.Fatal(err)
			}
			sent, ok := input["credentialRequests"].([]interface{})
			if !ok || len(sent) != 0 {
				t.Fatalf("credentialRequests = %#v, want an empty list", input["credentialRequests"])
			}
		})
	}
}

func TestEnvSpecCredentialRequestsRefuseAMalformedFlagBeforeAnyWrite(t *testing.T) {
	for _, bad := range []string{"GITHUB_TOKEN", "GITHUB_TOKEN=scm_installation_token", "=kind:scope", "GITHUB_TOKEN=:scope", "GITHUB_TOKEN=kind:"} {
		input, err := runCredentialUpsert(t, "create", map[string][]string{"credential": {bad}})
		if err == nil || !strings.Contains(err.Error(), "ENV_VAR=kind:scope") || input != nil {
			t.Fatalf("%q: err = %v, wrote %#v", bad, err, input)
		}
	}
	input, err := runCredentialUpsert(t, "create", map[string][]string{
		"credential": {"A=kind:scope"}, "no-credentials": {"true"},
	})
	if err == nil || !strings.Contains(err.Error(), "cannot be used together") || input != nil {
		t.Fatalf("both flags: err = %v, wrote %#v", err, input)
	}
}
