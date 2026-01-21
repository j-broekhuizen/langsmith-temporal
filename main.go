package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0" // use latest version
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

func main() {
	ctx := context.Background()

	// Initialize OpenTelemetry with LangSmith exporter
	tp, err := initTracerProvider(ctx)
	if err != nil {
		log.Fatal("Failed to initialize tracer:", err)
	}
	defer tp.Shutdown(ctx)

	// Set global tracer provider and propagator
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Create Temporal tracing interceptor
	tracer := otel.Tracer("langsmith-temporal")
	tracingInterceptor, err := opentelemetry.NewTracingInterceptor(
		opentelemetry.TracerOptions{Tracer: tracer},
	)
	if err != nil {
		log.Fatal("Failed to create tracing interceptor:", err)
	}

	// Create Temporal client with tracing
	c, err := client.Dial(client.Options{
		Interceptors: []interceptor.ClientInterceptor{tracingInterceptor},
	})
	if err != nil {
		log.Fatal("Failed to create Temporal client:", err)
	}
	defer c.Close()

	// Start worker in background
	w := worker.New(c, TaskQueue, worker.Options{})
	w.RegisterWorkflow(GreetWorkflow)
	w.RegisterActivity(GreetActivity)

	go func() {
		if err := w.Run(worker.InterruptCh()); err != nil {
			log.Fatal("Worker failed:", err)
		}
	}()

	// Give worker time to start
	time.Sleep(time.Second)

	// Execute workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        "greet-workflow-1",
		TaskQueue: TaskQueue,
	}

	we, err := c.ExecuteWorkflow(ctx, workflowOptions, GreetWorkflow, "LangSmith")
	if err != nil {
		log.Fatal("Failed to execute workflow:", err)
	}

	var result string
	if err := we.Get(ctx, &result); err != nil {
		log.Fatal("Failed to get workflow result:", err)
	}

	log.Printf("Workflow result: %s", result)
	log.Println("Trace sent to LangSmith. Shutting down...")

	// Allow time for traces to flush
	time.Sleep(2 * time.Second)
}

func initTracerProvider(ctx context.Context) (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("api.smith.langchain.com"),
		otlptracehttp.WithURLPath("/otel/v1/traces"),
		otlptracehttp.WithHeaders(map[string]string{
			"x-api-key":         os.Getenv("LANGSMITH_API_KEY"),
			"Langsmith-Project": os.Getenv("LANGSMITH_PROJECT"),
		}),
	)
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("langsmith-temporal-demo"),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	return tp, nil
}
