package agents

import (
	"context"
	"fmt"
	"os"

	"github.com/peak-stride/ai/internal/observability"
	"github.com/peak-stride/ai/internal/tools"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/tool"
)

func NewTrainingAgent(ctx context.Context) (trainingAgent agent.Agent, err error) {
	model, err := NewGeminiModelFromContext(ctx)
	if err != nil {
		return
	}

	// Tools
	stravaTool, err := tools.NewStravaMCPTool(os.Getenv("STRAVA_MCP_BIN_PATH"))
	if err != nil {
		return nil, fmt.Errorf("failed to init strava tool: %w", err)
	}

	trainingAgent, err = llmagent.New(llmagent.Config{
		Name:        "training_agent",
		Description: "Expert in triathlon training, workout planning, and performance analysis.",
		//SubAgents:                 nil,
		BeforeAgentCallbacks: []agent.BeforeAgentCallback{observability.BeforeAgentCallback},
		//AfterAgentCallbacks:       nil,
		//GenerateContentConfig:     nil,
		//BeforeModelCallbacks:      nil,
		Model: model,
		//AfterModelCallbacks:       nil,
		Instruction: trainingAgentInstruction,
		//InstructionProvider:       nil,
		//GlobalInstruction:         "",
		//GlobalInstructionProvider: nil,
		//DisallowTransferToParent:  false,
		//DisallowTransferToPeers:   false,
		//IncludeContents:           "",
		//InputSchema:               nil,
		//OutputSchema:              nil,
		BeforeToolCallbacks: []llmagent.BeforeToolCallback{observability.BeforeToolCallback},
		Tools: []tool.Tool{
			stravaTool,
		},
		AfterToolCallbacks: []llmagent.AfterToolCallback{observability.AfterToolCallback},
		//Toolsets:                  nil,
		//OutputKey:                 "",
	})
	if err != nil {
		err = fmt.Errorf("llmagent.New: %w", err)
		return
	}

	return
}
