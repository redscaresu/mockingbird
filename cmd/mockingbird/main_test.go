package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_RequiresInputAndOutput(t *testing.T) {
	t.Run("missing all inputs", func(t *testing.T) {
		err := run("", "", "", "/tmp/out")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "at least one of --from-openapi, --from-har, --from-sdk is required")
	})

	t.Run("missing out", func(t *testing.T) {
		err := run("spec.yaml", "", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "--out is required")
	})
}

func TestRun_NotYetImplementedPerModality(t *testing.T) {
	cases := map[string]struct {
		openAPI, har, sdk string
		wantContains      string
	}{
		"openapi pending S2": {openAPI: "spec.yaml", wantContains: "S2"},
		"har pending S6":     {har: "capture.har", wantContains: "S6"},
		"sdk pending S7":     {sdk: "./vendor", wantContains: "S7"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := run(tc.openAPI, tc.har, tc.sdk, "/tmp/out")
			require.Error(t, err)
			assert.Contains(t, err.Error(), "not yet implemented")
			assert.Contains(t, err.Error(), tc.wantContains)
		})
	}
}
