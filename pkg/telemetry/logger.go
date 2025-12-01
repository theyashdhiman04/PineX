package telemetry

import "go.uber.org/zap"

func NewLogger() *zap.Logger {
	l, _ := zap.NewProduction()
	return l
}

func Field(k string, v interface{}) zap.Field { return zap.Any(k, v) }
