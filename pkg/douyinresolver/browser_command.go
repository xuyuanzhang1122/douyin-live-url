package douyinresolver

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

type CommandBrowserResolver struct {
	Command string
	Args    []string
}

func (r CommandBrowserResolver) Resolve(ctx context.Context, targetURL string) (*BrowserResult, error) {
	if r.Command == "" {
		return nil, ErrBrowserUnavailable
	}
	args := append([]string{}, r.Args...)
	args = append(args, targetURL)
	cmd := exec.CommandContext(ctx, r.Command, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("browser command failed: %w", err)
	}
	var result BrowserResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("browser command must output JSON with final_url/html fields: %w", err)
	}
	return &result, nil
}
