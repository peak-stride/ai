package agents

import (
	"context"
	"fmt"

	"github.com/peak-stride/ai/internal/observability"
	"github.com/peak-stride/ai/internal/tools"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/agenttool"
)

func NewOrchestratorAgent(ctx context.Context) (orchestratorAgent agent.Agent, err error) {
	model, err := NewGeminiModelFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Initialize Sub-Agents (Workers)
	trainingAgent, err := NewTrainingAgent(ctx)
	if err != nil {
		return nil, fmt.Errorf("NewTrainingAgent: %w", err)
	}
	trainingAgentTool := agenttool.New(trainingAgent, &agenttool.Config{
		SkipSummarization: true,
	})

	nutritionAgent, err := NewNutritionAgent(ctx)
	if err != nil {
		return nil, fmt.Errorf("NewNutritionAgent: %w", err)
	}
	nutritionAgentTool := agenttool.New(nutritionAgent, &agenttool.Config{
		SkipSummarization: true,
	})

	// Initialize Tools
	updateProfileTool, err := tools.NewUpdateProfileTool()
	if err != nil {
		return nil, fmt.Errorf("tools.NewUpdateProfileTool: %w", err)
	}

	orchestratorAgent, err = llmagent.New(llmagent.Config{
		Name:        "orchestrator_agent",
		Description: "Main assistant interface. Orchestrates training and nutrition advice.",
		//SubAgents:                 nil,
		BeforeAgentCallbacks: []agent.BeforeAgentCallback{observability.BeforeAgentCallback},
		//AfterAgentCallbacks:       nil,
		//GenerateContentConfig:     nil,
		//BeforeModelCallbacks:      nil,
		Model: model,
		//AfterModelCallbacks:       nil,
		Instruction: orchestratorAgentInstruction,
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
			trainingAgentTool,
			nutritionAgentTool,
			updateProfileTool,
		},
		AfterToolCallbacks: []llmagent.AfterToolCallback{observability.AfterToolCallback},
		//Toolsets:           nil,
		//OutputKey:          "",
	})
	if err != nil {
		return nil, fmt.Errorf("llmagent.New: %w", err)
	}

	return orchestratorAgent, nil
}
