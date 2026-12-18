// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package normal // import "go.opentelemetry.io/collector/exporter/debugexporter/internal/normal"

import (
	"bytes"
	"fmt"
	"strings"

	"go.opentelemetry.io/collector/pdata/plog"
)

type normalLogsMarshaler struct {
	keepRecordAttr func(string) bool
}

// Ensure normalLogsMarshaller implements interface plog.Marshaler
var _ plog.Marshaler = normalLogsMarshaler{}

// NewNormalLogsMarshaler returns a plog.Marshaler for normal verbosity. It writes one line of text per log record
//
// keepRecordAttr reports whether a record attribute is written. Nil writes all of them.
func NewNormalLogsMarshaler(keepRecordAttr func(string) bool) plog.Marshaler {
	return normalLogsMarshaler{keepRecordAttr: keepRecordAttr}
}

func (m normalLogsMarshaler) MarshalLogs(ld plog.Logs) ([]byte, error) {
	var buffer bytes.Buffer
	for i := 0; i < ld.ResourceLogs().Len(); i++ {
		resourceLog := ld.ResourceLogs().At(i)

		fmt.Fprintf(&buffer, "ResourceLog #%d%s%s\n", i, writeResourceDetails(resourceLog.SchemaUrl()), writeAttributesString(resourceLog.Resource().Attributes()))

		for j := 0; j < resourceLog.ScopeLogs().Len(); j++ {
			scopeLog := resourceLog.ScopeLogs().At(j)

			fmt.Fprintf(&buffer, "ScopeLog #%d%s%s\n", j, writeScopeDetails(scopeLog.Scope().Name(), scopeLog.Scope().Version(), scopeLog.SchemaUrl()), writeAttributesString(scopeLog.Scope().Attributes()))

			for k := 0; k < scopeLog.LogRecords().Len(); k++ {
				logRecord := scopeLog.LogRecords().At(k)
				logAttributes := writeAttributes(logRecord.Attributes(), m.keepRecordAttr)

				logString := fmt.Sprintf("%s %s", logRecord.Body().AsString(), strings.Join(logAttributes, " "))
				buffer.WriteString(logString)
				buffer.WriteString("\n")
			}
		}
	}
	return buffer.Bytes(), nil
}
