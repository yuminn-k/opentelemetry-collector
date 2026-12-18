// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package debugexporter // import "go.opentelemetry.io/collector/exporter/debugexporter"

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
	"go.uber.org/zap/zaptest/observer"

	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configtelemetry"
	"go.opentelemetry.io/collector/exporter/debugexporter/internal/metadata"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
	"go.opentelemetry.io/collector/exporter/exportertest"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/pprofile"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/collector/pdata/testdata"
)

func TestTracesNoErrors(t *testing.T) {
	for _, tc := range createTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			lte, err := createTraces(context.Background(), exportertest.NewNopSettings(metadata.Type), tc.config)
			require.NotNil(t, lte)
			assert.NoError(t, err)

			assert.NoError(t, lte.ConsumeTraces(context.Background(), ptrace.NewTraces()))
			assert.NoError(t, lte.ConsumeTraces(context.Background(), testdata.GenerateTraces(10)))

			assert.NoError(t, lte.Shutdown(context.Background()))
		})
	}
}

func TestMetricsNoErrors(t *testing.T) {
	for _, tc := range createTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			lme, err := createMetrics(context.Background(), exportertest.NewNopSettings(metadata.Type), tc.config)
			require.NotNil(t, lme)
			assert.NoError(t, err)

			assert.NoError(t, lme.ConsumeMetrics(context.Background(), pmetric.NewMetrics()))
			assert.NoError(t, lme.ConsumeMetrics(context.Background(), testdata.GenerateMetricsAllTypes()))
			assert.NoError(t, lme.ConsumeMetrics(context.Background(), testdata.GenerateMetricsAllTypesEmpty()))
			assert.NoError(t, lme.ConsumeMetrics(context.Background(), testdata.GenerateMetricsMetricTypeInvalid()))
			assert.NoError(t, lme.ConsumeMetrics(context.Background(), testdata.GenerateMetrics(10)))

			assert.NoError(t, lme.Shutdown(context.Background()))
		})
	}
}

func TestLogsNoErrors(t *testing.T) {
	for _, tc := range createTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			lle, err := createLogs(context.Background(), exportertest.NewNopSettings(metadata.Type), tc.config)
			require.NotNil(t, lle)
			assert.NoError(t, err)

			assert.NoError(t, lle.ConsumeLogs(context.Background(), plog.NewLogs()))
			assert.NoError(t, lle.ConsumeLogs(context.Background(), testdata.GenerateLogs(10)))

			assert.NoError(t, lle.Shutdown(context.Background()))
		})
	}
}

func TestProfilesNoErrors(t *testing.T) {
	for _, tc := range createTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			lle, err := createProfiles(context.Background(), exportertest.NewNopSettings(metadata.Type), tc.config)
			require.NotNil(t, lle)
			assert.NoError(t, err)

			assert.NoError(t, lle.ConsumeProfiles(context.Background(), pprofile.NewProfiles()))
			assert.NoError(t, lle.ConsumeProfiles(context.Background(), testdata.GenerateProfiles(10)))

			assert.NoError(t, lle.Shutdown(context.Background()))
		})
	}
}

func TestErrors(t *testing.T) {
	le := newDebugExporter(zaptest.NewLogger(t), &Config{Verbosity: configtelemetry.LevelDetailed})
	require.NotNil(t, le)

	errWant := errors.New("my error")
	le.tracesMarshaler = &errMarshaler{err: errWant}
	le.metricsMarshaler = &errMarshaler{err: errWant}
	le.logsMarshaler = &errMarshaler{err: errWant}
	le.profilesMarshaler = &errMarshaler{err: errWant}
	assert.Equal(t, errWant, le.pushTraces(context.Background(), ptrace.NewTraces()))
	assert.Equal(t, errWant, le.pushMetrics(context.Background(), pmetric.NewMetrics()))
	assert.Equal(t, errWant, le.pushLogs(context.Background(), plog.NewLogs()))
	assert.Equal(t, errWant, le.pushProfiles(context.Background(), pprofile.NewProfiles()))
}

