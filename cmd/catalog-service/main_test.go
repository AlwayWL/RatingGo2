package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStartupReportsConfigAndDatabaseErrors(test *testing.T) {
	test.Chdir("../..")
	require.ErrorContains(test, run(test.Context(), "missing-config.yaml"), "read config")
	ctx, cancel := context.WithCancel(test.Context())
	cancel()
	require.ErrorContains(test, run(ctx, ""), "init catalog tables")
}
