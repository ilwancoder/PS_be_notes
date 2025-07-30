package logger

import "go.uber.org/zap"

func New(development bool) *zap.Logger {
	var l *zap.Logger
	if development {
		l, _ = zap.NewDevelopment()
	} else {
		l, _ = zap.NewProduction()
	}
	return l
}
