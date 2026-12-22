package helper

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	workapiv1 "open-cluster-management.io/api/work/v1"
)

// FindExpectedOwner returns the expectedOwner declared for a manifest. Unlike FindManifestConfiguration,
// it only accepts a config whose resourceIdentifier names exactly one object, and it fails when two
// matching configs declare different owners, so a wildcard config can never decide the owner.
func FindExpectedOwner(resourceMeta workapiv1.ManifestResourceMeta,
	configs []workapiv1.ManifestConfigOption) (*workapiv1.ExpectedOwner, error) {
	var found *workapiv1.ExpectedOwner
	for i := range configs {
		config := &configs[i]
		if config.ExpectedOwner == nil || !resourceMatch(resourceMeta, config.ResourceIdentifier) {
			continue
		}
		id := config.ResourceIdentifier
		if strings.Contains(id.Name, "*") || strings.Contains(id.Namespace, "*") {
			return nil, fmt.Errorf("expectedOwner requires a resourceIdentifier without wildcards, got %s/%s",
				id.Namespace, id.Name)
		}
		if found != nil && *found != *config.ExpectedOwner {
			return nil, fmt.Errorf("manifestConfigs declare more than one expectedOwner for %s/%s",
				id.Namespace, id.Name)
		}
		found = config.ExpectedOwner
	}
	return found, nil
}

// ExpectedOwnerHash is a stable digest of an expected owner, short enough for a field manager name.
func ExpectedOwnerHash(owner workapiv1.ExpectedOwner) string {
	h := sha256.Sum256([]byte(owner.AnnotationKey + "=" + owner.Value))
	return hex.EncodeToString(h[:16])
}
