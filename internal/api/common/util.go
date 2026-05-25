package common

import (
	"encoding/json"

	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"go.uber.org/zap"
)

var Logger *zap.Logger = logger.GetLogger()

func StringifyJson(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		Logger.Warn("Error while marshalling to json")
		return nil, err
	}

	return data, nil
}
