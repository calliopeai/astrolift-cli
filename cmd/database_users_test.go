package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/spf13/cobra"
)

func databaseUsersTestCmd() (*cobra.Command, *strings.Builder) {
	cmd := &cobra.Command{}
	cmd.Flags().Bool("json", false, "")
	cmd.Flags().String("access", "read", "")
	cmd.Flags().Bool("yes", false, "")
	out := &strings.Builder{}
	cmd.SetOut(out)
	return cmd, out
}

func databaseUserRow(access string) map[string]interface{} {
	return map[string]interface{}{"name": "reports", "role": "al_reports", "access": access}
}

func databaseUserPasswordRow(access string) map[string]interface{} {
	return map[string]interface{}{"user": databaseUserRow(access), "password": "s3cr3t-once"}
}

func TestDatabaseUsersListPrintsEachUser(t *testing.T) {
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		if req.Variables["id"] != testServiceID {
			t.Errorf("id = %v", req.Variables["id"])
		}
		return map[string]interface{}{"managedDatabaseUsers": map[string]interface{}{"available": true, "reason": "", "users": []interface{}{databaseUserRow("read")}}}
	})
	defer srv.Close()

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseUsersList(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID}); err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(out.String(), "reports") || !strings.Contains(out.String(), "al_reports") {
		t.Errorf("output = %q", out.String())
	}
}

func TestDatabaseUsersCreateSendsNameAndAccess(t *testing.T) {
	var input map[string]interface{}
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		if !strings.Contains(req.Query, "createManagedDatabaseUser(") {
			t.Errorf("query = %s", req.Query)
		}
		input = req.Variables["input"].(map[string]interface{})
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": databaseUserPasswordRow("write")}}
	})
	defer srv.Close()

	cmd, out := databaseUsersTestCmd()
	_ = cmd.Flags().Set("access", "write")
	if err := runDatabaseUsersCreate(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID, "reports"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if input["managedServiceId"] != testServiceID || input["name"] != "reports" || input["access"] != "write" {
		t.Errorf("input = %v", input)
	}
	if !strings.Contains(out.String(), "Created reports with write access.") || !strings.Contains(out.String(), "Password: s3cr3t-once") {
		t.Errorf("output = %q", out.String())
	}
}

func TestDatabaseUsersCreateReportsTheServersRefusal(t *testing.T) {
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		return map[string]interface{}{"result": map[string]interface{}{"ok": false, "data": nil, "errors": []interface{}{
			map[string]interface{}{"code": "PERMISSION_DENIED", "message": "giving a database user write access needs secret.approve", "field": "access"},
		}}}
	})
	defer srv.Close()

	cmd, _ := databaseUsersTestCmd()
	_ = cmd.Flags().Set("access", "write")
	err := runDatabaseUsersCreate(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID, "reports"})
	if err == nil || !strings.Contains(err.Error(), "secret.approve") {
		t.Fatalf("expected the refusal, got %v", err)
	}
}

func TestDatabaseUsersRefuseAnUnknownAccessBeforeCalling(t *testing.T) {
	cmd, _ := databaseUsersTestCmd()
	client := api.NewClient("http://127.0.0.1:1", "tok", false)
	_ = cmd.Flags().Set("access", "admin")
	if err := runDatabaseUsersCreate(cmd, context.Background(), client, []string{testServiceID, "reports"}); err == nil || !strings.Contains(err.Error(), "read or write") {
		t.Fatalf("create: %v", err)
	}
	if err := runDatabaseUsersSetAccess(cmd, context.Background(), client, []string{testServiceID, "reports", "owner"}); err == nil || !strings.Contains(err.Error(), "read or write") {
		t.Fatalf("set-access: %v", err)
	}
}

func TestDatabaseUsersSetAccessSendsTheNewAccess(t *testing.T) {
	var input map[string]interface{}
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		input = req.Variables["input"].(map[string]interface{})
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": databaseUserRow("write")}}
	})
	defer srv.Close()

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseUsersSetAccess(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID, "reports", "write"}); err != nil {
		t.Fatalf("set-access: %v", err)
	}
	if input["access"] != "write" || !strings.Contains(out.String(), "reports now has write access.") {
		t.Errorf("input = %v, output = %q", input, out.String())
	}
}

