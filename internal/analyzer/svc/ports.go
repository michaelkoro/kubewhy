package svc

import (
	"slices"

	"github.com/michaelkoro/kubewhy/internal/analyzer/framework"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type port struct {
	name   string
	number int
}

func (a *SvcAnalyzer) checkServicePortConfiguration(svc *corev1.Service, selectedPods selectedPods) []framework.DiagnosisResult {
	var selectedPodsPorts []port
	var contains bool
	if len(svc.Spec.Ports) == 0 {
		return []framework.DiagnosisResult{
			{
				Severity:   framework.SeverityWarning,
				Category:   "ServicePortConfiguration",
				Summary:    "Service has no ports defined",
				Details:    "The service has no ports defined, which means it will not route traffic to any pods.",
				Suggestion: "Ensure that the service has at least one port defined.",
			},
		}
	}
	for _, pod := range selectedPods.items {
		selectedPodsPorts = append(selectedPodsPorts, getContainerPorts(pod)...)
	}
	for _, svcPort := range svc.Spec.Ports {
		switch svcPort.TargetPort.Type {
		case intstr.Int:
			contains = slices.ContainsFunc(selectedPodsPorts, func(p port) bool { return p.number == svcPort.TargetPort.IntValue() })
		case intstr.String:
			contains = slices.ContainsFunc(selectedPodsPorts, func(p port) bool { return p.name == svcPort.TargetPort.StrVal })
		}
	}
	if !contains {
		return []framework.DiagnosisResult{
			{
				Severity:   framework.SeverityWarning,
				Category:   "ServicePortConfiguration",
				Summary:    "Service ports do not match any container ports in selected pods",
				Details:    "The service's target ports do not match any container ports in the selected pods, which means it will not route traffic to any pods.",
				Suggestion: "Ensure that the service's target ports match the container ports in the selected pods.",
			},
		}
	}
	return nil
}

func getContainerPorts(pod corev1.Pod) []port {
	var ports []port
	for _, container := range pod.Spec.Containers {
		for _, containerPort := range container.Ports {
			ports = append(ports, port{
				name:   containerPort.Name,
				number: int(containerPort.ContainerPort),
			})
		}
	}
	return ports
}
