package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type InitializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    Capabilities `json:"capabilities"`
	ServerInfo      ServerInfo   `json:"serverInfo"`
}

type Capabilities struct {
	Tools map[string]interface{} `json:"tools"`
}

type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ListToolsResult struct {
	Tools []ToolDefinition `json:"tools"`
}

type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type CallToolResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError"`
}

type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func main() {
	log.SetOutput(os.Stderr)

	decoder := json.NewDecoder(os.Stdin)
	for {
		var req JSONRPCRequest
		if err := decoder.Decode(&req); err == io.EOF {
			break
		} else if err != nil {
			log.Printf("Error decoding request: %v", err)
			continue
		}

		response := handleRequest(req)

		if response != nil {
			bytes, _ := json.Marshal(response)
			fmt.Printf("%s\n", string(bytes))
		}
	}
}

func handleRequest(req JSONRPCRequest) *JSONRPCResponse {
	success := func(result interface{}) *JSONRPCResponse {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		}
	}

	switch req.Method {
	case "initialize":
		return success(InitializeResult{
			ProtocolVersion: "2024-11-05",
			Capabilities: Capabilities{
				Tools: map[string]interface{}{},
			},
			ServerInfo: ServerInfo{
				Name:    "strava-go",
				Version: "1.0.0",
			},
		})

	case "notifications/initialized":
		return nil

	case "tools/list":
		return success(ListToolsResult{
			Tools: []ToolDefinition{
				{
					Name:        "getAthleteLatestActivities",
					Description: "Retrieves the most recent activities for the authenticated athlete from Strava.",
					InputSchema: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"accessToken": map[string]interface{}{
								"type":        "string",
								"description": "The Strava API access token.",
							},
							"limit": map[string]interface{}{
								"type":        "integer",
								"description": "Number of activities to return (default 30).",
							},
							"offset": map[string]interface{}{
								"type":        "integer",
								"description": "Offset for pagination (default 0).",
							},
						},
						"required": []string{"accessToken"},
					},
				},
			},
		})

	case "tools/call":
		var params CallToolParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &JSONRPCResponse{
				JSONRPC: "2.0", ID: req.ID,
				Error: &JSONRPCError{Code: -32602, Message: "Invalid params"},
			}
		}

		if params.Name != "getAthleteLatestActivities" {
			return &JSONRPCResponse{
				JSONRPC: "2.0", ID: req.ID,
				Error: &JSONRPCError{Code: -32601, Message: "Tool not found"},
			}
		}

		token, ok := params.Arguments["accessToken"].(string)
		if !ok || token == "" {
			return success(CallToolResult{
				IsError: true,
				Content: []ContentItem{{Type: "text", Text: "Error: accessToken is required"}},
			})
		}

		limit := 30
		if val, ok := params.Arguments["limit"].(float64); ok {
			limit = int(val)
		}

		offset := 0
		if val, ok := params.Arguments["offset"].(float64); ok {
			offset = int(val)
		}

		data, err := getAthleteLatestActivities(token, limit, offset)
		if err != nil {
			return success(CallToolResult{
				IsError: true,
				Content: []ContentItem{{Type: "text", Text: fmt.Sprintf("API Error: %v", err)}},
			})
		}

		return success(CallToolResult{
			IsError: false,
			Content: []ContentItem{{Type: "text", Text: data}},
		})

	case "ping":
		return success(map[string]string{})

	default:
		if req.ID == nil {
			return nil
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &JSONRPCError{Code: -32601, Message: "Method not found"},
		}
	}
}

func getAthleteLatestActivities(token string, limit, offset int) (string, error) {
	baseURL := "https://www.strava.com/api/v3/athlete/activities"

	page := 1
	if limit > 0 {
		page = (offset / limit) + 1
	}

	params := url.Values{}
	params.Add("per_page", strconv.Itoa(limit))
	params.Add("page", strconv.Itoa(page))

	reqURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("strava returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return string(bodyBytes), nil
}
