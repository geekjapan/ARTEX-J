package server

import (
	"context"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestConnectMCPErrorsLocalized(t *testing.T) {
	for _, c := range []struct{ label, msg string }{
		{"stdio_no_command", errMCPStdioNoCommand},
		{"http_no_url", errMCPHTTPNoURL},
		{"sse_no_url", errMCPSSENoURL},
		{"unknown_transport", errMCPUnknownTransportFmt},
	} {
		assertEnglishMessage(t, c.label, c.msg)
	}

	for _, c := range []struct {
		label string
		srv   *db.MCPServer
	}{
		{"stdio_missing_command", &db.MCPServer{Transport: "stdio", Command: ""}},
		{"http_missing_url", &db.MCPServer{Transport: "http", URL: ""}},
		{"sse_missing_url", &db.MCPServer{Transport: "sse", URL: ""}},
		{"unknown_transport_path", &db.MCPServer{Transport: "websocket"}},
	} {
		_, err := connectMCP(context.Background(), c.srv, ExecPrivilege{})
		if err == nil {
			t.Fatalf("%s: expected validation error", c.label)
		}
		assertEnglishMessage(t, c.label, err.Error())
	}
}
