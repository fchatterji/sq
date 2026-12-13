package cli_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/neilotoole/sq/cli/testrun"
	"github.com/neilotoole/sq/libsq/core/errz"
)

// TestCmdDiff_UsageErrorExitCode verifies that a usage error (an unknown
// flag, or the wrong number of args) exits 2, not 1. Exit code 1 means
// "inputs differ".
func TestCmdDiff_UsageErrorExitCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
	}{
		{name: "unknown_flag", args: []string{"diff", "--bogus", "@a", "@b"}},
		{name: "too_few_args", args: []string{"diff", "@a"}},
		{name: "too_many_args", args: []string{"diff", "@a", "@b", "@c"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := testrun.New(t.Context(), t, nil).Exec(tc.args...)
			require.Error(t, err)
			require.Equal(t, 2, errz.ExitCode(err))
		})
	}
}
