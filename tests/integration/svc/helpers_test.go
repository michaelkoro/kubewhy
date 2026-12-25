//go:build integration

package svcintegration

import (
	"context"
	"testing"

	"github.com/michaelkoro/kubewhy/tests/integration/framework"
)

// assertCategory runs the service analyzer and fails the test if no DiagnosisResult
// with the expected category is present in the output.
func assertCategory(t *testing.T, svcName, wantCategory string) {
	t.Helper()

	diagnosis, err := analyzer.Analyze(context.Background(), env.Namespace, svcName)
	if err != nil {
		t.Fatalf("analyzer.Analyze(%q): %v", svcName, err)
	}

	for _, issue := range diagnosis.Issues {
		if issue.Category == wantCategory {
			framework.TLog(t, "PASS: found expected category %q — %s", wantCategory, issue.Summary)
			return
		}
	}

	framework.TLog(t, "Service diagnosis output:\n%s", diagnosis.Format())
	t.Errorf("expected a DiagnosisResult with Category=%q, but none was found", wantCategory)

}
