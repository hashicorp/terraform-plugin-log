// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logging_test

import (
	"context"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-log/internal/logging"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-log/tfsdklog"
)

func TestProviderSubsystemLoggerKeyDoesNotCollideWithRootLoggerOpts(t *testing.T) {
	t.Parallel()

	ctx := logging.SetProviderRootLogger(context.Background(), hclog.New(&hclog.LoggerOptions{Output: io.Discard}))
	ctx = tflog.SetField(ctx, "key", "value")
	ctx = tflog.MaskMessageStrings(ctx, "secret")

	// This subsystem name previously matched the provider root LoggerOpts
	// context key, replacing the masking configuration with a logger.
	ctx = tflog.NewSubsystem(ctx, "tf-logger-opts")

	got := logging.GetProviderRootTFLoggerOpts(ctx)

	if diff := cmp.Diff(map[string]interface{}{"key": "value"}, got.Fields); diff != "" {
		t.Errorf("unexpected fields: %s", diff)
	}

	if diff := cmp.Diff([]string{"secret"}, got.MaskMessageStrings); diff != "" {
		t.Errorf("unexpected message masking strings: %s", diff)
	}
}

func TestProviderSubsystemLoggerKeyDoesNotCollideWithSubsystemLoggerOpts(t *testing.T) {
	t.Parallel()

	ctx := logging.SetProviderRootLogger(context.Background(), hclog.New(&hclog.LoggerOptions{Output: io.Discard}))
	ctx = tflog.NewSubsystem(ctx, "foo")
	ctx = tflog.SubsystemSetField(ctx, "foo", "key", "value")
	ctx = tflog.SubsystemMaskMessageStrings(ctx, "foo", "secret")

	// This subsystem name previously matched the LoggerOpts context key for
	// the "foo" subsystem.
	ctx = tflog.NewSubsystem(ctx, "foo.tf-logger-opts")

	got := logging.GetProviderSubsystemTFLoggerOpts(ctx, "foo")

	if diff := cmp.Diff(map[string]interface{}{"key": "value"}, got.Fields); diff != "" {
		t.Errorf("unexpected fields: %s", diff)
	}

	if diff := cmp.Diff([]string{"secret"}, got.MaskMessageStrings); diff != "" {
		t.Errorf("unexpected message masking strings: %s", diff)
	}
}

func TestSDKSubsystemLoggerKeyDoesNotCollideWithRootLoggerOpts(t *testing.T) {
	t.Parallel()

	ctx := logging.SetSDKRootLogger(context.Background(), hclog.New(&hclog.LoggerOptions{Output: io.Discard}))
	ctx = tfsdklog.SetField(ctx, "key", "value")
	ctx = tfsdklog.MaskMessageStrings(ctx, "secret")

	// This subsystem name previously matched the SDK root LoggerOpts context
	// key, replacing the masking configuration with a logger.
	ctx = tfsdklog.NewSubsystem(ctx, "tf-logger-opts")

	got := logging.GetSDKRootTFLoggerOpts(ctx)

	if diff := cmp.Diff(map[string]interface{}{"key": "value"}, got.Fields); diff != "" {
		t.Errorf("unexpected fields: %s", diff)
	}

	if diff := cmp.Diff([]string{"secret"}, got.MaskMessageStrings); diff != "" {
		t.Errorf("unexpected message masking strings: %s", diff)
	}
}

func TestSDKSubsystemLoggerKeyDoesNotCollideWithSubsystemLoggerOpts(t *testing.T) {
	t.Parallel()

	ctx := logging.SetSDKRootLogger(context.Background(), hclog.New(&hclog.LoggerOptions{Output: io.Discard}))
	ctx = tfsdklog.NewSubsystem(ctx, "foo")
	ctx = tfsdklog.SubsystemSetField(ctx, "foo", "key", "value")
	ctx = tfsdklog.SubsystemMaskMessageStrings(ctx, "foo", "secret")

	// This subsystem name previously matched the LoggerOpts context key for
	// the "foo" subsystem.
	ctx = tfsdklog.NewSubsystem(ctx, "foo.tf-logger-opts")

	got := logging.GetSDKSubsystemTFLoggerOpts(ctx, "foo")

	if diff := cmp.Diff(map[string]interface{}{"key": "value"}, got.Fields); diff != "" {
		t.Errorf("unexpected fields: %s", diff)
	}

	if diff := cmp.Diff([]string{"secret"}, got.MaskMessageStrings); diff != "" {
		t.Errorf("unexpected message masking strings: %s", diff)
	}
}
