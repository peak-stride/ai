package agents

import (
	"context"
	"fmt"

	"github.com/peak-stride/ai/internal/observability"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

func NewNutritionAgent(ctx context.Context) (nutritionAgent agent.Agent, err error) {
	model, err := NewGeminiModelFromContext(ctx)
	if err != nil {
		return
	}

	nutritionAgent, err = llmagent.New(llmagent.Config{
		Name:        "nutrition_agent",
		Description: "Expert in sports nutrition, hydration strategies, and dietary planning for triathletes.",
		//SubAgents:                 nil,
		BeforeAgentCallbacks: []agent.BeforeAgentCallback{observability.BeforeAgentCallback},
		//AfterAgentCallbacks:       nil,
		//GenerateContentConfig:     nil,
		//BeforeModelCallbacks:      nil,
		Model: model,
		//AfterModelCallbacks:       nil,
		Instruction: nutritionAgentInstruction,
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
			geminitool.GoogleSearch{},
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
