package mtypes

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCredentialMarshalRequiredFields(t *testing.T) {
	data, err := json.Marshal(Credential{})
	require.NoError(t, err)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(data, &fields))
	require.Subset(t, fields, map[string]any{"mailbox": "", "size_bytes": nil, "is_disabled": false})
	require.NotContains(t, fields, "disabled_reason")
}
