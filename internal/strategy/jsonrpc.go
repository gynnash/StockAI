package strategy

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
)

var seq atomic.Int64

type jsonrpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type jsonrpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonrpcError   `json:"error,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type jsonrpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jsonrpcNotification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

func newRequest(method string, params any) (*jsonrpcRequest, error) {
	id := seq.Add(1)
	p, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	return &jsonrpcRequest{JSONRPC: "2.0", Method: method, Params: p, ID: &id}, nil
}

func newNotification(method string, params any) ([]byte, error) {
	p, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req := jsonrpcNotification{JSONRPC: "2.0", Method: method, Params: p}
	return json.Marshal(req)
}

func parseResponse(data []byte) (*jsonrpcResponse, error) {
	var resp jsonrpcResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func parseNotification(data []byte) (string, json.RawMessage, error) {
	var notif jsonrpcNotification
	if err := json.Unmarshal(data, &notif); err != nil {
		return "", nil, err
	}
	if notif.Method == "" {
		return "", nil, fmt.Errorf("not a notification")
	}
	return notif.Method, notif.Params, nil
}
