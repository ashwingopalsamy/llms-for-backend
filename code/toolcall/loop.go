package toolcall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Role is who wrote a message.
type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is one turn. An assistant turn carries prose and calls; a user
// turn after a call carries the results.
type Message struct {
	Role    Role
	Text    string
	Calls   []Call
	Results []Result
}

// Result is what the runtime sends back for one call. IsError tells the
// model the call failed, so it can correct itself on the next turn.
type Result struct {
	CallID  string
	Content string
	IsError bool
}

// Model produces the next assistant message given the conversation so far.
// A hosted LLM, a local one and a scripted test double all fit here.
type Model interface {
	Next(ctx context.Context, tools []Tool, history []Message) (Message, error)
}

// Tool is an ordinary Go function plus a description the model can read.
type Tool struct {
	Name        string
	Description string
	Required    []string // argument names that must be present
	Run         func(ctx context.Context, input json.RawMessage) (string, error)
}

// ErrTurnBudget means the model kept calling tools past the limit.
var ErrTurnBudget = errors.New("turn budget exhausted")

// Run is the whole agent: ask the model, run what it asks for, append the
// results, repeat until it answers without calling anything.
func Run(ctx context.Context, m Model, tools []Tool, prompt string, maxTurns int) (string, []Message, error) {
	byName := map[string]Tool{}
	for _, t := range tools {
		byName[t.Name] = t
	}
	history := []Message{{Role: User, Text: prompt}}
	for range maxTurns {
		msg, err := m.Next(ctx, tools, history)
		if err != nil {
			return "", history, err
		}
		history = append(history, msg)
		if len(msg.Calls) == 0 {
			return msg.Text, history, nil
		}
		results := make([]Result, 0, len(msg.Calls))
		for _, c := range msg.Calls {
			results = append(results, execute(ctx, byName, c))
		}
		history = append(history, Message{Role: User, Results: results})
	}
	return "", history, ErrTurnBudget
}

// execute never returns a Go error. Every failure becomes a result the
// model can read, because the model is the one that has to decide what to
// do about it.
func execute(ctx context.Context, byName map[string]Tool, c Call) Result {
	t, ok := byName[c.Name]
	if !ok {
		return Result{CallID: c.ID, Content: fmt.Sprintf("unknown tool %q", c.Name), IsError: true}
	}
	var args map[string]any
	if err := json.Unmarshal(c.Input, &args); err != nil {
		return Result{CallID: c.ID, Content: "input is not a JSON object", IsError: true}
	}
	for _, r := range t.Required {
		if _, ok := args[r]; !ok {
			return Result{CallID: c.ID, Content: fmt.Sprintf("missing required argument %q", r), IsError: true}
		}
	}
	out, err := t.Run(ctx, c.Input)
	if err != nil {
		return Result{CallID: c.ID, Content: err.Error(), IsError: true}
	}
	return Result{CallID: c.ID, Content: out}
}
