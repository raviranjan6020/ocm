package helper

import (
	"testing"

	workapiv1 "open-cluster-management.io/api/work/v1"
)

func TestFindExpectedOwner(t *testing.T) {
	owner := &workapiv1.ExpectedOwner{AnnotationKey: "example.com/owner", Value: "cluster-a/addon"}
	other := &workapiv1.ExpectedOwner{AnnotationKey: "example.com/owner", Value: "cluster-b/addon"}
	meta := workapiv1.ManifestResourceMeta{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "addon-role"}
	exact := workapiv1.ResourceIdentifier{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "addon-role"}
	wildcard := workapiv1.ResourceIdentifier{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "addon-*"}
	ssa := &workapiv1.UpdateStrategy{Type: workapiv1.UpdateStrategyTypeServerSideApply}

	cases := []struct {
		name    string
		configs []workapiv1.ManifestConfigOption
		want    *workapiv1.ExpectedOwner
		wantErr bool
	}{
		{name: "no configs"},
		{
			name:    "matching config without expectedOwner",
			configs: []workapiv1.ManifestConfigOption{{ResourceIdentifier: exact, UpdateStrategy: ssa}},
		},
		{
			name:    "exact config",
			configs: []workapiv1.ManifestConfigOption{{ResourceIdentifier: exact, ExpectedOwner: owner}},
			want:    owner,
		},
		{
			name: "exact config after a wildcard config without expectedOwner",
			configs: []workapiv1.ManifestConfigOption{
				{ResourceIdentifier: wildcard, UpdateStrategy: ssa},
				{ResourceIdentifier: exact, ExpectedOwner: owner},
			},
			want: owner,
		},
		{
			name: "config for another resource is ignored",
			configs: []workapiv1.ManifestConfigOption{{ResourceIdentifier: workapiv1.ResourceIdentifier{
				Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "other"}, ExpectedOwner: other}},
		},
		{
			name:    "wildcard name with expectedOwner",
			configs: []workapiv1.ManifestConfigOption{{ResourceIdentifier: wildcard, ExpectedOwner: owner}},
			wantErr: true,
		},
		{
			name: "two configs with the same expectedOwner",
			configs: []workapiv1.ManifestConfigOption{
				{ResourceIdentifier: exact, ExpectedOwner: owner},
				{ResourceIdentifier: exact, ExpectedOwner: owner.DeepCopy()},
			},
			want: owner,
		},
		{
			name: "two configs with different expectedOwners",
			configs: []workapiv1.ManifestConfigOption{
				{ResourceIdentifier: exact, ExpectedOwner: owner},
				{ResourceIdentifier: exact, ExpectedOwner: other},
			},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := FindExpectedOwner(meta, c.configs)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestExpectedOwnerHash(t *testing.T) {
	a := ExpectedOwnerHash(workapiv1.ExpectedOwner{AnnotationKey: "k", Value: "cluster-a/addon"})
	if a != ExpectedOwnerHash(workapiv1.ExpectedOwner{AnnotationKey: "k", Value: "cluster-a/addon",
		AdoptionPolicy: workapiv1.ExpectedOwnerAdoptionPolicyAdoptIfUnannotated}) {
		t.Error("the adoption policy must not change the hash")
	}
	if a == ExpectedOwnerHash(workapiv1.ExpectedOwner{AnnotationKey: "k", Value: "cluster-b/addon"}) {
		t.Error("different owners must have different hashes")
	}
	if len(a) != 32 {
		t.Errorf("len = %d, want 32", len(a))
	}
}
