// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package normal // import "go.opentelemetry.io/collector/exporter/debugexporter/internal/normal"

import (
	"bytes"
	"fmt"
	"strings"

	"go.opentelemetry.io/collector/pdata/ptrace"
)

type normalTracesMarshaler struct {
	keepRecordAttr func(string) bool
}

// Ensure normalTracesMarshaller implements interface ptrace.Marshaler
var _ ptrace.Marshaler = normalTracesMarshaler{}

// NewNormalTracesMarshaler returns a ptrace.Marshaler for normal verbosity. It writes one line of text per log record
//
// keepRecordAttr reports whether a record attribute is written. Nil writes all of them.
func NewNormalTracesMarshaler(keepRecordAttr func(string) bool) ptrace.Marshaler {
	return normalTracesMarshaler{keepRecordAttr: keepRecordAttr}
}

func (m normalTracesMarshaler) MarshalTraces(md ptrace.Traces) ([]byte, error) {
	var buffer bytes.Buffer
	for i := 0; i < md.ResourceSpans().Len(); i++ {
		resourceTraces := md.ResourceSpans().At(i)

		fmt.Fprintf(&buffer, "ResourceTraces #%d%s%s\n", i, writeResourceDetails(resourceTraces.SchemaUrl()), writeAttributesString(resourceTraces.Resource().Attributes()))

		for j := 0; j < resourceTraces.ScopeSpans().Len(); j++ {
			scopeTraces := resourceTraces.ScopeSpans().At(j)

			fmt.Fprintf(&buffer, "ScopeTraces #%d%s%s\n", j, writeScopeDetails(scopeTraces.Scope().Name(), scopeTraces.Scope().Version(), scopeTraces.SchemaUrl()), writeAttributesString(scopeTraces.Scope().Attributes()))

			for k := 0; k < scopeTraces.Spans().Len(); k++ {
				span := scopeTraces.Spans().At(k)

				buffer.WriteString(span.Name())

				buffer.WriteString(" ")
				buffer.WriteString(span.TraceID().String())

				buffer.WriteString(" ")
				buffer.WriteString(span.SpanID().String())

				if spanAttributes := writeAttributes(span.Attributes(), m.keepRecordAttr); len(spanAttributes) > 0 {
					buffer.WriteString(" ")
					buffer.WriteString(strings.Join(spanAttributes, " "))
				}

				buffer.WriteString("\n")
			}
		}
	}
	return buffer.Bytes(), nil
}
