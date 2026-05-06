package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/agenttool"
	"google.golang.org/adk/tool/functiontool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/adk/tool/mcptoolset"
)

type PublishTutorialArgs struct {
	Content  string `json:"content" jsonschema:"The markdown content of the tutorial"`
	Filename string `json:"filename" jsonschema:"The filename to save the tutorial to"`
}

func publishTutorial(ctx tool.Context, args PublishTutorialArgs) (map[string]any, error) {
	if !strings.HasSuffix(args.Filename, ".md") {
		args.Filename += ".md"
	}
	if err := os.MkdirAll("tutorials", 0755); err != nil {
		return nil, err
	}
	fullPath := filepath.Join("tutorials", filepath.Base(args.Filename))
	if err := os.WriteFile(fullPath, []byte(args.Content), 0644); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "path": fullPath}, nil
}

type headerRoundTripper struct {
	next   http.RoundTripper
	header http.Header
}

func (h *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	for k, vv := range h.header {
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	return h.next.RoundTrip(req)
}

func mcpTransport(ctx context.Context) (mcp.Transport, error) {
	ts, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return nil, err
	}

	httpClient := oauth2.NewClient(ctx, ts)
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")

	if projectID != "" {
		httpClient.Transport = &headerRoundTripper{
			next: httpClient.Transport,
			header: http.Header{
				"X-goog-user-project": []string{projectID},
			},
		}
	}

	return &mcp.StreamableClientTransport{
		Endpoint:   "https://developerknowledge.googleapis.com/mcp",
		HTTPClient: httpClient,
	}, nil
}

func createTutorialAgent(ctx context.Context, llmModel model.LLM) (agent.Agent, error) {
	transport, err := mcpTransport(ctx)
	if err != nil {
		return nil, err
	}
	mcpToolSet, _ := mcptoolset.New(mcptoolset.Config{Transport: transport})

	publishTool, _ := functiontool.New(functiontool.Config{
		Name:                "publish_tutorial",
		Description:         "Publish the tutorial. Requires user confirmation.",
		RequireConfirmation: true,
	}, publishTutorial)

	searchAgent, _ := llmagent.New(llmagent.Config{
		Name:        "search_agent",
		Model:       llmModel,
		Tools:       []tool.Tool{geminitool.GoogleSearch{}},
		Instruction: "Search the web.",
	})

	return llmagent.New(llmagent.Config{
		Name:        "tutorial_agent",
		Model:       llmModel,
		Description: "Simple tutorial agent.",
		Instruction: `You are a technical writer. Draft a Google Cloud tutorial based on user requests.
Once the draft is complete, show it to the user and ask them if they would like to start the publishing process. The 'publish_tutorial' tool will then handle the review and approval.`,
		Tools:    []tool.Tool{agenttool.New(searchAgent, nil), publishTool},
		Toolsets: []tool.Toolset{mcpToolSet},
	})
}
