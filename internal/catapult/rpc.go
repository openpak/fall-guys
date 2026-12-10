package catapult

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Replies maps a request body type to its reply body type, read from FALL_GUYS_SCHEMA_DIR/rpc.json.
func Replies() (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(schemaDir(), "rpc.json"))
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	return m, json.Unmarshal(b, &m)
}

// Message type names.
const (
	MessageType                  = "Catapult.Protocol.Message"
	OperationHeader              = "Catapult.Protocol.Headers.OperationHeader"
	OpOneWay, OpRequest, OpReply = 0, 1, 2
)

func MessageOf(body string) string { return "Catapult.Protocol.Message`1<" + body + ">" }
func ResultOf(body string) string  { return "Catapult.Protocol.Result`1<" + body + ">" }
