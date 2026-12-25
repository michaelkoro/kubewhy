//go:build integration

package svcintegration

import (
	"fmt"
	"testing"

	"github.com/michaelkoro/kubewhy/tests/integration/framework"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func TestSvcPortsDiagnosis(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in -short mode")
	}

	t.Run("WrongPorts", testServiceWrongPorts)
}

// testServiceWrongPorts deploys a service with wrong ports and a pod that would otherwise match the service's selector labels.
// The test waits for the service to be created and then asserts that the analyzer reports the correct category.
func testServiceWrongPorts(t *testing.T) {
	svcName := fmt.Sprintf("test-svc-wrong-ports")
	framework.TLog(t, "deploying Service %q — wrong ports", svcName)

	framework.DeployPod(t, &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:   "test-pod",
			Labels: map[string]string{"app": "test"},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:    "app",
				Image:   "busybox:latest",
				Command: []string{"sh", "-c", "sleep 3600"},
				Ports: []corev1.ContainerPort{{
					Name:          "http",
					ContainerPort: 8080,
				}},
			}},
		},
	}, env, clientset)

	framework.DeployService(t, &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: svcName + "--wrong-port-num"},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": "test"},
			Ports: []corev1.ServicePort{{
				Name:       "http",
				Protocol:   corev1.ProtocolTCP,
				Port:       80,
				TargetPort: intstr.FromInt32(8081), // Target by container port number
			}},
		},
	}, env, clientset)

	framework.DeployService(t, &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: svcName + "--wrong-port-name"},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": "test"},
			Ports: []corev1.ServicePort{{
				Name:       "http",
				Protocol:   corev1.ProtocolTCP,
				Port:       80,
				TargetPort: intstr.FromString("https"), // Target by container port name
			}},
		},
	}, env, clientset)

	assertCategory(t, svcName+"--wrong-port-num", "ServicePortConfiguration")
	assertCategory(t, svcName+"--wrong-port-name", "ServicePortConfiguration")
}
