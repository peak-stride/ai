package tools

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

type ContextKey string

const StravaAccessTokenKey ContextKey = "STRAVA_ACCESS_TOKEN"

type StravaInput struct {
	Limit int `json:"limit" doc:"Number of activities to fetch (default 5)."`
}

type StravaOutput struct {
	Result string `json:"result"`
}

// NewStravaMCPTool creates a tool that spawns the MCP binary and sends a request
func NewStravaMCPTool(binaryPath string) (tool.Tool, error) {
	handler := func(ctx tool.Context, input StravaInput) (StravaOutput, error) {
		accessTokenVal := ctx.Value(StravaAccessTokenKey)
		accessToken, ok := accessTokenVal.(string)
		if !ok || accessToken == "" {
			return StravaOutput{}, fmt.Errorf("system error: no strava access token found in context")
		}

		// 1. Construct the JSON-RPC Request
		req := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params": map[string]interface{}{
				"name": "getAthleteLatestActivities",
				"arguments": map[string]interface{}{
					"accessToken": accessToken,
					"limit":       input.Limit,
				},
			},
		}
		reqBytes, err := json.Marshal(req)
		if err != nil {
			return StravaOutput{}, fmt.Errorf("failed to marshal request: %w", err)
		}

		// 2. Execute the Binary
		cmd := exec.Command(binaryPath)
		cmd.Stdin = strings.NewReader(string(reqBytes))
		output, err := cmd.CombinedOutput()
		if err != nil {
			return StravaOutput{}, fmt.Errorf("MCP process failed: %w. Output: %s", err, string(output))
		}

		// 3. Parse JSON-RPC Response
		var rpcResp struct {
			Result struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
				IsError bool `json:"isError"`
			} `json:"result"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		err = json.Unmarshal(output, &rpcResp)
		if err != nil {
			return StravaOutput{Result: string(output)}, nil
		}
		if rpcResp.Error != nil {
			return StravaOutput{}, fmt.Errorf("MCP error: %s", rpcResp.Error.Message)
		}
		if len(rpcResp.Result.Content) > 0 {
			return StravaOutput{Result: rpcResp.Result.Content[0].Text}, nil
		}

		return StravaOutput{Result: "No content returned from Strava."}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "getAthleteLatestActivities",
		Description: "Fetch the athlete's recent activities from Strava.",
	}, handler)
}
