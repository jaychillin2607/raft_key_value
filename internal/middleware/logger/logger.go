package logger

import "go.uber.org/zap"

var Logger *zap.Logger

func GetLogger() *zap.Logger {
	if Logger != nil {
		return Logger
	}
	Logger, err := zap.NewDevelopment()
	if err != nil {
		panic("erro while creating logger")
	}

	return Logger
}
