package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/calliopeai/astrolift-cli/internal/api"
	"github.com/calliopeai/astrolift-cli/internal/config"
	"github.com/spf13/cobra"
)

func credentialRow(id, kind, service, cluster, app, issued string, can bool) map[string]interface{} {
	readers := []interface{}{}
	if app != "" {
		readers = append(readers, map[string]interface{}{"appSlug": app, "environmentName": "production"})
	}
	refusal := ""
	if !can {
		refusal = "no rotation for this kind of service yet"
	}
	return map[string]interface{}{
		"id": id, "kind": kind, "serviceKind": service, "label": service + " " + id, "clusterSlug": cluster,
		"issuedAt": issued, "rotatedAt": nil, "canRotate": can, "refusal": refusal,
		"interrupts": kind == "database_password", "readers": readers,
	}
}

func rotationRow(state string, statuses ...string) map[string]interface{} {
	items := []interface{}{}
	for i, s := range statuses {
		reason := ""
		if s == "failed" {
			reason = "it broke"
		}
		items = append(items, map[string]interface{}{"credentialId": string(rune('a' + i)), "label": "item " + string(rune('a'+i)), "status": s, "error": reason})
	}
	return map[string]interface{}{"id": "rot-1", "status": state, "items": items}
}

// credentialServer answers as the platform does: it honours the ids it is
// sent, and records what it was asked to start.
type credentialServer struct {
	*httptest.Server
	selections []interface{}
	started    map[string]interface{}
	polls      []map[string]interface{}
	refuse     string
}

func newCredentialServer(t *testing.T) *credentialServer {
	t.Helper()
	s := &credentialServer{}
	rows := []map[string]interface{}{
		credentialRow("new", "database_password", "postgres", "west", "orders", "2026-12-10T00:00:00Z", true),
		credentialRow("old", "database_password", "postgres", "west", "orders", "2026-08-01T00:00:00Z", true),
		credentialRow("east", "database_password", "mysql", "east", "billing", "2026-09-01T00:00:00Z", true),
		credentialRow("cache", "service_credential", "redis", "west", "orders", "2026-09-02T00:00:00Z", false),
		credentialRow("gate", "zentinelle_gateway", "", "west", "", "2026-09-03T00:00:00Z", true),
	}
	s.Server = gqlServerFunc(t, func(req gqlRequest) map[string]interface{} {
		switch {
		case strings.Contains(req.Query, "startCredentialRotation("):
			s.started = req.Variables["value"].(map[string]interface{})
			if s.refuse != "" {
				return map[string]interface{}{"result": map[string]interface{}{"ok": false, "data": nil, "errors": []interface{}{map[string]interface{}{"code": "CONFLICT", "message": s.refuse}}}}
			}
			return map[string]interface{}{"result": map[string]interface{}{"ok": true, "errors": []interface{}{}, "data": rotationRow("running", "running", "pending")}}
		case strings.Contains(req.Query, "astroliftCredentialRotation("):
			next := s.polls[0]
			if len(s.polls) > 1 {
				s.polls = s.polls[1:]
			}
			return map[string]interface{}{"astroliftCredentialRotation": next}
		case strings.Contains(req.Query, "astroliftCredentials("):
			selection := req.Variables["selection"]
			s.selections = append(s.selections, selection)
			only, name := map[string]bool{}, "all"
			if m, ok := selection.(map[string]interface{}); ok {
				if ids, ok := m["credentialIds"].([]interface{}); ok {
					name = "ids"
					for _, id := range ids {
						only[id.(string)] = true
						name += "-" + id.(string)
					}
				}
			}
			kept := []interface{}{}
			for _, r := range rows {
				if len(only) == 0 || only[r["id"].(string)] {
					kept = append(kept, r)
				}
			}
			return map[string]interface{}{"astroliftCredentials": map[string]interface{}{
				"credentials": kept, "fingerprint": "plan-" + name,
				"manual": []interface{}{map[string]interface{}{"count": 2, "what": "deploy tokens", "needs": "rotate each"}},
			}}
		}
		t.Errorf("unexpected query: %s", req.Query)
		return nil
	})
	t.Cleanup(s.Close)
	return s
}