func TestRecordAttributesOutput(t *testing.T) {
	putAttributes := func(resource, record pcommon.Map) {
		resource.PutStr("drop", "resource-value")
		record.PutStr("keep", "keep-value")
		record.PutStr("drop", "drop-value")
	}
	logs := plog.NewLogs()
	rl := logs.ResourceLogs().AppendEmpty()
	putAttributes(rl.Resource().Attributes(), rl.ScopeLogs().AppendEmpty().LogRecords().AppendEmpty().Attributes())
	traces := ptrace.NewTraces()
	rs := traces.ResourceSpans().AppendEmpty()
	putAttributes(rs.Resource().Attributes(), rs.ScopeSpans().AppendEmpty().Spans().AppendEmpty().Attributes())
	metrics := pmetric.NewMetrics()
	rm := metrics.ResourceMetrics().AppendEmpty()
	gauge := rm.ScopeMetrics().AppendEmpty().Metrics().AppendEmpty()
	gauge.SetName("gauge")
	putAttributes(rm.Resource().Attributes(), gauge.SetEmptyGauge().DataPoints().AppendEmpty().Attributes())

	tests := []struct {
		name       string
		attributes AttributesOutputConfig
		wantKeep   bool
		wantDrop   bool
	}{
		{name: "default", attributes: AttributesOutputConfig{Enabled: true}, wantKeep: true, wantDrop: true},
		{name: "include", attributes: AttributesOutputConfig{Enabled: true, Include: []string{"keep"}}, wantKeep: true},
		{name: "exclude", attributes: AttributesOutputConfig{Enabled: true, Exclude: []string{"drop"}}, wantKeep: true},
		{name: "disabled", attributes: AttributesOutputConfig{Enabled: false, Include: []string{"keep"}}},
	}
	for _, verbosity := range []configtelemetry.Level{configtelemetry.LevelNormal, configtelemetry.LevelDetailed} {
		for _, tt := range tests {
			t.Run(verbosity.String()+"/"+tt.name, func(t *testing.T) {
				core, observed := observer.New(zap.InfoLevel)
				cfg := &Config{Verbosity: verbosity}
				cfg.Output.Record.Attributes = tt.attributes
				exp := newDebugExporter(zap.New(core), cfg)

				for signal, push := range map[string]func() error{
					"logs":    func() error { return exp.pushLogs(context.Background(), logs) },
					"traces":  func() error { return exp.pushTraces(context.Background(), traces) },
					"metrics": func() error { return exp.pushMetrics(context.Background(), metrics) },
				} {
					require.NoError(t, push())
					entries := observed.TakeAll()
					require.Len(t, entries, 2, signal)
					output := entries[1].Message
					assert.Contains(t, output, "resource-value", signal)
					assert.Equal(t, tt.wantKeep, strings.Contains(output, "keep-value"), signal)
					assert.Equal(t, tt.wantDrop, strings.Contains(output, "drop-value"), signal)
				}
			})
		}
	}
}

type testCase struct {
	name   string
	config *Config
}

func createTestCases() []testCase {
	return []testCase{
		{
			name: "default config",
			config: func() *Config {
				c := createDefaultConfig().(*Config)
				c.QueueConfig = configoptional.Some(exporterhelper.NewDefaultQueueConfig())
				c.QueueConfig.Get().QueueSize = 10
				return c
			}(),
		},
		{
			name: "don't use internal logger",
			config: func() *Config {
				cfg := createDefaultConfig().(*Config)
				cfg.QueueConfig = configoptional.Some(exporterhelper.NewDefaultQueueConfig())
				cfg.QueueConfig.Get().QueueSize = 10
				cfg.UseInternalLogger = false
				return cfg
			}(),
		},
		{
			name: "custom output paths",
			config: func() *Config {
				cfg := createDefaultConfig().(*Config)
				queueCfg := exporterhelper.NewDefaultQueueConfig()
				queueCfg.QueueSize = 10
				cfg.QueueConfig = configoptional.Some(queueCfg)
				cfg.UseInternalLogger = false
				cfg.OutputPaths = []string{"stderr"}
				return cfg
			}(),
		},
	}
}

type errMarshaler struct {
	err error
}

func (e errMarshaler) MarshalLogs(plog.Logs) ([]byte, error) {
	return nil, e.err
}

func (e errMarshaler) MarshalMetrics(pmetric.Metrics) ([]byte, error) {
	return nil, e.err
}

func (e errMarshaler) MarshalTraces(ptrace.Traces) ([]byte, error) {
	return nil, e.err
}

func (e errMarshaler) MarshalProfiles(pprofile.Profiles) ([]byte, error) {
	return nil, e.err
}
