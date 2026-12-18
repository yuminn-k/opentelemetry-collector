// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package debugexporter // import "go.opentelemetry.io/collector/exporter/debugexporter"

import (
	"errors"
	"fmt"
	"slices"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configtelemetry"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
)

// supportedLevels in this exporter's configuration.
// configtelemetry.LevelNone and other future values are not supported.
var supportedLevels map[configtelemetry.Level]struct{} = map[configtelemetry.Level]struct{}{
	configtelemetry.LevelBasic:    {},
	configtelemetry.LevelNormal:   {},
	configtelemetry.LevelDetailed: {},
}

// Config defines configuration for debug exporter.
type Config struct {
	// Verbosity defines the debug exporter verbosity.
	Verbosity configtelemetry.Level `mapstructure:"verbosity,omitempty"`

	// SamplingInitial defines how many samples are initially logged during each second.
	SamplingInitial int `mapstructure:"sampling_initial"`

	// SamplingThereafter defines the sampling rate after the initial samples are logged.
	SamplingThereafter int `mapstructure:"sampling_thereafter"`

	// UseInternalLogger defines whether the exporter sends the output to the collector's internal logger.
	UseInternalLogger bool `mapstructure:"use_internal_logger"`

	// OutputPaths is a list of file paths to write logging output to.
	// This option can only be used when use_internal_logger is false.
	// Special strings "stdout" and "stderr" are interpreted as os.Stdout and os.Stderr respectively.
	// All other values are treated as file paths.
	// If not set, defaults to ["stdout"].
	OutputPaths []string `mapstructure:"output_paths"`

	QueueConfig configoptional.Optional[exporterhelper.QueueBatchConfig] `mapstructure:"sending_queue"`

	// Output defines which parts of the telemetry are written. Applies to the normal and detailed verbosity levels.
	Output OutputConfig `mapstructure:"output"`

	// prevent unkeyed literal initialization
	_ struct{}
}

// OutputConfig defines which parts of the telemetry the exporter writes.
type OutputConfig struct {
	// Record defines the output of log records, spans and metric data points.
	Record RecordOutputConfig `mapstructure:"record"`

	// prevent unkeyed literal initialization
	_ struct{}
}

// RecordOutputConfig defines the output of log records, spans and metric data points.
type RecordOutputConfig struct {
	// Attributes defines the output of the record attributes.
	Attributes AttributesOutputConfig `mapstructure:"attributes"`

	// prevent unkeyed literal initialization
	_ struct{}
}

// AttributesOutputConfig defines which attributes are written.
type AttributesOutputConfig struct {
	// Enabled defines whether attributes are written. Include and Exclude have no effect when it is false.
	Enabled bool `mapstructure:"enabled"`

	// Include is a list of attribute keys to write. Other attributes are not written. Cannot be used with Exclude.
	Include []string `mapstructure:"include"`

	// Exclude is a list of attribute keys not to write. Cannot be used with Include.
	Exclude []string `mapstructure:"exclude"`

	// prevent unkeyed literal initialization
	_ struct{}
}

var _ component.Config = (*Config)(nil)

// Validate checks if the exporter configuration is valid
func (cfg *Config) Validate() error {
	if _, ok := supportedLevels[cfg.Verbosity]; !ok {
		return fmt.Errorf("verbosity level %q is not supported", cfg.Verbosity)
	}

	// output_paths is only used when use_internal_logger is false
	// If set when use_internal_logger is true, it would be ignored, which is confusing
	if cfg.UseInternalLogger && cfg.OutputPaths != nil {
		return errors.New("output_paths is not supported when use_internal_logger is true")
	}

	// If use_internal_logger is false and output_paths is explicitly set to empty, error
	// (nil output_paths will default to ["stdout"] in createCustomLogger)
	if !cfg.UseInternalLogger && cfg.OutputPaths != nil && len(cfg.OutputPaths) == 0 {
		return errors.New("output_paths must not be empty when use_internal_logger is false")
	}

	if attrs := cfg.Output.Record.Attributes; len(attrs.Include) > 0 && len(attrs.Exclude) > 0 {
		return errors.New("output::record::attributes: include and exclude cannot both be set")
	}

	return nil
}

// keep returns a function that reports whether the attribute with the given key is written,
// or nil when every attribute is written.
func (cfg AttributesOutputConfig) keep() func(string) bool {
	switch {
	case !cfg.Enabled:
		return func(string) bool { return false }
	case len(cfg.Include) > 0:
		return func(k string) bool { return slices.Contains(cfg.Include, k) }
	case len(cfg.Exclude) > 0:
		return func(k string) bool { return !slices.Contains(cfg.Exclude, k) }
	default:
		return nil
	}
}
