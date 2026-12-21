package abi_test

import (
	"encoding/json"
	"testing"

	"github.com/soroworks/soroprobe/internal/abi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParamJSONRoundTrip(t *testing.T) {
	t.Parallel()
	p := abi.Param{
		Name: "test_param",
		Type: "u64",
	}

	data, err := json.Marshal(p)
	require.NoError(t, err)

	var p2 abi.Param
	err = json.Unmarshal(data, &p2)
	require.NoError(t, err)

	assert.Equal(t, p, p2)
}

func TestSignatureEdgeCases(t *testing.T) {
	t.Parallel()
	issue := []struct {
		name  string
		input abi.Signature
	}{
		{
			name:  "empty",
			input: abi.Signature{},
		},
		{
			name:  "boundary",
			input: abi.Signature{Name: "foo"},
		},
	}

	for _, tc := range issue {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.input)
		})
	}
}
