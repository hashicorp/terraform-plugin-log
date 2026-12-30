// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package tflog_test

import (
	"context"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-log/internal/logging"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type shortCircuitLogger struct {
	hclog.Logger

	traceCalled bool
	debugCalled bool
	infoCalled  bool
	warnCalled  bool
	errorCalled bool
}

func (l *shortCircuitLogger) IsTrace() bool { return false }
func (l *shortCircuitLogger) IsDebug() bool { return false }
func (l *shortCircuitLogger) IsInfo() bool  { return false }
func (l *shortCircuitLogger) IsWarn() bool  { return false }
func (l *shortCircuitLogger) IsError() bool { return false }

func (l *shortCircuitLogger) Trace(string, ...any) { l.traceCalled = true }
func (l *shortCircuitLogger) Debug(string, ...any) { l.debugCalled = true }
func (l *shortCircuitLogger) Info(string, ...any)  { l.infoCalled = true }
func (l *shortCircuitLogger) Warn(string, ...any)  { l.warnCalled = true }
func (l *shortCircuitLogger) Error(string, ...any) { l.errorCalled = true }

type countingContext struct {
	context.Context
	valueCalls int
}

func (c *countingContext) Value(key any) any {
	c.valueCalls++
	return c.Context.Value(key)
}

func TestRootLogFunctionsShortCircuitDisabledLevels(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		log    func(context.Context, string, ...map[string]any)
		called func(*shortCircuitLogger) bool
	}{
		"trace": {
			log:    tflog.Trace,
			called: func(l *shortCircuitLogger) bool { return l.traceCalled },
		},
		"debug": {
			log:    tflog.Debug,
			called: func(l *shortCircuitLogger) bool { return l.debugCalled },
		},
		"info": {
			log:    tflog.Info,
			called: func(l *shortCircuitLogger) bool { return l.infoCalled },
		},
		"warn": {
			log:    tflog.Warn,
			called: func(l *shortCircuitLogger) bool { return l.warnCalled },
		},
		"error": {
			log:    tflog.Error,
			called: func(l *shortCircuitLogger) bool { return l.errorCalled },
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			logger := &shortCircuitLogger{}
			ctx := &countingContext{
				Context: logging.SetProviderRootLogger(context.Background(), logger),
			}

			testCase.log(ctx, "test message")

			if testCase.called(logger) {
				t.Fatal("expected log call to be skipped when the level is disabled")
			}

			if ctx.valueCalls != 1 {
				t.Fatalf("expected 1 context value lookup, got %d", ctx.valueCalls)
			}
		})
	}
}

func TestSubsystemLogFunctionsShortCircuitDisabledLevels(t *testing.T) {
	t.Parallel()

	const subsystem = "test"

	testCases := map[string]struct {
		log    func(context.Context, string, string, ...map[string]any)
		called func(*shortCircuitLogger) bool
	}{
		"trace": {
			log:    tflog.SubsystemTrace,
			called: func(l *shortCircuitLogger) bool { return l.traceCalled },
		},
		"debug": {
			log:    tflog.SubsystemDebug,
			called: func(l *shortCircuitLogger) bool { return l.debugCalled },
		},
		"info": {
			log:    tflog.SubsystemInfo,
			called: func(l *shortCircuitLogger) bool { return l.infoCalled },
		},
		"warn": {
			log:    tflog.SubsystemWarn,
			called: func(l *shortCircuitLogger) bool { return l.warnCalled },
		},
		"error": {
			log:    tflog.SubsystemError,
			called: func(l *shortCircuitLogger) bool { return l.errorCalled },
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			logger := &shortCircuitLogger{}
			ctx := &countingContext{
				Context: logging.SetProviderSubsystemLogger(context.Background(), subsystem, logger),
			}

			testCase.log(ctx, subsystem, "test message")

			if testCase.called(logger) {
				t.Fatal("expected log call to be skipped when the level is disabled")
			}

			if ctx.valueCalls != 1 {
				t.Fatalf("expected 1 context value lookup, got %d", ctx.valueCalls)
			}
		})
	}
}
