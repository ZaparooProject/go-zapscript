// Copyright 2026 The Zaparoo Project Contributors.
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package zapscript_test

import (
	"encoding/json"
	"testing"

	"github.com/ZaparooProject/go-zapscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvalExpressionsClient(t *testing.T) {
	t.Parallel()

	frontend := zapscript.ExprEnvClient{Name: "Zaparoo-Frontend", Version: "1.4.0", Local: true}

	tests := []struct {
		name   string
		input  string
		want   string
		client zapscript.ExprEnvClient
	}{
		{
			name:   "client name matches",
			input:  zapscript.TokExpStart + `client.name == "Zaparoo-Frontend"` + zapscript.TokExprEnd,
			client: frontend,
			want:   "true",
		},
		{
			name:   "client version",
			input:  zapscript.TokExpStart + "client.version" + zapscript.TokExprEnd,
			client: frontend,
			want:   "1.4.0",
		},
		{
			name:   "client local",
			input:  zapscript.TokExpStart + "client.local" + zapscript.TokExprEnd,
			client: frontend,
			want:   "true",
		},
		{
			name:   "other client does not match",
			input:  zapscript.TokExpStart + `client.name == "Zaparoo-Frontend"` + zapscript.TokExprEnd,
			client: zapscript.ExprEnvClient{Name: "Zaparoo-Core", Version: "2.18.0", Local: true},
			want:   "false",
		},
		{
			name:  "no client reads as empty",
			input: zapscript.TokExpStart + `client.name == "" && !client.local` + zapscript.TokExprEnd,
			want:  "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := zapscript.ArgExprEnv{Client: tt.client}
			got, err := zapscript.NewParser(tt.input).EvalExpressions(env)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestExprEnvClient_JSONSerialization(t *testing.T) {
	t.Parallel()

	env := zapscript.ArgExprEnv{
		Client: zapscript.ExprEnvClient{Name: "Zaparoo-Frontend", Version: "1.4.0", Local: true},
	}

	jsonBytes, err := json.Marshal(env)
	require.NoError(t, err)

	var decoded struct {
		Client map[string]any `json:"client"`
	}
	require.NoError(t, json.Unmarshal(jsonBytes, &decoded))
	assert.Equal(t, map[string]any{
		"name":    "Zaparoo-Frontend",
		"version": "1.4.0",
		"local":   true,
	}, decoded.Client)
}