// credentialsRunWith runs a command's function with args parsed as the real one parses them.
func credentialsRunWith(t *testing.T, s *credentialServer, run credentialsRun, args ...string) (string, error) {
	t.Helper()
	cmd := &cobra.Command{}
	addCredentialFilters(cmd)
	for _, name := range []string{"json", "yes", "everything", "wait", "no-prompt"} {
		cmd.Flags().Bool(name, false, "")
	}
	for _, name := range []string{"plan", "org", "team", "project", "app"} {
		cmd.Flags().String(name, "", "")
	}
	out := &strings.Builder{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	// A saved default organization must not narrow anything by itself.
	err := run(cmd, context.Background(), api.NewClient(s.URL, "tok", false), &config.Config{DefaultOrg: "acme"}, cmd.Flags().Args())
	return out.String(), err
}

func TestCredentialFlagsNarrowAndRepeatingWidens(t *testing.T) {
	for args, want := range map[string]string{
		"":                                         "old east cache gate new",
		"--cluster west":                           "old cache gate new",
		"--cluster west --cluster east":            "old east cache gate new",
		"--app orders":                             "old cache new",
		"--app orders --environment staging":       "",
		"--type zentinelle_gateway":                "gate",
		"--service redis,mysql":                    "east cache",
		"--not-since 2026-09-02":                   "old east",
		"--credential old --credential new":        "old new",
		"--cluster west --except old,cache":        "gate new",
		"--app orders --not-since 2026-08-01":      "",
		"--cluster east --type service_credential": "",
	} {
		s := newCredentialServer(t)
		var got credentialList
		_, err := credentialsRunWith(t, s, func(cmd *cobra.Command, ctx context.Context, client *api.Client, cfg *config.Config, _ []string) error {
			var err error
			got, _, err = chosenCredentials(cmd, ctx, client, cfg)
			return err
		}, strings.Fields(args)...)
		if err != nil {
			t.Fatalf("%q: %v", args, err)
		}
		ids := []string{}
		for _, c := range got.Credentials {
			ids = append(ids, c.ID)
		}
		if strings.Join(ids, " ") != want {
			t.Errorf("%q chose %v, want %s", args, ids, want)
		}
		if s.selections[0] != nil {
			t.Errorf("%q sent %v to the server", args, s.selections[0])
		}
	}
}

func TestCredentialsListSaysWhoUsesEachAndWhatAPersonMustReplace(t *testing.T) {
	out, err := credentialsRunWith(t, newCredentialServer(t), runCredentialsList)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"orders/production", "never (made 2026-08-01)", "no rotation for this kind", "2 deploy tokens: rotate each"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestRotateWithoutYesOnlyShowsThePlan(t *testing.T) {
	s := newCredentialServer(t)
	out, err := credentialsRunWith(t, s, runCredentialsRotate, "--app", "orders")
	if err != nil {
		t.Fatal(err)
	}
	if s.started != nil {
		t.Fatal("a rotation was started")
	}
	for _, want := range []string{"To rotate (2)", "(1): orders/production", "Left as they are", "Nothing has been rotated", "--yes --plan plan-ids-old-cache-new"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestRotateSendsExactlyWhatWasShown(t *testing.T) {
	s := newCredentialServer(t)
	if _, err := credentialsRunWith(t, s, runCredentialsRotate, "--cluster", "east", "--yes", "--plan", "plan-ids-east"); err != nil {
		t.Fatal(err)
	}
	selection := s.started["selection"].(map[string]interface{})
	if ids := selection["credentialIds"].([]interface{}); len(ids) != 1 || ids[0] != "east" || s.started["everything"] != false || s.started["fingerprint"] != "plan-ids-east" {
		t.Errorf("started %v", s.started)
	}
}

func TestRotateEverythingKeepsWhatIsLeftOut(t *testing.T) {
	s := newCredentialServer(t)
	if _, err := credentialsRunWith(t, s, runCredentialsRotate, "--everything", "--except", "old", "--yes"); err != nil {
		t.Fatal(err)
	}
	selection := s.started["selection"].(map[string]interface{})
	if except := selection["exceptIds"].([]interface{}); len(except) != 1 || except[0] != "old" || s.started["everything"] != true {
		t.Errorf("started %v", s.started)
	}
}

func TestRotateRefusesWhatWasNotAskedForPlainly(t *testing.T) {
	for args, want := range map[string]string{
		"--yes":                                     "nothing is selected",
		"--yes --except old":                        "nothing is selected",
		"--yes --everything --cluster west":         "not both",
		"--yes --everything --except odl":           "--except odl is not among",
		"--yes --credential odl":                    "--credential odl is not among",
		"--yes --cluster north":                     "no credential matches",
		"--yes --cluster=":                          "--cluster is empty",
		"--yes --everything --app=":                 "--app is empty",
		"--yes --not-since yesterday":               "--not-since is a date",
		"--yes --cluster west --plan plan-ids-east": "no longer what was shown",
		"--yes --service redis":                     "can be rotated here",
		"--cluster west --plan plan-ids-east":       "--plan goes with --yes",
	} {
		s := newCredentialServer(t)
		_, err := credentialsRunWith(t, s, runCredentialsRotate, strings.Fields(args)...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", args, err, want)
		}
		if s.started != nil {
			t.Errorf("%q started a rotation", args)
		}
	}
}

func TestRotateReportsTheServersRefusal(t *testing.T) {
	s := newCredentialServer(t)
	s.refuse = "what would be rotated has changed since it was previewed"
	if _, err := credentialsRunWith(t, s, runCredentialsRotate, "--cluster", "east", "--yes"); err == nil || !strings.Contains(err.Error(), "has changed") {
		t.Fatalf("got %v", err)
	}
}

func TestWaitingFollowsARotationToItsEnd(t *testing.T) {
	defer func(d time.Duration) { credentialPollEvery = d }(credentialPollEvery)
	credentialPollEvery = time.Millisecond

	s := newCredentialServer(t)
	s.polls = []map[string]interface{}{rotationRow("running", "succeeded", "running"), rotationRow("failed", "succeeded", "failed")}
	out, err := credentialsRunWith(t, s, runCredentialsRotate, "--cluster", "west", "--yes", "--wait")
	if err == nil || !strings.Contains(err.Error(), "failed with 1 of 2 rotated") || !strings.Contains(err.Error(), "resume rot-1") {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(out, "item b: it broke") {
		t.Errorf("output = %s", out)
	}

	s.polls = []map[string]interface{}{rotationRow("succeeded", "succeeded", "succeeded")}
	if out, err := credentialsRunWith(t, s, runCredentialsStatus, "rot-1"); err != nil || !strings.Contains(out, "succeeded, 2 of 2 rotated") {
		t.Fatalf("got %v, %s", err, out)
	}
}

func TestCredentialsNameAPlatformWithoutThem(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Cannot query field 'astroliftCredentials' on type 'Query'."}]}`))
	}))
	defer srv.Close()
	_, err := credentialsRunWith(t, &credentialServer{Server: srv}, runCredentialsList)
	if err == nil || err.Error() != credentialsNeedServer {
		t.Fatalf("got %v", err)
	}
}
