package svc

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
)

type selectedPods struct {
	items []corev1.Pod
	err   error
}

func (a *SvcAnalyzer) selectPods(ctx context.Context, svc *corev1.Service) selectedPods {
	if len(svc.Spec.Selector) == 0 {
		return selectedPods{}
	}

	podList, err := a.client.ListPods(
		ctx,
		svc.Namespace,
		labels.Set(svc.Spec.Selector).String(),
	)
	if err != nil {
		return selectedPods{err: err}
	}

	return selectedPods{items: podList.Items}
}