func TestDatabaseUsersDropNeedsYes(t *testing.T) {
	calls := 0
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		calls++
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": databaseUserRow("read")}}
	})
	defer srv.Close()
	client := api.NewClient(srv.URL, "tok", false)

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseUsersDrop(cmd, context.Background(), client, []string{testServiceID, "reports"}); err == nil || calls != 0 {
		t.Fatalf("expected a refusal without --yes and no call; err = %v, calls = %d", err, calls)
	}
	_ = cmd.Flags().Set("yes", "true")
	if err := runDatabaseUsersDrop(cmd, context.Background(), client, []string{testServiceID, "reports"}); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if calls != 1 || !strings.Contains(out.String(), "Dropped reports.") {
		t.Errorf("calls = %d, output = %q", calls, out.String())
	}
}

func TestDatabaseUsersListSaysWhyAServiceCannotHaveUsers(t *testing.T) {
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		return map[string]interface{}{"managedDatabaseUsers": map[string]interface{}{"available": false, "reason": "turn on http_endpoint in its settings", "users": []interface{}{}}}
	})
	defer srv.Close()

	cmd, _ := databaseUsersTestCmd()
	err := runDatabaseUsersList(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID})
	if err == nil || !strings.Contains(err.Error(), "turn on http_endpoint") {
		t.Fatalf("expected the reason, got %v", err)
	}
}

func TestDatabaseUsersRotatePrintsTheNewPasswordOnce(t *testing.T) {
	var query string
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		query = req.Query
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": databaseUserPasswordRow("read")}}
	})
	defer srv.Close()

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseUsersRotate(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID, "reports"}); err != nil {
		t.Fatalf("rotate-password: %v", err)
	}
	if !strings.Contains(query, "rotateManagedDatabaseUserPassword(") {
		t.Errorf("query = %s", query)
	}
	if strings.Count(out.String(), "s3cr3t-once") != 1 || !strings.Contains(out.String(), "show-password reads it back") {
		t.Errorf("output = %q", out.String())
	}
}

func TestDatabaseOwnerLoginSendsTheChoiceAndRefusesAnythingElse(t *testing.T) {
	var input map[string]interface{}
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		input = req.Variables["input"].(map[string]interface{})
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": input["allowed"]}}
	})
	defer srv.Close()
	client := api.NewClient(srv.URL, "tok", false)

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseOwnerLogin(cmd, context.Background(), client, []string{"maybe", testServiceID}); err == nil || input != nil {
		t.Fatalf("expected a refusal before any call; err = %v", err)
	}
	if err := runDatabaseOwnerLogin(cmd, context.Background(), client, []string{"allow", testServiceID}); err != nil {
		t.Fatalf("allow: %v", err)
	}
	if input["allowed"] != true || input["managedServiceId"] != testServiceID || !strings.Contains(out.String(), "may be handed") {
		t.Errorf("input = %v, output = %q", input, out.String())
	}
	if err := runDatabaseOwnerLogin(cmd, context.Background(), client, []string{"stop", testServiceID}); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if input["allowed"] != false || !strings.Contains(out.String(), "are not handed") {
		t.Errorf("input = %v, output = %q", input, out.String())
	}
}

func TestDatabaseUsersShowPasswordReadsTheStoredOne(t *testing.T) {
	var query string
	srv := gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		query = req.Query
		return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": databaseUserPasswordRow("read")}}
	})
	defer srv.Close()

	cmd, out := databaseUsersTestCmd()
	if err := runDatabaseUsersShowPassword(cmd, context.Background(), api.NewClient(srv.URL, "tok", false), []string{testServiceID, "reports"}); err != nil {
		t.Fatalf("show-password: %v", err)
	}
	if !strings.Contains(query, "revealManagedDatabaseUserPassword(") || !strings.Contains(out.String(), "Password: s3cr3t-once") {
		t.Errorf("query = %s, output = %q", query, out.String())
	}
}
