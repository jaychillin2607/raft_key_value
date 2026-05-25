package file

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

var Logger *zap.Logger = logger.GetLogger()
var TABLE_NAME = "key_value_store"

type FileKVStore struct {
	DB        *sql.DB
	TableName string
}

func (s *FileKVStore) ensureKVStoreTable(tableName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.DB.PingContext(ctx); err != nil {
		Logger.Error("error connecting to database", zap.NamedError("DBQueryError", err))
		return err
	}

	stmt := `CREATE TABLE 
IF NOT EXISTS 
` + s.TableName + `(
key TEXT PRIMARY KEY, 
value TEXT NOT NULL
)`
	_, err := s.DB.Exec(stmt)
	if err != nil {
		Logger.Error("error creating table", zap.Error(err))
		return err
	}
	return nil
}

func (s *FileKVStore) setupDatabase(fileName string) error {
	dsn := fileName + "?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		Logger.Error("error opening db file", zap.Error(err))
		return err
	}

	db.SetMaxOpenConns(8)

	s.DB = db

	tableName := TABLE_NAME
	if err = s.ensureKVStoreTable(tableName); err != nil {
		return err
	}
	return nil
}

func NewFileKVStore(fileName string) (*FileKVStore, error) {
	if len(fileName) == 0 || !strings.HasSuffix(fileName, ".db") {
		err := fmt.Errorf("invalid db file name %q", fileName)
		Logger.Error("invalid db file name", zap.Error(err))
		return nil, err
	}

	if _, err := os.Stat(fileName); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			Logger.Info("db file does not exist, creating a new one")
			if _, err = os.Create(fileName); err != nil {
				Logger.Error("error creaing db file", zap.Error(err))
			}

		} else {
			Logger.Error("error accessing db file", zap.Error(err))
			return nil, err
		}
	}

	s := &FileKVStore{
		DB:        nil,
		TableName: TABLE_NAME,
	}

	err := s.setupDatabase(fileName)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *FileKVStore) Get(ctx context.Context, key string) (string, error) {
	stmt := "SELECT value FROM " + s.TableName + " WHERE key = ?"
	row := s.DB.QueryRowContext(ctx, stmt, key)

	var res string
	if err := row.Scan(&res); err != nil && err != sql.ErrNoRows {
		Logger.Error("db fetch error", zap.Error(err))
		return "", err
	}

	return res, nil
}

func (s *FileKVStore) Set(ctx context.Context, key string, value string) error {
	_, err := s.DB.ExecContext(ctx, `
INSERT INTO `+s.TableName+` VALUES(?, ?)
  ON CONFLICT(key) DO UPDATE SET value=?
	`, key, value, value)
	if err != nil {
		Logger.Error("error setting a key-value pair", zap.Error(err))
		return err
	}
	return nil
}

func (s *FileKVStore) Delete(ctx context.Context, key string) error {
	stmt := "DELETE FROM " + s.TableName + " WHERE key = ?"
	_, err := s.DB.ExecContext(ctx, stmt, key)
	if err != nil {
		Logger.Error("error deleting key", zap.Error(err))
		return err
	}
	return nil
}

func (s *FileKVStore) Size(ctx context.Context) (int, error) {
	stmt := "SELECT COUNT(*) FROM " + s.TableName
	row := s.DB.QueryRowContext(ctx, stmt)

	var size int
	if err := row.Scan(&size); err != nil {
		Logger.Error("error getting count of keys", zap.Error(err))
		return 0, err
	}

	return size, nil
}

func (s *FileKVStore) Close() error {
	err := s.DB.Close()
	if err != nil {
		Logger.Error("error closing db", zap.Error(err))
		return err
	}
	return nil
}
