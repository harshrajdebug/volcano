/*
Copyright 2019 The Kubernetes Authors.
Copyright 2019-2025 The Volcano Authors.

Modifications made by Volcano authors:
- Enhanced test coverage for supporting more plugin options

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scheduler

import (
	"testing"

	"k8s.io/apimachinery/pkg/api/equality"

	_ "volcano.sh/volcano/pkg/scheduler/actions"
	"volcano.sh/volcano/pkg/scheduler/conf"
)

func TestLoadSchedulerConf(t *testing.T) {
	configuration := `
actions: "enqueue, allocate, backfill"
tiers:
- plugins:
  - name: priority
  - name: gang
  - name: conformance
- plugins:
  - name: drf
  - name: predicates
  - name: proportion
  - name: nodeorder
`

	trueValue := true
	expectedTiers := []conf.Tier{
		{
			Plugins: []conf.PluginOption{
				{
					Name:                     "priority",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
				{
					Name:                     "gang",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
				{
					Name:                     "conformance",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
			},
		},
		{
			Plugins: []conf.PluginOption{
				{
					Name:                     "drf",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
				{
					Name:                     "predicates",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
				{
					Name:                     "proportion",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
				{
					Name:                     "nodeorder",
					EnabledJobOrder:          &trueValue,
					EnabledJobReady:          &trueValue,
					EnabledJobPipelined:      &trueValue,
					EnabledTaskOrder:         &trueValue,
					EnabledPreemptable:       &trueValue,
					EnablePreemptive:         &trueValue,
					EnabledReclaimable:       &trueValue,
					EnabledQueueOrder:        &trueValue,
					EnabledPredicate:         &trueValue,
					EnabledBestNode:          &trueValue,
					EnabledNodeOrder:         &trueValue,
					EnabledTargetJob:         &trueValue,
					EnabledReservedNodes:     &trueValue,
					EnabledJobEnqueued:       &trueValue,
					EnabledVictim:            &trueValue,
					EnabledJobStarving:       &trueValue,
					EnabledOverused:          &trueValue,
					EnabledAllocatable:       &trueValue,
					EnabledHyperNodeOrder:    &trueValue,
					EnabledSubJobReady:       &trueValue,
					EnabledSubJobPipelined:   &trueValue,
					EnabledSubJobOrder:       &trueValue,
					EnabledHyperNodeGradient: &trueValue,
				},
			},
		},
	}

	var expectedConfigurations []conf.Configuration

	_, tiers, configurations, _, err := UnmarshalSchedulerConf(configuration)
	if err != nil {
		t.Errorf("Failed to load Scheduler configuration: %v", err)
	}
	if !equality.Semantic.DeepEqual(tiers, expectedTiers) {
		t.Errorf("Failed to set default settings for plugins, expected: %+v, got %+v",
			expectedTiers, tiers)
	}
	if !equality.Semantic.DeepEqual(configurations, expectedConfigurations) {
		t.Errorf("Wrong configuration, expected: %+v, got %+v",
			expectedConfigurations, configurations)
	}
}

func TestValidateSchedulerConf(t *testing.T) {
	tests := []struct {
		name     string
		conf     string
		problems int
	}{
		{
			name:     "default configuration",
			conf:     DefaultSchedulerConf,
			problems: 0,
		},
		{
			name: "plugin with arguments",
			conf: `
actions: "enqueue, allocate"
tiers:
- plugins:
  - name: gang
    enablePreemptable: false
  - name: nodeorder
    arguments:
      nodeaffinity.weight: 2
`,
			problems: 0,
		},
		{
			name: "misspelled plugin option",
			conf: `
actions: "enqueue, allocate"
tiers:
- plugins:
  - name: gang
    enablePreemptabl: false
`,
			problems: 1,
		},
		{
			name: "unknown plugin name",
			conf: `
actions: "enqueue, allocate"
tiers:
- plugins:
  - name: gangg
`,
			problems: 1,
		},
		{
			name: "tier instead of tiers",
			conf: `
actions: "enqueue, allocate"
tier:
- plugins:
  - name: gang
`,
			problems: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems := ValidateSchedulerConf(tt.conf)
			if len(problems) != tt.problems {
				t.Errorf("expected %d problems, got %d: %q", tt.problems, len(problems), problems)
			}
		})
	}
}
