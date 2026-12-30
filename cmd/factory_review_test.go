package cmd

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestFactoryReviewLink(t *testing.T) {
	const org = "11111111-1111-1111-1111-111111111111"
	const workload = "22222222-2222-2222-2222-222222222222"
	for _, base := range []string{"https://example.test/", "http://localhost:8100"} {
		link, err := factoryReviewURL(base, org, "svc-test", "pilot", workload, "")
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if u.Path != "/app/cli/auth/factory/" || len(q) != 4 || q.Get("org_guid") != org || q.Get("principal") != "svc-test" || q.Get("spec") != "pilot" || q.Get("workload") != workload {
			t.Fatalf("unexpected URL %s", link)
		}
	}
	if _, err := factoryReviewURL("https://example.test", org, "svc-test", "pilot", workload, "bad&dispatch=true"); err == nil {
		t.Fatal("invalid workflow accepted")
	}
	for _, base := range []string{"file:///tmp", "https://user:password@example.test", "http://example.test", "https://example.test/sub", "https://example.test/?token=x", "https://example.test/#bad"} {
		if _, err := factoryReviewURL(base, org, "svc-test", "pilot", workload, ""); err == nil {
			t.Errorf("accepted %q", base)
		}
	}
	for _, args := range [][4]string{{"unknown", "svc-test", "pilot", workload}, {org, "human", "pilot", workload}, {org, "svc-test", "pilot&action=approve", workload}, {org, "svc-test", "pilot", "bad"}} {
		if _, err := factoryReviewURL("https://example.test", args[0], args[1], args[2], args[3], ""); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestFactoryReviewCommand(t *testing.T) {
	const org = "11111111-1111-1111-1111-111111111111"
	server := orgServer([]orgRef{{ID: org, Slug: "acme"}})
	defer server.Close()
	appWireCredentials(t, server.URL)
	for _, slug := range []string{"", "other", "acme"} {
		cmd := factoryReviewCommand()
		cmd.Flags().String("org", slug, "")
		cmd.Flags().Bool("json", true, "")
		var output bytes.Buffer
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SilenceUsage = true
		cmd.SetArgs([]string{"svc-test", "--workload", "22222222-2222-2222-2222-222222222222", "--spec", "pilot", "--workflow", "33333333-3333-3333-3333-333333333333", "--open"})
		err := cmd.Execute()
		if slug != "acme" {
			if err == nil {
				t.Fatalf("accepted %q", slug)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var row map[string]string
		if err := json.Unmarshal(output.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row["status"] != "browser_review_required" || !strings.Contains(row["url"], org) || !strings.Contains(row["url"], "workflow=33333333-3333-3333-3333-333333333333") || strings.Contains(output.String(), "test-token") {
			t.Fatalf("unexpected response %v", row)
		}
	}
}
