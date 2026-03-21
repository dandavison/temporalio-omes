package scenarios

import (
	"context"
	"fmt"
	"time"

	"github.com/temporalio/omes/loadgen"
	commonpb "go.temporal.io/api/common/v1"
	enumspb "go.temporal.io/api/enums/v1"
	taskqueuepb "go.temporal.io/api/taskqueue/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/converter"
	"google.golang.org/protobuf/types/known/durationpb"
)

// SAA COGS experiment: Standalone Activity (SAA).
// Each iteration starts a standalone activity (256B in, 256B out) via
// StartActivityExecution and waits for its completion via PollActivityExecution.
// No workflow involved. No heartbeat, no retry.

func init() {
	loadgen.MustRegisterScenario(loadgen.Scenario{
		Description: "SAA COGS: standalone activity. Each iteration starts a standalone activity directly (no workflow).",
		ExecutorFn: func() loadgen.Executor {
			return &loadgen.GenericExecutor{
				Execute: executeSAA,
			}
		},
	})
}

func executeSAA(ctx context.Context, run *loadgen.Run) error {
	dc := converter.GetDefaultDataConverter()
	inputData := make([]byte, 256)
	for i := range inputData {
		inputData[i] = byte(i % 256)
	}
	input, err := dc.ToPayloads(inputData, int32(256))
	if err != nil {
		return fmt.Errorf("encode activity input: %w", err)
	}

	activityID := fmt.Sprintf("saa-%s-%s-%d", run.RunID, run.ExecutionID, run.Iteration)
	taskQueue := loadgen.TaskQueueForRun(run.RunID)

	wfService := run.Client.WorkflowService()

	_, err = wfService.StartActivityExecution(ctx, &workflowservice.StartActivityExecutionRequest{
		Namespace:           run.Namespace,
		ActivityId:          activityID,
		ActivityType:        &commonpb.ActivityType{Name: "payload"},
		TaskQueue:           &taskqueuepb.TaskQueue{Name: taskQueue, Kind: enumspb.TASK_QUEUE_KIND_NORMAL},
		Input:               input,
		StartToCloseTimeout: durationpb.New(30 * time.Second),
		RetryPolicy: &commonpb.RetryPolicy{
			MaximumAttempts: 1,
		},
	})
	if err != nil {
		return fmt.Errorf("StartActivityExecution: %w", err)
	}

	resp, err := wfService.PollActivityExecution(ctx, &workflowservice.PollActivityExecutionRequest{
		Namespace:  run.Namespace,
		ActivityId: activityID,
	})
	if err != nil {
		return fmt.Errorf("PollActivityExecution: %w", err)
	}

	outcome := resp.GetOutcome()
	if outcome == nil {
		return fmt.Errorf("PollActivityExecution: no outcome")
	}
	if failure := outcome.GetFailure(); failure != nil {
		return fmt.Errorf("standalone activity failed: %s", failure.GetMessage())
	}

	return nil
}
