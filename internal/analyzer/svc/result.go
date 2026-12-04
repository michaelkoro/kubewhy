package svc

import (
	"fmt"

	"github.com/michaelkoro/kubewhy/internal/analyzer/framework"
)

type SvcDiagnosis struct {
	ServiceName string
	Namespace   string
	Issues      []framework.DiagnosisResult
	IsHealthy   bool
}

// Format renders the diagnosis as human-readable plain-English output,
// matching the output format described in the implementation plan.
func (d *SvcDiagnosis) Format() string {
	var out string

	out += fmt.Sprintf("SERVICE: %s (namespace: %s)\n", d.ServiceName, d.Namespace)
	out += fmt.Sprintf("Is Healthy: %t\n", d.IsHealthy)

	if d.IsHealthy {
		out += "\nNo issues found. The service appears to be healthy.\n"
		return out
	}

	for _, issue := range d.Issues {
		out += fmt.Sprintf("\n[%s] %s\n", issue.Severity, issue.Category)
		out += fmt.Sprintf("  %s\n", issue.Summary)
		if issue.Details != "" {
			out += fmt.Sprintf("\n  %s\n", issue.Details)
		}
		if issue.Suggestion != "" {
			out += fmt.Sprintf("\n  Suggestion: %s\n", issue.Suggestion)
		}
	}

	return out
}
