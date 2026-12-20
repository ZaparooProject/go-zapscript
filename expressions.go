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

package zapscript

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/expr-lang/expr"
)

type ExprEnvDevice struct {
	Hostname string `expr:"hostname" json:"hostname"`
	OS       string `expr:"os" json:"os"`
	Arch     string `expr:"arch" json:"arch"`
}

type ExprEnvLastScanned struct {
	// Traits holds what the reader identified about the scanned object, such
	// as a toy-to-life figure, by key. A key the token does not have reads as
	// nil. An expression can only insert a string, bool, int, int64 or float64
	// trait into an argument; any other type is an error there.
	Traits map[string]any `expr:"traits" json:"traits,omitempty"`
	ID     string         `expr:"id" json:"id"`
	Value  string         `expr:"value" json:"value"`
	Data   string         `expr:"data" json:"data"`
}

//nolint:tagliatelle // JSON uses snake_case to match expression env naming
type ExprEnvActiveMedia struct {
	LauncherID string `expr:"launcher_id" json:"launcher_id"`
	SystemID   string `expr:"system_id" json:"system_id"`
	SystemName string `expr:"system_name" json:"system_name"`
	Path       string `expr:"path" json:"path"`
	Name       string `expr:"name" json:"name"`
}

// ExprEnvScanned represents the token currently being processed.
type ExprEnvScanned struct {
	// Traits holds what the reader identified about the scanned object, such
	// as a toy-to-life figure, by key. A key the token does not have reads as
	// nil. An expression can only insert a string, bool, int, int64 or float64
	// trait into an argument; any other type is an error there.
	Traits map[string]any `expr:"traits" json:"traits,omitempty"`
	ID     string         `expr:"id" json:"id"`
	Value  string         `expr:"value" json:"value"`
	Data   string         `expr:"data" json:"data"`
}

// ExprEnvLaunching represents the media about to launch.
//
//nolint:tagliatelle // JSON uses snake_case to match expression env naming
type ExprEnvLaunching struct {
	Path       string `expr:"path" json:"path"`
	SystemID   string `expr:"system_id" json:"system_id"`
	LauncherID string `expr:"launcher_id" json:"launcher_id"`
}

// ExprEnvHook represents hook context for expression evaluation.
//
//nolint:tagliatelle // JSON uses snake_case to match expression env naming
type ExprEnvHook struct {
	Name           string `expr:"name" json:"name"`
	FirstBootStart bool   `expr:"first_boot_start" json:"first_boot_start"`
}

// ExprEnvClient is the API client a client hook runs for. Name and Version
// come from the product the client reported when it connected, such as
// "Zaparoo-Frontend" and "1.4.0", and are empty when it reported none. Local
// is true when the client is on the same device.
type ExprEnvClient struct {
	Name    string `expr:"name" json:"name"`
	Version string `expr:"version" json:"version"`
	Local   bool   `expr:"local" json:"local"`
}

//nolint:tagliatelle // JSON uses snake_case to match expression env naming
type ArgExprEnv struct {
	// Memory holds the scanned card's memory values by key. A key the card
	// does not hold reads as nil.
	Memory      map[string]any     `expr:"memory" json:"memory,omitempty"`
	ActiveMedia ExprEnvActiveMedia `expr:"active_media" json:"active_media"`
	Device      ExprEnvDevice      `expr:"device" json:"device"`
	LastScanned ExprEnvLastScanned `expr:"last_scanned" json:"last_scanned"`
	Scanned     ExprEnvScanned     `expr:"scanned" json:"scanned,omitempty"`
	Launching   ExprEnvLaunching   `expr:"launching" json:"launching,omitempty"`
	Platform    string             `expr:"platform" json:"platform"`
	Version     string             `expr:"version" json:"version"`
	ScanMode    string             `expr:"scan_mode" json:"scan_mode"`
	Hook        ExprEnvHook        `expr:"hook" json:"hook,omitempty"`
	Client      ExprEnvClient      `expr:"client" json:"client,omitempty"`
	// Now is the current Unix time in seconds, from the device clock.
	Now          int64 `expr:"now" json:"now"`
	MediaPlaying bool  `expr:"media_playing" json:"media_playing"`
	MediaReady   bool  `expr:"media_ready" json:"media_ready"`
}

//nolint:tagliatelle // JSON uses snake_case to match expression env naming
type CustomLauncherExprEnv struct {
	Platform   string        `expr:"platform" json:"platform"`
	Version    string        `expr:"version" json:"version"`
	Device     ExprEnvDevice `expr:"device" json:"device"`
	MediaPath  string        `expr:"media_path" json:"media_path"`
	Action     string        `expr:"action" json:"action"`
	InstallDir string        `expr:"install_dir" json:"install_dir"`
	ServerURL  string        `expr:"server_url" json:"server_url"`
	SystemID   string        `expr:"system_id" json:"system_id"`
	LauncherID string        `expr:"launcher_id" json:"launcher_id"`
}

