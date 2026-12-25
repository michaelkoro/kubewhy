package framework

import (
	"context"
	"fmt"
	"os"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// TLog writes directly to stderr so the message appears immediately in the
// terminal, bypassing Go's test-output buffer which only flushes at subtest
// completion. Use this instead of t.Logf for progress messages that should
// be visible while the subtest is still running.
func TLog(t *testing.T, format string, args ...any) {
	t.Helper()
	fmt.Fprintf(os.Stderr, "\t    --- %s: %s\n", t.Name(), fmt.Sprintf(format, args...))
}

// deployPod creates the given pod in the shared test namespace and registers a
// t.Cleanup that force-deletes it when the test (or subtest) finishes.
func DeployPod(t *testing.T, spec *corev1.Pod, env *Env, clientset *kubernetes.Clientset) *corev1.Pod {
	t.Helper()

	spec.Namespace = env.Namespace
	created, err := clientset.CoreV1().Pods(env.Namespace).Create(
		context.Background(), spec, metav1.CreateOptions{},
	)
	if err != nil {
		t.Fatalf("create pod %q: %v", spec.Name, err)
	}
	TLog(t, "created pod %q (namespace: %s)", created.Name, created.Namespace)

	t.Cleanup(func() {
		grace := int64(0)
		_ = clientset.CoreV1().Pods(env.Namespace).Delete(
			context.Background(), created.Name,
			metav1.DeleteOptions{GracePeriodSeconds: &grace},
		)
	})

	return created
}

// deployService creates the given service in the shared test namespace and registers a
// t.Cleanup that force-deletes it when the test (or subtest) finishes.
func DeployService(t *testing.T, spec *corev1.Service, env *Env, clientset *kubernetes.Clientset) *corev1.Service {
	t.Helper()

	spec.Namespace = env.Namespace
	created, err := clientset.CoreV1().Services(env.Namespace).Create(
		context.Background(), spec, metav1.CreateOptions{},
	)
	if err != nil {
		t.Fatalf("create service %q: %v", spec.Name, err)
	}
	TLog(t, "created service %q (namespace: %s)", created.Name, created.Namespace)

	t.Cleanup(func() {
		grace := int64(0)
		_ = clientset.CoreV1().Services(env.Namespace).Delete(
			context.Background(), created.Name,
			metav1.DeleteOptions{GracePeriodSeconds: &grace},
		)
	})

	return created
}
