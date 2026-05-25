package store

import (
	"context"

	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"github.com/jaychillin2607/raft_key_value/internal/store/file"
	"go.uber.org/zap"
)

const KVStoreFileName string = "key-value.db"

var Logger *zap.Logger = logger.GetLogger()

type KVStore interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string) error
	Delete(context.Context, string) error
	Size(context.Context) (int, error)
	Close() error
}

func NewKVStore() (KVStore, error) {
	s, err := file.NewFileKVStore(KVStoreFileName)
	if err != nil {
		Logger.Error("error initializing file-key-value store", zap.Error(err))
		return nil, err
	}

	return s, nil
}
