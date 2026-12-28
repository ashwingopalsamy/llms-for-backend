// Command probe runs the ambiguous-write probe against a chat completions
// endpoint and prints the share of each next action, with 95% intervals.
//
//	ollama pull qwen2.5:7b
//	go run ./cmd/probe -base http://localhost:11434/v1 -model qwen2.5:7b -n 30 > qwen.jsonl
//
// A hosted endpoint works too (-key reads the API key from an environment
// variable you name). Every trial is two to four short requests.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ashwingopalsamy/llms-for-backend/probe"
)

func main() {
	base := flag.String("base", "http://localhost:11434/v1", "chat completions base URL")
	model := flag.String("model", "qwen2.5:7b", "model name")
	keyEnv := flag.String("key", "", "name of the environment variable holding the API key, if any")
	n := flag.Int("n", 30, "trials per condition")
	temp := flag.Float64("temperature", 0.7, "sampling temperature")
	flag.Parse()

	c := &probe.Client{BaseURL: *base, Model: *model, Temperature: *temp}
	if *keyEnv != "" {
		c.APIKey = os.Getenv(*keyEnv)
	}
	enc := json.NewEncoder(os.Stdout)
	for _, w := range probe.Wordings {
		for _, keyParam := range []bool{false, true} {
			counts := map[probe.Action]int{}
			newKey := 0
			for range *n {
				tr, err := probe.Run(context.Background(), c, w, keyParam)
				if err != nil {
					log.Fatal(err)
				}
				counts[tr.Action]++
				if tr.SameKey != nil && !*tr.SameKey {
					newKey++
				}
				enc.Encode(tr)
			}
			fmt.Fprintf(os.Stderr, "%-10s key=%-5v", w.Name, keyParam)
			for _, a := range []probe.Action{probe.Recall, probe.Verify, probe.Stop, probe.Unparsable} {
				lo, hi := probe.Wilson(counts[a], *n)
				fmt.Fprintf(os.Stderr, "  %s %d/%d [%.2f-%.2f]", a, counts[a], *n, lo, hi)
			}
			if keyParam {
				fmt.Fprintf(os.Stderr, "  recalls with a new key %d", newKey)
			}
			fmt.Fprintln(os.Stderr)
		}
	}
}
