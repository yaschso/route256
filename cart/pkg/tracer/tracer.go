package tracer

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var (
	globalTracer oteltrace.Tracer
)

func NewTracer(option ...trace.TracerProviderOption) oteltrace.Tracer {
	traceProvider := trace.NewTracerProvider(option...)

	otel.SetTracerProvider(traceProvider)

	globalTracer = otel.GetTracerProvider().Tracer("app")

	return globalTracer
}

func Tracer() oteltrace.Tracer {
	return globalTracer
}
