package observability

import (
	"github.com/peak-stride/ai/lib/logging"
	"go.uber.org/zap"
	"google.golang.org/adk/tool"
)

func AfterToolCallback(ctx tool.Context, tool tool.Tool, args, result map[string]any, err error) (map[string]any, error) {
	logger := logging.GetLoggerFromContext(ctx)
	logger.Debug("AfterToolCallback", zap.String("tool", tool.Name()), zap.Any("args", args), zap.Any("result", result), zap.Error(err))

	return nil, nil
}
