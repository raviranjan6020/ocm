package helper

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	fakedynamic "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"

	workapiv1 "open-cluster-management.io/api/work/v1"
)

func TestDeleteAppliedResourcesWithExpectedOwner(t *testing.T) {
	const ownerKey = "example.com/owner"
	expected := &workapiv1.ExpectedOwner{AnnotationKey: ownerKey, Value: "cluster-a/addon"}
	owner := metav1.OwnerReference{Name: "work", UID: "a"}
	tracked := workapiv1.AppliedManifestResourceMeta{
		Version:            "v1",
		ResourceIdentifier: workapiv1.ResourceIdentifier{Resource: "secrets", Namespace: "ns1", Name: "n1"},
		UID:                "uid-1",
		ExpectedOwner:      expected,
	}
	secret := func(uid, annotation string, owners ...metav1.OwnerReference) *corev1.Secret {
		s := newSecret("ns1", "n1", false, uid, owners...)
		s.ResourceVersion = "7"
		if annotation != "" {
			s.Annotations = map[string]string{ownerKey: annotation}
		}
		return s
	}

	cases := []struct {
		name          string
		existing      *corev1.Secret
		deleteErr     error
		expectDelete  bool
		expectPatch   bool
		expectPending bool
		expectErr     bool
	}{
		{name: "absent resource is done"},
		{
			name:          "owned resource is deleted",
			existing:      secret("uid-1", "cluster-a/addon", owner),
			expectDelete:  true,
			expectPending: true,
		},
		{
			name:        "re-annotated resource keeps existing and loses our owner reference",
			existing:    secret("uid-1", "cluster-b/addon", owner),
			expectPatch: true,
		},
		{
			name:        "unannotated resource keeps existing and loses our owner reference",
			existing:    secret("uid-1", "", owner),
			expectPatch: true,
		},
		{
			name:        "replaced resource keeps existing and loses our owner reference",
			existing:    secret("uid-2", "cluster-a/addon", owner),
			expectPatch: true,
		},
		{
			name:     "resource without our owner reference is left alone",
			existing: secret("uid-1", "cluster-a/addon"),
		},
		{
			name:         "delete conflict is retried, not forgotten",
			existing:     secret("uid-1", "cluster-a/addon", owner),
			deleteErr:    apierrors.NewConflict(schema.GroupResource{Resource: "secrets"}, "n1", nil),
			expectDelete: true,
			expectErr:    true,
		},
	}

	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var objects []runtime.Object
			if c.existing != nil {
				objects = append(objects, c.existing)
			}
			client := fakedynamic.NewSimpleDynamicClient(scheme, objects...)
			if c.deleteErr != nil {
				client.PrependReactor("delete", "secrets", func(clienttesting.Action) (bool, runtime.Object, error) {
					return true, nil, c.deleteErr
				})
			}

			pending, errs := DeleteAppliedResources(
				t.Context(), []workapiv1.AppliedManifestResourceMeta{tracked}, "testing", client, owner)
			if c.expectErr != (len(errs) > 0) {
				t.Fatalf("expected error %v, got %v", c.expectErr, errs)
			}
			if c.expectPending != (len(pending) == 1) {
				t.Errorf("expected pending %v, got %v", c.expectPending, pending)
			}

			var deleted, patched bool
			for _, action := range client.Actions() {
				switch a := action.(type) {
				case clienttesting.DeleteActionImpl:
					deleted = true
					pre := a.DeleteOptions.Preconditions
					if pre == nil || pre.UID == nil || string(*pre.UID) != "uid-1" ||
						pre.ResourceVersion == nil || *pre.ResourceVersion != "7" {
						t.Errorf("delete must be bound to the tracked UID and the read resourceVersion, got %v", pre)
					}
				case clienttesting.PatchActionImpl:
					patched = true
					patch := string(a.GetPatch())
					if !strings.Contains(patch, `"resourceVersion":"7"`) ||
						!strings.Contains(patch, `"uid":"`+string(c.existing.UID)+`"`) {
						t.Errorf("owner reference patch must be bound to the live object, got %s", patch)
					}
					if strings.Contains(patch, `"uid":"a"`) {
						t.Errorf("owner reference patch must remove our owner reference, got %s", patch)
					}
				}
			}
			if deleted != c.expectDelete {
				t.Errorf("expected delete %v, got %v", c.expectDelete, deleted)
			}
			if patched != c.expectPatch {
				t.Errorf("expected owner reference patch %v, got %v", c.expectPatch, patched)
			}
		})
	}
}
