package logger

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var (
	globalLogger *zap.SugaredLogger
)

func init() {
	config := zap.NewProductionConfig()
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stdout"}
	config.Level.SetLevel(zap.InfoLevel)

	l, err := config.Build(zap.AddCallerSkip(1))
	if err != nil {
		panic(err)
	}

	globalLogger = l.Sugar()
}

type LogCtxKey string

const loggerCtxKey LogCtxKey = "logger"

func ToContext(ctx context.Context, l *zap.SugaredLogger) context.Context {
	return context.WithValue(ctx, loggerCtxKey, l)
}

func With(args ...interface{}) *zap.SugaredLogger {
	return globalLogger.With(args...)
}

func FromRequest(r *http.Request, base *zap.SugaredLogger) *zap.SugaredLogger {
	ctx := r.Context()
	span := trace.SpanFromContext(ctx)
	spanCtx := span.SpanContext()

	return base.With(
		"service", "cart",
		"trace_id", spanCtx.TraceID().String(),
		"span_id", spanCtx.SpanID().String(),
		"path", r.URL.Path,
		"method", r.Method,
	)
}

func LogWithLevel(ctx context.Context, level string, msg string, keysAndValues ...interface{}) {
	if l, ok := ctx.Value(loggerCtxKey).(*zap.SugaredLogger); ok && l != nil {
		switch level {
		case "debug":
			l.Debugw(msg, keysAndValues...)
		case "info":
			l.Infow(msg, keysAndValues...)
		case "warn":
			l.Warnw(msg, keysAndValues...)
		case "error":
			l.Errorw(msg, keysAndValues...)
		default:
			l.Infow(msg, keysAndValues...)
		}
		return
	}
	globalLogger.Infow(msg, keysAndValues...)
}
