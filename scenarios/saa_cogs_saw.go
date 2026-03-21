package scenarios

import (
	"github.com/temporalio/omes/loadgen"
	"github.com/temporalio/omes/loadgen/kitchensink"
	"go.temporal.io/api/common/v1"
	"google.golang.org/protobuf/types/known/durationpb"
)

// SAA COGS experiment: Single Activity Workflow (SAW) baseline.
// Each iteration starts a workflow that executes one payload activity (256B in, 256B out)
// then completes. No heartbeat, no retry.

func init() {
	loadgen.MustRegisterScenario(loadgen.Scenario{
		Description: "SAA COGS: single-activity workflow (SAW baseline). Each iteration executes a workflow with one payload activity.",
		ExecutorFn: func() loadgen.Executor {
			return loadgen.KitchenSinkExecutor{
				TestInput: &kitchensink.TestInput{
					WorkflowInput: &kitchensink.WorkflowInput{
						InitialActions: []*kitchensink.ActionSet{
							{
								Actions: []*kitchensink.Action{
									{
										Variant: &kitchensink.Action_ExecActivity{
											ExecActivity: &kitchensink.ExecuteActivityAction{
												ActivityType: &kitchensink.ExecuteActivityAction_Payload{
													Payload: &kitchensink.ExecuteActivityAction_PayloadActivity{
														BytesToReceive: 256,
														BytesToReturn:  256,
													},
												},
												StartToCloseTimeout: &durationpb.Duration{Seconds: 30},
												Locality: &kitchensink.ExecuteActivityAction_Remote{
													Remote: &kitchensink.RemoteActivityOptions{},
												},
												RetryPolicy: &common.RetryPolicy{
													MaximumAttempts: 1,
												},
											},
										},
									},
									kitchensink.NewEmptyReturnResultAction(),
								},
								Concurrent: false,
							},
						},
					},
				},
			}
		},
	})
}
