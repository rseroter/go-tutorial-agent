package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

func main() {
	// Create context that cancels on interrupt signal (Ctrl+C)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	agentName := os.Getenv("ADK_AGENT")
	var a agent.Agent

	switch agentName {
	case "advanced":
		log.Println("Starting Advanced Tutorial Agent...")
		a, err = createAdvancedTutorialAgent(ctx, model)
	case "tutorial", "":
		log.Println("Starting Tutorial Agent...")
		a, err = createTutorialAgent(ctx, model)
	default:
		log.Fatalf("Unknown agent type %q. Supported values: 'tutorial', 'advanced'", agentName)
	}

	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}
	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
