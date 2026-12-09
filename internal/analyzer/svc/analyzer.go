package svc

import (
	"context"
	"fmt"

	"github.com/michaelkoro/kubewhy/internal/analyzer/framework"
	"github.com/michaelkoro/kubewhy/internal/k8s"

	corev1 "k8s.io/api/core/v1"
)

// SvcAnalyzer orchestrates the full svc diagnosis by running all
// diagnostic checks against a single svc and its events.
type SvcAnalyzer struct {
	client *k8s.Client
}

// NewAnalyzer creates a SvcAnalyzer backed by the given Kubernetes client.
func NewAnalyzer(client *k8s.Client) *SvcAnalyzer {
	return &SvcAnalyzer{client: client}
}

func (a *SvcAnalyzer) Analyze(ctx context.Context, namespace, svcName string) (*SvcDiagnosis, error) {
	svc, err := a.client.GetSvc(ctx, namespace, svcName)
	if err != nil {
		return nil, fmt.Errorf("fetching service %s/%s: %w", namespace, svcName, err)
	}

	eventList, err := a.client.GetEvents(ctx, namespace, svcName)
	if err != nil {
		return nil, fmt.Errorf("fetching events for %s/%s: %w", namespace, svcName, err)
	}

	issues := a.runChecks(ctx, svc, eventList)
	return &SvcDiagnosis{
		ServiceName: svcName,
		Namespace:   namespace,
		Issues:      issues,
		IsHealthy:   len(issues) == 0,
	}, nil
}

func (a *SvcAnalyzer) runChecks(ctx context.Context, svc *corev1.Service, events *corev1.EventList) []framework.DiagnosisResult {
	selectedPods := a.selectPods(ctx, svc)
	var issues []framework.DiagnosisResult

	issues = append(issues, a.checkSelectorLabels(svc, selectedPods)...)
	issues = append(issues, a.checkServicePortConfiguration(svc, selectedPods)...)

	checkers := []func(*corev1.Service, *corev1.EventList) []framework.DiagnosisResult{
		//a.checkSelectorLabels, // labels.go   — service selector labels failures
	}

	for _, check := range checkers {
		issues = append(issues, check(svc, events)...)
	}
	return issues
}
