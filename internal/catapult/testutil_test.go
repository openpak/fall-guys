package catapult

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeSyntheticSchemaDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	schemaObj := map[string]any{
		"Catapult.Protocol.Message": map[string]any{
			"m": [][3]any{{1, "Headers", "System.Collections.Generic.List`1<Catapult.Protocol.MessageHeader>"}},
			"sub": map[string]string{
				"24652":    "Catapult.Protocol.Message`1<Catapult.Services.Gateway.Protocol.Client.TimestampResponse>",
				"12914002": "Catapult.Protocol.Message`1<Catapult.Services.Gateway.Protocol.Client.AuthenticationResponse>",
				"98996885": "Catapult.Protocol.Result`1<Catapult.Services.Gateway.Protocol.Client.AuthenticationResponse>",
				"39811":    "Catapult.Protocol.Result`1<Catapult.Services.Gateway.Protocol.Client.TimestampResponse>",
				"42791":    "Catapult.Protocol.Message`1<Catapult.Services.Gateway.Protocol.Client.TimestampRequest>",
				"80982860": "Catapult.Protocol.Message`1<Catapult.Services.Gateway.Protocol.Client.AuthenticationRequest>",
			},
		},
		"Catapult.Protocol.Message`1": map[string]any{
			"base": "Catapult.Protocol.Message",
			"m":    [][3]any{{1, "Body", "!T"}},
		},
		"Catapult.Protocol.Result": map[string]any{
			"base": "Catapult.Protocol.Message",
			"m":    [][3]any{{1, "Error", "Catapult.Protocol.Internal.ErrorDescription"}},
		},
		"Catapult.Protocol.Result`1": map[string]any{
			"base": "Catapult.Protocol.Message",
			"m":    [][3]any{{1, "Body", "!T"}, {2, "Error", "Catapult.Protocol.Internal.ErrorDescription"}},
		},
		"Catapult.Protocol.MessageHeader": map[string]any{
			"sub": map[string]string{
				"24780":    "Catapult.Protocol.Headers.UserSessionHeader",
				"38130":    "Catapult.Protocol.Headers.RequestTimeHeader",
				"45557":    "Catapult.Protocol.Headers.TimestampHeader",
				"51110556": "Catapult.Protocol.Headers.OperationHeader",
			},
		},
		"Catapult.Protocol.Headers.OperationHeader": map[string]any{
			"base": "Catapult.Protocol.MessageHeader",
			"m":    [][3]any{{1, "RequestId", "System.Guid"}, {2, "Type", "Catapult.Protocol.Headers.OperationType"}},
		},
		"Catapult.Protocol.Headers.UserSessionHeader": map[string]any{
			"base": "Catapult.Protocol.MessageHeader",
			"m":    [][3]any{{1, "UserId", "string"}, {3, "ContentTargeting", "Catapult.Protocol.ContentTargeting"}, {4, "IdentityTypes", "string[]"}, {5, "AnalyticsId", "string"}, {6, "ExtraIdentities", "System.Collections.Generic.Dictionary`2<string,string>"}},
		},
		"Catapult.Protocol.Headers.TimestampHeader": map[string]any{
			"base": "Catapult.Protocol.MessageHeader",
			"m":    [][3]any{{1, "Utc", "System.DateTime"}},
		},
		"Catapult.Protocol.Headers.RequestTimeHeader": map[string]any{
			"base": "Catapult.Protocol.MessageHeader",
			"m":    [][3]any{{1, "DateTimeUtc", "System.DateTime"}},
		},
		"Catapult.Protocol.Internal.ErrorDescription": map[string]any{
			"m": [][3]any{{1, "StatusCode", "ushort"}, {2, "ErrorString", "string"}, {3, "Message", "string"}, {4, "Details", "Catapult.Protocol.Internal.ErrorDetails"}},
		},
		"Catapult.Protocol.Internal.ErrorDetails": map[string]any{},
		"Catapult.Services.Gateway.Protocol.Client.AuthenticationRequest": map[string]any{
			"m": [][3]any{{1, "Token", "string"}, {2, "ContentEtag", "string"}, {3, "ProtocolVersion", "string"}, {4, "ContinueSession", "bool"}},
		},
		"Catapult.Services.Gateway.Protocol.Client.AuthenticationResponse": map[string]any{
			"m": [][3]any{{1, "UserId", "string"}},
		},
		"Catapult.Services.Gateway.Protocol.Client.TimestampRequest": map[string]any{},
		"Catapult.Services.Gateway.Protocol.Client.TimestampResponse": map[string]any{
			"m": [][3]any{{1, "Utc", "System.DateTime"}},
		},
	}
	schemaBytes, err := json.Marshal(schemaObj)
	if err != nil {
		t.Fatal(err)
	}
	rpc := `{"Catapult.Services.Gateway.Protocol.Client.AuthenticationRequest":"Catapult.Services.Gateway.Protocol.Client.AuthenticationResponse","Catapult.Services.Gateway.Protocol.Client.TimestampRequest":"Catapult.Services.Gateway.Protocol.Client.TimestampResponse"}`
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), schemaBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rpc.json"), []byte(rpc), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FALL_GUYS_SCHEMA_DIR", dir)
}
