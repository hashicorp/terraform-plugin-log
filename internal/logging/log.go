// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logging

import (
	"io"
	"os"
)

const (
	// DefaultProviderRootLoggerName is the default provider root logger name.
	DefaultProviderRootLoggerName string = "provider"

	// DefaultSDKRootLoggerName is the default SDK root logger name.
	DefaultSDKRootLoggerName string = "sdk"
)

// loggerKey defines context keys for locating loggers in context.Context.
// It is a private struct type so no other packages can collide with these
// keys. The separate kind and name fields keep subsystem keys distinct from
// root logger options, even when a subsystem name contains a key suffix.
type loggerKey struct {
	scope string
	kind  string
	name  string
}

const (
	loggerScopeProvider = "provider"
	loggerScopeSDK      = "sdk"
	loggerScopeSink     = "sink"

	loggerKindRoot        = "root"
	loggerKindRootOptions = "root-options"
	loggerKindSink        = "sink"
	loggerKindSinkOptions = "sink-options"
	loggerKindSubsystem   = "subsystem"

	// TFLoggerOpts is the key kind used for LoggerOpts values stored in a
	// context.Context. Only some LoggerOpts require to be stored this way,
	// while others use the underlying *hclog.LoggerOptions of hclog.Logger.
	TFLoggerOpts = "tf-logger-opts"

	loggerKindSubsystemTFLoggerOpts = "subsystem-" + TFLoggerOpts
)

var (
	// ProviderRootLoggerKey is the loggerKey that will hold the root
	// logger for writing logs from within provider code.
	ProviderRootLoggerKey = loggerKey{scope: loggerScopeProvider, kind: loggerKindRoot}

	// ProviderRootLoggerOptionsKey is the loggerKey that will hold the root
	// logger options when the root provider logger is created. This is to
	// assist creating subsystem loggers, as most options cannot be fetched and
	// a logger does not provide set methods for these options.
	ProviderRootLoggerOptionsKey = loggerKey{scope: loggerScopeProvider, kind: loggerKindRootOptions}

	// SDKRootLoggerKey is the loggerKey that will hold the root logger for
	// writing logs from with SDKs.
	SDKRootLoggerKey = loggerKey{scope: loggerScopeSDK, kind: loggerKindRoot}

	// SDKRootLoggerOptionsKey is the loggerKey that will hold the root
	// logger options when the SDK provider logger is created. This is to
	// assist creating subsystem loggers, as most options cannot be fetched and
	// a logger does not provide set methods for these options.
	SDKRootLoggerOptionsKey = loggerKey{scope: loggerScopeSDK, kind: loggerKindRootOptions}

	// SinkKey is the loggerKey that will hold the logging sink used for
	// test frameworks.
	SinkKey = loggerKey{scope: loggerScopeSink, kind: loggerKindSink}

	// SinkOptionsKey is the loggerKey that will hold the sink
	// logger options when the SDK provider logger is created. This is to
	// assist creating subsystem loggers, as most options cannot be fetched and
	// a logger does not provide set methods for these options.
	SinkOptionsKey = loggerKey{scope: loggerScopeSink, kind: loggerKindSinkOptions}
)

// providerSubsystemLoggerKey is the loggerKey that will hold the subsystem logger
// for writing logs from within a provider subsystem.
func providerSubsystemLoggerKey(subsystem string) loggerKey {
	return loggerKey{scope: loggerScopeProvider, kind: loggerKindSubsystem, name: subsystem}
}

// providerRootTFLoggerOptsKey is the loggerKey that will hold
// the LoggerOpts of the provider.
func providerRootTFLoggerOptsKey() loggerKey {
	return loggerKey{scope: loggerScopeProvider, kind: TFLoggerOpts}
}

// providerSubsystemTFLoggerOptsKey is the loggerKey that will hold
// the LoggerOpts of a provider subsystem.
func providerSubsystemTFLoggerOptsKey(subsystem string) loggerKey {
	return loggerKey{scope: loggerScopeProvider, kind: loggerKindSubsystemTFLoggerOpts, name: subsystem}
}

// sdkSubsystemLoggerKey is the loggerKey that will hold the subsystem logger
// for writing logs from within an SDK subsystem.
func sdkSubsystemLoggerKey(subsystem string) loggerKey {
	return loggerKey{scope: loggerScopeSDK, kind: loggerKindSubsystem, name: subsystem}
}

// sdkRootTFLoggerOptsKey is the loggerKey that will hold
// the LoggerOpts of the SDK.
func sdkRootTFLoggerOptsKey() loggerKey {
	return loggerKey{scope: loggerScopeSDK, kind: TFLoggerOpts}
}

// sdkSubsystemTFLoggerOptsKey is the loggerKey that will hold
// the LoggerOpts of an SDK subsystem.
func sdkSubsystemTFLoggerOptsKey(subsystem string) loggerKey {
	return loggerKey{scope: loggerScopeSDK, kind: loggerKindSubsystemTFLoggerOpts, name: subsystem}
}

var (
	// Stderr caches the original os.Stderr when the process is started.
	//
	// When go-plugin.Serve is called, it overwrites our os.Stderr with a
	// gRPC stream which Terraform ignores. This tends to be before our
	// loggers get set up, as go-plugin has no way to pass in a base
	// context, and our loggers are passed around via contexts. This leaves
	// our loggers writing to an output that is never read by anything,
	// meaning the logs get blackholed. This isn't ideal, for log output,
	// so this is our workaround: we copy stderr on init, before Serve can
	// be called, and offer an option to write to that instead of the
	// os.Stderr available at runtime.
	//
	// Ideally, this is a short-term fix until Terraform starts reading
	// from go-plugin's gRPC-streamed stderr channel, but for the moment it
	// works.
	Stderr io.Writer
)

func init() {
	Stderr = os.Stderr
}
