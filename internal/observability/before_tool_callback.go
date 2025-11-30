package observability

import (
	"github.com/peak-stride/ai/lib/logging"
	"google.golang.org/adk/tool"

	"go.uber.org/zap"
)

func BeforeToolCallback(ctx tool.Context, tool tool.Tool, args map[string]any) (map[string]any, error) {
	logger := logging.GetLoggerFromContext(ctx)
	logger.Debug("BeforeToolCallback", zap.String("tool", tool.Name()), zap.Any("args", args))

	return nil, nil
}
