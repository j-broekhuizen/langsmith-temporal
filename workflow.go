package main

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/workflow"
)

const TaskQueue = "langsmith-demo"

// GreetWorkflow executes a greeting activity
func GreetWorkflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var result string
	err := workflow.ExecuteActivity(ctx, GreetActivity, name).Get(ctx, &result)
	return result, err
}

// GreetActivity generates a greeting message
func GreetActivity(ctx context.Context, name string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Generating greeting", "name", name)

	// Create our own span with input/output for LangSmith visibility
	tracer := otel.Tracer("langsmith-temporal")
	ctx, span := tracer.Start(ctx, "greet",
		trace.WithAttributes(
			attribute.String("gen_ai.prompt", name),
		),
	)
	defer span.End()

	result := fmt.Sprintf("Hello, %s!", name)

	span.SetAttributes(
		attribute.String("gen_ai.completion", result),
	)

	return result, nil
}
