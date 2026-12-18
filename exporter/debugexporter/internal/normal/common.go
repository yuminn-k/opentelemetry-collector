// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package normal // import "go.opentelemetry.io/collector/exporter/debugexporter/internal/normal"

import (
	"fmt"
	"strings"

	"go.opentelemetry.io/collector/pdata/pcommon"
)

// writeAttributes returns a slice of strings in the form "attrKey=attrValue"
// for the attributes for which keep returns true, or for all of them when keep is nil.
func writeAttributes(attributes pcommon.Map, keep func(string) bool) (attributeStrings []string) {
	for k, v := range attributes.All() {
		if keep != nil && !keep(k) {
			continue
		}
		attribute := fmt.Sprintf("%s=%s", k, v.AsString())
		attributeStrings = append(attributeStrings, attribute)
	}
	return attributeStrings
}

// writeAttributesString returns a string in the form " attrKey=attrValue attr2=value2"
func writeAttributesString(attributesMap pcommon.Map) (attributesString string) {
	attributes := writeAttributes(attributesMap, nil)
	if len(attributes) > 0 {
		attributesString = " " + strings.Join(attributes, " ")
	}
	return attributesString
}

func writeResourceDetails(schemaURL string) (resourceDetails string) {
	if schemaURL != "" {
		resourceDetails = " [" + schemaURL + "]"
	}
	return resourceDetails
}

func writeScopeDetails(name, version, schemaURL string) (scopeDetails string) {
	if name != "" {
		scopeDetails += name
	}
	if version != "" {
		scopeDetails += "@" + version
	}
	if schemaURL != "" {
		if scopeDetails != "" {
			scopeDetails += " "
		}
		scopeDetails += "[" + schemaURL + "]"
	}
	if scopeDetails != "" {
		scopeDetails = " " + scopeDetails
	}
	return scopeDetails
}
