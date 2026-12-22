package common

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"

	workv1 "open-cluster-management.io/api/work/v1"
)

// ValidateExpectedOwners rejects manifestConfigs that the work agent cannot apply safely with an
// expectedOwner: an annotationKey that is not a valid annotation key, a resourceIdentifier with a
// wildcard name or namespace, and more than one expectedOwner for the same resource.
// The CRD pattern checks the key syntax and the 63-character name; this also checks the
// 253-character limit on the prefix.
func ValidateExpectedOwners(configs []workv1.ManifestConfigOption) error {
	seen := map[workv1.ResourceIdentifier]bool{}
	for _, config := range configs {
		if config.ExpectedOwner == nil {
			continue
		}
		if errs := validation.IsQualifiedName(config.ExpectedOwner.AnnotationKey); len(errs) > 0 {
			return fmt.Errorf("manifestConfigs expectedOwner annotationKey %q is not a valid annotation key: %s",
				config.ExpectedOwner.AnnotationKey, strings.Join(errs, "; "))
		}
		id := config.ResourceIdentifier
		if strings.Contains(id.Name, "*") || strings.Contains(id.Namespace, "*") {
			return fmt.Errorf("manifestConfigs with expectedOwner must not use wildcards in name or namespace: %s",
				formatResourceIdentifier(id))
		}
		if seen[id] {
			return fmt.Errorf("manifestConfigs declare more than one expectedOwner for %s", formatResourceIdentifier(id))
		}
		seen[id] = true
	}
	return nil
}

func formatResourceIdentifier(id workv1.ResourceIdentifier) string {
	return fmt.Sprintf("group=%q resource=%q namespace=%q name=%q", id.Group, id.Resource, id.Namespace, id.Name)
}
