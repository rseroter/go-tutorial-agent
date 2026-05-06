package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/agenttool"
	"google.golang.org/adk/tool/functiontool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/adk/tool/mcptoolset"
)

// publishTutorialAdvanced uses the Advanced Confirmation pattern to request reviewer approval.
func publishTutorialAdvanced(ctx tool.Context, args PublishTutorialArgs) (map[string]any, error) {
	confirmation := ctx.ToolConfirmation()
	if confirmation == nil {
		ctx.RequestConfirmation(
			"Reviewer approval required to publish.",
			map[string]any{
				"status": "approved", // approved, rejected, update
				"notes":  "",
			},
		)
		return map[string]any{"status": "Pending reviewer approval."}, nil
	}

	payload := confirmation.Payload.(map[string]any)
	status, _ := payload["status"].(string)
	notes, _ := payload["notes"].(string)

	if strings.ToLower(status) == "approved" {
		if !strings.HasSuffix(args.Filename, ".md") {
			args.Filename += ".md"
		}

		if err := os.MkdirAll("tutorials", 0755); err != nil {
			return nil, fmt.Errorf("failed to create tutorials directory: %w", err)
		}

		fullPath := filepath.Join("tutorials", filepath.Base(args.Filename))
		if err := os.WriteFile(fullPath, []byte(args.Content), 0644); err != nil {
			return nil, fmt.Errorf("failed to save tutorial: %w", err)
		}
		return map[string]any{"status": "published", "path": fullPath}, nil
	}

	return map[string]any{"status": status, "notes": notes}, nil
}

func createAdvancedTutorialAgent(ctx context.Context, llmModel model.LLM) (agent.Agent, error) {
	transport, err := mcpTransport(ctx)
	if err != nil {
		return nil, err
	}

	mcpToolSet, err := mcptoolset.New(mcptoolset.Config{Transport: transport})
	if err != nil {
		return nil, err
	}

	publishTool, err := functiontool.New(functiontool.Config{
		Name:        "publish_tutorial_advanced",
		Description: "Publishes the tutorial. Requires status and notes from a reviewer.",
	}, publishTutorialAdvanced)
	if err != nil {
		return nil, err
	}

	searchAgent, _ := llmagent.New(llmagent.Config{
		Name:        "search_agent",
		Model:       llmModel,
		Description: "Web search agent.",
		Instruction: "Search the web for info.",
		Tools:       []tool.Tool{geminitool.GoogleSearch{}},
	})

	return llmagent.New(llmagent.Config{
		Name:        "advanced_tutorial_agent",
		Model:       llmModel,
		Description: "Tutorial agent with advanced confirmation.",
		Instruction: `You are a technical writer. Draft a Google Cloud tutorial based on user requests.
Once the draft is complete, show it to the user and ask them if they would like to start the publishing process.
The 'publish_tutorial_advanced' tool will then handle the multi-stage review and approval.
If the reviewer provides feedback (status 'update' or 'rejected'), revise the draft and try again.`,
		Tools:    []tool.Tool{agenttool.New(searchAgent, nil), publishTool},
		Toolsets: []tool.Toolset{mcpToolSet},
	})
}
