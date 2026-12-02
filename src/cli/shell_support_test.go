package cli

import (
	"testing"

	"github.com/po1o/prompto/src/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveInitShellUsesExplicitValue(t *testing.T) {
	t.Setenv("PROMPTO_SHELL", "")

	sh, err := resolveInitShell("Fish")
	require.NoError(t, err)
	assert.Equal(t, shell.FISH, sh)
}

func TestResolveInitShellRejectsPowerShell(t *testing.T) {
	t.Setenv("PROMPTO_SHELL", "")

	for _, sh := range []string{"pwsh", "powershell"} {
		_, err := resolveInitShell(sh)
		require.Error(t, err, sh)
		assert.Contains(t, err.Error(), "supported: bash, zsh, fish")
	}
}

func TestResolveInitShellUsesPromptoShellEnvWhenNoArg(t *testing.T) {
	t.Setenv("PROMPTO_SHELL", shell.ZSH)

	sh, err := resolveInitShell("")
	require.NoError(t, err)
	assert.Equal(t, shell.ZSH, sh)
}

func TestResolveInitShellRejectsUnsupportedDetectedShell(t *testing.T) {
	t.Setenv("PROMPTO_SHELL", "nu")

	_, err := resolveInitShell("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `detected "nu"`)
}
