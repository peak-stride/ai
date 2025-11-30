package observability

import (
	"github.com/peak-stride/ai/lib/logging"
	"go.uber.org/zap"
	"google.golang.org/adk/agent"
	"google.golang.org/genai"
)

func BeforeAgentCallback(a agent.CallbackContext) (*genai.Content, error) {
	logger := logging.GetLoggerFromContext(a)
	logger.Debug("BeforeAgentCallback", zap.String("agent", a.AgentName()))

	return nil, nil
}
