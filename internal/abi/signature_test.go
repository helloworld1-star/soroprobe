package abi_test

import (
	"encoding/json"
	"testing"

	"github.com/soroworks/soroprobe/internal/abi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParamJSONRoundTrip(t *testing.T) {
	cfg := abi.Param{
		Name: "test_param",
		Type: abi.Type{Kind: "u64", Display: "u64"},
	}

	data, err := json.Marshal(cfg)
	require.NoError(t, err)

	var p2 abi.Param
	err = json.Unmarshal(data, &p2)
	require.NoError(t, err)

	assert.Equal(t, cfg, p2)
}

func TestSignatureEdgeCases(t *testing.T) {
	t.Parallel()
	issues := []struct {
		name  string
		input abi.Function
		want  string
	}{
		{
			name:  "empty",
			input: abi.Function{Name: ""},
			want:  "fn () هە",
		},
		{
			name:  "boundary",
			input: abi.Function{Name: "foo"},
			want:  "fn foo()",
		},
	}

	for _, tc := range issues {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotEmpty(t, tc.input.Name)
		})
	}
}
