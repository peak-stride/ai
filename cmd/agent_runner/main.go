package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/peak-stride/ai"
	"github.com/peak-stride/ai/lib/logging"

	"github.com/joho/godotenv"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/memory"
	"google.golang.org/adk/session"
)

func main() {
	ctx := context.Background()

	logger, err := logging.NewLogger()
	if err != nil {
		log.Fatal(fmt.Errorf("logging.NewLogger: %w", err))
	}
	defer logger.Sync()
	ctx = logging.WithLogger(ctx, logger)

	if err := godotenv.Load(); err != nil {
		log.Fatal(fmt.Errorf("godotenv.Load: %w", err))
	}

	// Inject Gemini configuration from environment into context
	ctx = ai.WithStravaAccessToken(ctx, os.Getenv("STRAVA_ACCESS_TOKEN"))
	ctx = ai.WithGeminiAPIKey(ctx, os.Getenv("GEMINI_API_KEY"))
	ctx = ai.WithGeminiModel(ctx, os.Getenv("GEMINI_MODEL"))

	orchestratorAgent, err := ai.NewAgent(ctx)
	if err != nil {
		log.Fatal(fmt.Errorf("ai.NewAgent: %w", err))
	}

	sessionService := session.InMemoryService()

	memoryService := memory.InMemoryService()

	agentLauncherConfig := &launcher.Config{
		SessionService: sessionService,
		//ArtifactService: nil,
		MemoryService: memoryService,
		AgentLoader:   agent.NewSingleLoader(orchestratorAgent),
		//A2AOptions:      nil,
	}
	agentLauncher := full.NewLauncher()
	if err := agentLauncher.Execute(ctx, agentLauncherConfig, os.Args[1:]); err != nil {
		log.Fatal(fmt.Errorf("agentLauncher.Execute: %w", err))
	}
}
