package svc

import (
	"context"
	"fmt"

	"github.com/michaelkoro/kubewhy/internal/analyzer/framework"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func (a *SvcAnalyzer) checkSelectorLabels(ctx context.Context, svc *corev1.Service, events *corev1.EventList) []framework.DiagnosisResult {
	selectorLabels := svc.Spec.Selector
	if len(selectorLabels) == 0 {
		return []framework.DiagnosisResult{
			{
				Severity:   framework.SeverityWarning,
				Category:   "SelectorLabels",
				Summary:    "Service has no selector labels",
				Details:    "The service does not have any selector labels defined, which means it will not route traffic to any pods.",
				Suggestion: "Define appropriate selector labels for the service to route traffic to the intended pods.",
			},
		}
	}
	pods, err := a.client.ListPods(context.Background(), svc.Namespace, labels.Set(selectorLabels).String())
	if err != nil {
		return []framework.DiagnosisResult{
			{
				Severity:   framework.SeverityError,
				Category:   "SelectorLabels",
				Summary:    "Error occurred while fetching pods",
				Details:    fmt.Sprintf("Failed to list pods for service %s/%s: %v", svc.Namespace, svc.Name, err),
				Suggestion: "Check the Kubernetes API server logs for more details.",
			},
		}
	}
	if len(pods.Items) == 0 {
		return []framework.DiagnosisResult{
			{
				Severity:   framework.SeverityWarning,
				Category:   "SelectorLabels",
				Summary:    "No pods match the service's selector labels",
				Details:    "The service's selector labels do not match any existing pods, which means it will not route traffic to any pods.",
				Suggestion: "Ensure that there are pods with labels that match the service's selector labels.",
			},
		}
	}
	return nil
}
