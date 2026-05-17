package file

import (
	"context"
	"database/sql"
	"time"

	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

var Logger *zap.Logger = logger.GetLogger()

type FileKVStore struct {
	db *sql.DB
}

func NewFileKVStore(fileName string) (*FileKVStore, error) {
	db, err := sql.Open("sqlite", fileName)
	if err != nil {
		Logger.Error("error opening db file", zap.Error(err))
		return nil, err
	}

	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		Logger.Error("error connecting to database", zap.NamedError("DBQueryError", err))
		return nil, err
	}

	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS key_value_store (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
)
`)

	if err != nil {
		Logger.Error("error creating table", zap.Error(err))
		return nil, err
	}

	return &FileKVStore{
		db: db,
	}, nil
}

func (s *FileKVStore) Get(ctx context.Context, key string) (string, error) {

	row := s.db.QueryRowContext(ctx, `
	SELECT value 
	FROM key_value_store
	WHERE key = ?
	`, key)
	if err := row.Err(); err != nil {
		Logger.Error("db fetch error", zap.Error(err))
		return "", err
	}

	var res string
	if err := row.Scan(&res); err != nil && err != sql.ErrNoRows {
		Logger.Error("db fetch error", zap.Error(err))
		return "", err
	}

	return res, nil
}
