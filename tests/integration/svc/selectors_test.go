//go:build integration

package svcintegration

import (
	"fmt"
	"testing"

	"github.com/michaelkoro/kubewhy/tests/integration/framework"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSvcLabelsDiagnosis(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in -short mode")
	}

	t.Run("NoSelectors", testServiceNoSelectors)
}

// testServiceNoSelectors deploys a service with no selector labels and a pod that would otherwise match the service's ports.
// The test waits for the service to be created and then asserts that the analyzer reports the correct category.
func testServiceNoSelectors(t *testing.T) {
	svcName := fmt.Sprintf("test-svc-no-selectors")
	framework.TLog(t, "deploying Service %q — no selectors", svcName)

	framework.DeployService(t, &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: svcName},
		Spec: corev1.ServiceSpec{
			Ports: []corev1.ServicePort{{
				Port: 8080,
			}},
		},
	}, env, clientset)
	assertCategory(t, svcName, "SelectorLabels")
}
