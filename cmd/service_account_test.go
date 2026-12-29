package cmd

import (
	"context"
	"strings"
	"testing"
)

func TestServiceAccountRequests(t *testing.T) {
	for _, action := range []string{"list", "show", "create", "revoke"} {
		t.Run(action, func(t *testing.T) {
			var writes []gqlRequest
			name := "svc-demo"
			if action == "list" {
				name = ""
			}
			client := roleServer(t, &writes, func(req gqlRequest) map[string]interface{} {
				row := map[string]interface{}{"username": "svc-demo", "profile": "none", "active": action != "revoke", "revoked": action == "revoke"}
				if action == "create" || action == "revoke" {
					if !strings.Contains(req.Query, action+"ServiceAccount(") {
						t.Errorf("wrong operation %s", req.Query)
					}
					return map[string]interface{}{"result": map[string]interface{}{"ok": true, "data": row}}
				}
				return map[string]interface{}{"astroliftServiceAccounts": []interface{}{row}}
			})
			cmd, out := appTestCmd()
			err := runServiceAccount(cmd, context.Background(), client, testOrg, action, name, "none")
			if err != nil || !strings.Contains(out.String(), "svc-demo") {
				t.Fatalf("%s %v", out.String(), err)
			}
			if len(writes) != 1 || writes[0].Variables["org"] != testOrg.ID || (name != "" && writes[0].Variables["name"] != name) {
				t.Fatalf("requests %v", writes)
			}
			if action == "create" && writes[0].Variables["profile"] != "none" {
				t.Fatal("profile missing")
			}
		})
	}
}

func TestServiceAccountRequiresConfirmation(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"service-account", "revoke"})
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.RunE(cmd, []string{"svc-test"}); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("expected refusal: %v", err)
	}
}
