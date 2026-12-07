// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logging_test

import (
	"maps"
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/hashicorp/terraform-plugin-log/internal/logging"
)

const testLogMsg = "System FOO has caused error BAR because of incorrectly configured BAZ"

func TestShouldOmit(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		lOpts          logging.LoggerOpts
		msg            string
		fieldMaps      []map[string]interface{}
		expectedToOmit bool
	}{
		"empty-opts": {
			lOpts: logging.LoggerOpts{},
			msg:   testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: false,
		},
		"omit-log-by-key": {
			lOpts: logging.LoggerOpts{
				OmitLogWithFieldKeys: []string{"k2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: true,
		},
		"no-omit-log-by-key-if-case-mismatches": {
			lOpts: logging.LoggerOpts{
				OmitLogWithFieldKeys: []string{"K2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: false,
		},
		"do-not-omit-log-by-key": {
			lOpts: logging.LoggerOpts{
				OmitLogWithFieldKeys: []string{"k3"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: false,
		},
		"omit-log-matching-regexp-case-insensitive": {
			lOpts: logging.LoggerOpts{
				OmitLogWithMessageRegexes: []*regexp.Regexp{regexp.MustCompile("(?i)(foo|bar)")},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: true,
		},
		"do-not-omit-log-matching-regexp-case-sensitive": {
			lOpts: logging.LoggerOpts{
				OmitLogWithMessageRegexes: []*regexp.Regexp{regexp.MustCompile("(foo|bar)")},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedToOmit: false,
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.lOpts.ShouldOmit(&testCase.msg, testCase.fieldMaps...)

			if got != testCase.expectedToOmit {
				t.Errorf("expected ShouldOmit to return %t, got %t", testCase.expectedToOmit, got)
			}
		})
	}
}

func TestApplyMask(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		lOpts             logging.LoggerOpts
		msg               string
		fieldMaps         []map[string]interface{}
		expectedMsg       string
		expectedFieldMaps []map[string]interface{}
	}{
		"empty-opts": {
			lOpts: logging.LoggerOpts{},
			msg:   testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of incorrectly configured BAZ",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
		},
		"mask-log-by-key": {
			lOpts: logging.LoggerOpts{
				MaskFieldValuesWithFieldKeys: []string{"k2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of incorrectly configured BAZ",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "***",
				},
			},
		},
		"no-mask-log-by-key-if-case-mismatches": {
			lOpts: logging.LoggerOpts{
				MaskFieldValuesWithFieldKeys: []string{"K2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of incorrectly configured BAZ",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
		},
		"mask-log-matching-regexp-case-insensitive": {
			lOpts: logging.LoggerOpts{
				MaskMessageRegexes: []*regexp.Regexp{regexp.MustCompile("(?i)(foo|bar)")},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System *** has caused error *** because of incorrectly configured BAZ",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
		},
		"mask-log-matching-regexp-case-sensitive": {
			lOpts: logging.LoggerOpts{
				MaskMessageRegexes: []*regexp.Regexp{regexp.MustCompile("incorrectly configured BAZ")},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of ***",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
		},
		"mask-log-and-fields-matching-regexp": {
			lOpts: logging.LoggerOpts{
				MaskMessageRegexes: []*regexp.Regexp{
					regexp.MustCompile("incorrectly configured BAZ"),
				},
				MaskAllFieldValuesRegexes: []*regexp.Regexp{
					regexp.MustCompile("v1|v2"),
				},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1 with some extra text",
					"k2": "v2 with more extra text",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of ***",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "*** with some extra text",
					"k2": "*** with more extra text",
				},
			},
		},
		"mask-log-and-fields-matching-strings": {
			lOpts: logging.LoggerOpts{
				MaskMessageStrings:        []string{"FOO", "BAR", "BAZ"},
				MaskAllFieldValuesStrings: []string{"v1", "v2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1 with some extra text",
					"k2": "v2 with more extra text",
				},
			},
			expectedMsg: "System *** has caused error *** because of incorrectly configured ***",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "*** with some extra text",
					"k2": "*** with more extra text",
				},
			},
		},
		"mask-log-by-key-and-matching-regexp": {
			lOpts: logging.LoggerOpts{
				MaskMessageRegexes:           []*regexp.Regexp{regexp.MustCompile("incorrectly configured BAZ")},
				MaskFieldValuesWithFieldKeys: []string{"k1", "k2"},
			},
			msg: testLogMsg,
			fieldMaps: []map[string]interface{}{
				{
					"k1": "v1",
					"k2": "v2",
				},
			},
			expectedMsg: "System FOO has caused error BAR because of ***",
			expectedFieldMaps: []map[string]interface{}{
				{
					"k1": "***",
					"k2": "***",
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testCase.lOpts.ApplyMask(&testCase.msg, testCase.fieldMaps...)

			if diff := cmp.Diff(testCase.msg, testCase.expectedMsg); diff != "" {
				t.Errorf("unexpected difference detected in log message: %s", diff)
			}

			if diff := cmp.Diff(testCase.fieldMaps, testCase.expectedFieldMaps); diff != "" {
				t.Errorf("unexpected difference detected in log arguments: %s", diff)
			}
		})
	}
}

// Reference: https://github.com/hashicorp/terraform-plugin-log/issues/246
func TestOmitOrMask(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		lOpts            logging.LoggerOpts
		additionalFields map[string]interface{}
		expectedFields   map[string]interface{}
	}{
		"mask-field-values-with-field-keys": {
			lOpts: logging.LoggerOpts{
				Fields: map[string]interface{}{
					"k1": "v1",
					"k2": "v2",
				},
				MaskFieldValuesWithFieldKeys: []string{"k1", "k3"},
			},
			additionalFields: map[string]interface{}{
				"k3": "v3",
			},
			expectedFields: map[string]interface{}{
				"k1": "***",
				"k2": "v2",
				"k3": "***",
			},
		},
		"mask-all-field-values-regexes": {
			lOpts: logging.LoggerOpts{
				Fields: map[string]interface{}{
					"k1": "v1",
					"k2": "v2",
				},
				MaskAllFieldValuesRegexes: []*regexp.Regexp{
					regexp.MustCompile("v1|v3"),
				},
			},
			additionalFields: map[string]interface{}{
				"k3": "v3",
			},
			expectedFields: map[string]interface{}{
				"k1": "***",
				"k2": "v2",
				"k3": "***",
			},
		},
		"mask-all-field-values-strings": {
			lOpts: logging.LoggerOpts{
				Fields: map[string]interface{}{
					"k1": "v1",
					"k2": "v2",
				},
				MaskAllFieldValuesStrings: []string{"v1", "v3"},
			},
			additionalFields: map[string]interface{}{
				"k3": "v3",
			},
			expectedFields: map[string]interface{}{
				"k1": "***",
				"k2": "v2",
				"k3": "***",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// All log calls that use the same context share the logger
			// fields, so masking must not change them.
			expectedLoggerFields := maps.Clone(testCase.lOpts.Fields)
			expectedAdditionalFields := maps.Clone(testCase.additionalFields)
			msg := testLogMsg

			gotArgs, gotOmit := logging.OmitOrMask(testCase.lOpts, &msg, []map[string]interface{}{testCase.additionalFields})

			if gotOmit {
				t.Fatal("unexpected log omission")
			}

			gotFields := make(map[string]interface{}, len(gotArgs)/2)

			for i := 0; i+1 < len(gotArgs); i += 2 {
				key, ok := gotArgs[i].(string)

				if !ok {
					t.Fatalf("expected string key, got: %T", gotArgs[i])
				}

				gotFields[key] = gotArgs[i+1]
			}

			if diff := cmp.Diff(gotFields, testCase.expectedFields); diff != "" {
				t.Errorf("unexpected difference detected in log arguments: %s", diff)
			}

			if diff := cmp.Diff(testCase.lOpts.Fields, expectedLoggerFields); diff != "" {
				t.Errorf("unexpected difference detected in logger fields: %s", diff)
			}

			if diff := cmp.Diff(testCase.additionalFields, expectedAdditionalFields); diff != "" {
				t.Errorf("unexpected difference detected in additional fields: %s", diff)
			}
		})
	}
}