func (sr *ScriptReader) parseExpression() (string, error) {
	var rawExpr strings.Builder
	_, _ = rawExpr.WriteString(TokExpStart)

	next, err := sr.read()
	switch {
	case err != nil:
		return rawExpr.String(), err
	case next == eof:
		// Nothing was read, so there is nothing to unread.
		return string(SymExpressionStart), nil
	case next != SymExpressionStart:
		if err := sr.unread(); err != nil {
			return rawExpr.String(), err
		}
		return string(SymExpressionStart), nil
	}

	for {
		ch, err := sr.read()
		if err != nil {
			return rawExpr.String(), err
		} else if ch == eof {
			return rawExpr.String(), ErrUnmatchedExpression
		}

		if ch == SymExpressionEnd {
			next, err := sr.peek()
			if err != nil {
				return rawExpr.String(), err
			} else if next == SymExpressionEnd {
				_, _ = rawExpr.WriteString(TokExprEnd)
				err := sr.skip()
				if err != nil {
					return rawExpr.String(), err
				}
				break
			}
		}

		_, _ = rawExpr.WriteRune(ch)
	}

	return rawExpr.String(), nil
}

func (sr *ScriptReader) parsePostExpression() (string, error) {
	var rawExpr strings.Builder
	exprEndToken, _ := utf8.DecodeRuneInString(TokExprEnd)

	for {
		ch, err := sr.read()
		if err != nil {
			return rawExpr.String(), err
		} else if ch == eof {
			return rawExpr.String(), ErrUnmatchedExpression
		}

		if ch == exprEndToken {
			break
		}

		_, _ = rawExpr.WriteRune(ch)
	}

	return rawExpr.String(), nil
}

// ParseExpressions parses and converts expressions in the input string from
// [[...]] formatted expression fields to internal expression token delimiters,
// to be evaluated by the EvalExpressions function. This function ONLY parses
// expression symbols and escape sequences, no other ZapScript syntax.
func (sr *ScriptReader) ParseExpressions() (string, error) {
	// Without an escape sequence or an expression opener there is nothing to
	// rewrite and the output is the input. Almost every argument on a launch
	// path is in that shape, so it is worth not walking it twice.
	if rest := sr.remaining(); !strings.ContainsRune(rest, SymEscapeSeq) &&
		!strings.ContainsRune(rest, SymExpressionStart) {
		sr.consumeAll()
		return rest, nil
	}

	var result strings.Builder

	for {
		ch, err := sr.read()
		if err != nil {
			return result.String(), err
		} else if ch == eof {
			break
		}

		switch ch {
		case SymEscapeSeq:
			next, err := sr.parseEscapeSeq()
			if err != nil {
				return result.String(), err
			}
			_, _ = result.WriteString(next)
			continue
		case SymExpressionStart:
			exprValue, err := sr.parseExpression()
			if err != nil {
				return result.String(), err
			}
			_, _ = result.WriteString(exprValue)
			continue
		default:
			_, _ = result.WriteRune(ch)
			continue
		}
	}

	return result.String(), nil
}

func (sr *ScriptReader) EvalExpressions(exprEnv any) (string, error) {
	exprStartToken, _ := utf8.DecodeRuneInString(TokExpStart)

	// An argument with no expression in it evaluates to itself. Every
	// argument of every command goes through here on the launch path and
	// almost none of them carry an expression.
	if rest := sr.remaining(); !strings.ContainsRune(rest, exprStartToken) {
		sr.consumeAll()
		return rest, nil
	}

	parts := make([]PostArgPart, 0)
	var pending strings.Builder

	flushPending := func() {
		if pending.Len() > 0 {
			parts = append(parts, PostArgPart{
				Value: pending.String(),
				Type:  ArgPartTypeString,
			})
			pending.Reset()
		}
	}

	for {
		ch, err := sr.read()
		if err != nil {
			return "", err
		} else if ch == eof {
			break
		}

		if ch == exprStartToken {
			flushPending()

			exprValue, err := sr.parsePostExpression()
			if err != nil {
				return "", err
			}
			parts = append(parts, PostArgPart{
				Value: exprValue,
				Type:  ArgPartTypeExpression,
			})

			continue
		}
		_, _ = pending.WriteRune(ch)
	}

	flushPending()

	var result strings.Builder
	for _, part := range parts {
		if part.Type == ArgPartTypeExpression {
			output, err := expr.Eval(part.Value, exprEnv)
			if err != nil {
				return "", fmt.Errorf("failed to evaluate expression %q: %w", part.Value, err)
			}

			switch v := output.(type) {
			case string:
				_, _ = result.WriteString(v)
			case bool:
				_, _ = result.WriteString(strconv.FormatBool(v))
			case int:
				_, _ = result.WriteString(strconv.Itoa(v))
			case int64:
				_, _ = result.WriteString(strconv.FormatInt(v, 10))
			case float64:
				_, _ = result.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
			default:
				return "", fmt.Errorf("%w: %v (%T)", ErrBadExpressionReturn, v, v)
			}
		} else {
			_, _ = result.WriteString(part.Value)
		}
	}

	return result.String(), nil
}
