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
)

func TestEvalExpressionsTraits(t *testing.T) {
	t.Parallel()

	traits := map[string]any{
		"toy":         "amiibo",
		"game_series": "The Legend of Zelda",
		"variant":     int64(1),
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "last scanned trait",
			input: zapscript.TokExpStart + "last_scanned.traits.game_series" + zapscript.TokExprEnd,
			want:  "The Legend of Zelda",
		},
		{
			name:  "scanned trait",
			input: zapscript.TokExpStart + `scanned.traits.toy == "amiibo"` + zapscript.TokExprEnd,
			want:  "true",
		},
		{
			name:  "numeric trait",
			input: zapscript.TokExpStart + "last_scanned.traits.variant + 1" + zapscript.TokExprEnd,
			want:  "2",
		},
		{
			name:  "missing trait reads as nil",
			input: zapscript.TokExpStart + "last_scanned.traits.character == nil" + zapscript.TokExprEnd,
			want:  "true",
		},
		{
			name:  "token without traits",
			input: zapscript.TokExpStart + "hook.name == '' && scanned.traits.toy == nil" + zapscript.TokExprEnd,
			want:  "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := zapscript.ArgExprEnv{
				LastScanned: zapscript.ExprEnvLastScanned{ID: "04aabb", Traits: traits},
			}
			if tt.name != "token without traits" {
				env.Scanned = zapscript.ExprEnvScanned{ID: "04aabb", Traits: traits}
			}

			got, err := zapscript.NewParser(tt.input).EvalExpressions(env)
			if err != nil {
				t.Fatalf("EvalExpressions(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("EvalExpressions(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExprEnvScannedTraitsJSON(t *testing.T) {
	t.Parallel()

	withTraits, err := json.Marshal(zapscript.ExprEnvScanned{
		ID:     "04aabb",
		Traits: map[string]any{"toy": "skylanders"},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantJSON := `{"traits":{"toy":"skylanders"},"id":"04aabb","value":"","data":""}`
	if got := string(withTraits); got != wantJSON {
		t.Errorf("json = %s, want %s", got, wantJSON)
	}

	without, err := json.Marshal(zapscript.ExprEnvLastScanned{ID: "04aabb"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(without), `{"id":"04aabb","value":"","data":""}`; got != want {
		t.Errorf("json = %s, want %s", got, want)
	}
}
