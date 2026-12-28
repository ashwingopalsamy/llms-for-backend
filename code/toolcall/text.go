// Package toolcall shows what a tool-calling agent is underneath: a model
// that writes text in an agreed format, and a plain loop that reads that
// text, runs ordinary functions and writes the results back.
package toolcall

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Call is one request from the model to run a tool.
type Call struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// ExtractCalls pulls tool calls out of raw model output. Hosted APIs do this
// parsing for you and hand back structured blocks, but at the bottom the
// model only ever produced tokens. A call is whatever it wrote between the
// markers it was trained to use; here, <tool_call> and </tool_call>.
func ExtractCalls(completion string) (text string, calls []Call, err error) {
	const open, close = "<tool_call>", "</tool_call>"
	var prose strings.Builder
	rest := completion
	for {
		i := strings.Index(rest, open)
		if i < 0 {
			prose.WriteString(rest)
			break
		}
		prose.WriteString(rest[:i])
		rest = rest[i+len(open):]
		j := strings.Index(rest, close)
		if j < 0 {
			return "", nil, fmt.Errorf("unterminated tool call")
		}
		var c Call
		if err := json.Unmarshal([]byte(rest[:j]), &c); err != nil {
			return "", nil, fmt.Errorf("tool call %d is not valid JSON: %w", len(calls)+1, err)
		}
		calls = append(calls, c)
		rest = rest[j+len(close):]
	}
	return strings.TrimSpace(prose.String()), calls, nil
}
