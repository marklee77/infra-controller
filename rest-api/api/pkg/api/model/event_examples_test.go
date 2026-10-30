// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/NVIDIA/infra-controller/rest-api/openapi"
	flowv1 "github.com/NVIDIA/infra-controller/rest-api/proto/flow/gen/v1"
)

func TestEventObjectExamples(t *testing.T) {
	var document map[string]any
	require.NoError(t, yaml.Unmarshal(openapi.Spec, &document))
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	require.NoError(t, compiler.AddResource("event-examples.json", document))
	schemas := document["components"].(map[string]any)["schemas"].(map[string]any)
	for _, name := range []string{
		"EventActionCondition", "PowerControl", "FirmwareControl", "TaskOperation",
		"EventSubmitTask", "EventSendAlert", "EventNoAction", "EventAction",
		"EventPolicy", "EventPolicyCreateRequest", "EventPolicyUpdateRequest",
		"SiteEventPolicyBindingRequest", "RackEventPolicyBindingRequest", "EventPolicyBinding",
		"Event", "EventAppliedPolicy", "EventHandlingTask", "EventHandling",
	} {
		t.Run(name, func(t *testing.T) {
			definition := schemas[name].(map[string]any)
			example, exists := definition["example"]
			require.True(t, exists, "new object schemas require a realistic example")
			schema, err := compiler.Compile("event-examples.json#/components/schemas/" + name)
			require.NoError(t, err)
			require.NoError(t, schema.Validate(example))
			raw, err := json.Marshal(example)
			require.NoError(t, err)

			switch name {
			case "EventPolicyCreateRequest":
				var request APIEventPolicyCreateRequest
				require.NoError(t, json.Unmarshal(raw, &request))
				require.NoError(t, request.Validate())
				require.NotNil(t, request.Enabled)
				require.False(t, *request.Enabled, "the staging example must create a disabled policy")
				require.Len(t, request.Actions, 1)
				require.NotNil(t, request.Actions[0].NoAction)
			case "EventHandling":
				observedAt := time.Date(2026, 10, 26, 15, 59, 0, 0, time.UTC)
				handledAt := observedAt.Add(time.Minute)
				// Extend the failed-without-Tasks fixture with the captured action
				// and curated failure diagnostic exposed by Flow.
				wire := &flowv1.EventHandling{
					EventType: EventTypeHardwareLeakDetected, EventFirstObservedAt: timePtrToProto(&observedAt),
					EventSummary: "Leak detected", ResourceId: "component-17", ResourceType: flowv1.EventResourceType_EVENT_RESOURCE_TYPE_COMPONENT,
					AppliedRuleId: &flowv1.UUID{Id: "c3e4990d-b63f-42f3-93ec-a778c4975044"},
					AppliedPolicy: &flowv1.EventRulePolicy{Actions: []*flowv1.EventRuleAction{{
						Name: "shutdown", Spec: &flowv1.EventRuleAction_SubmitTask{SubmitTask: &flowv1.EventRuleSubmitTaskAction{
							TargetStrategy:   flowv1.EventRuleTargetStrategy_EVENT_RULE_TARGET_STRATEGY_SOURCE,
							ConflictStrategy: flowv1.EventRuleConflictStrategy_EVENT_RULE_CONFLICT_STRATEGY_QUEUE,
							Description:      "Power off the leaking source",
							Operation: &flowv1.TaskOperation{Operation: &flowv1.TaskOperation_PowerControl{PowerControl: &flowv1.PowerControlTaskOperation{
								Operation: flowv1.PowerControlOperation_POWER_CONTROL_OPERATION_FORCE_POWER_OFF,
							}}},
						}},
					}}},
					HandlingStatus: flowv1.EventHandlingStatus_EVENT_HANDLING_STATUS_FAILED,
					Reason:         flowv1.EventHandlingReason_EVENT_HANDLING_REASON_ACTION_FAILED,
					Message:        "One or more handling actions could not be completed.",
					HandledAt:      timePtrToProto(&handledAt),
				}
				var response APIEventHandling
				require.NoError(t, response.FromProto(wire))
				require.Empty(t, response.Tasks)
				converted, err := json.Marshal(response)
				require.NoError(t, err)
				require.JSONEq(t, string(raw), string(converted))
			}
		})
	}
}
