package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCommonWaiverModelPlansGroups(t *testing.T) {
	draft := &ModelPlan{ModelName: "Draft", Status: ModelStatusPlanDraft}
	announced := &ModelPlan{ModelName: "Announced", Status: ModelStatusAnnounced}
	active := &ModelPlan{ModelName: "Active", Status: ModelStatusActive}
	ended := &ModelPlan{ModelName: "Ended", Status: ModelStatusEnded}
	paused := &ModelPlan{ModelName: "Paused", Status: ModelStatusPaused}
	canceled := &ModelPlan{ModelName: "Canceled", Status: ModelStatusCanceled}

	plans := NewCommonWaiverModelPlans(uuid.New(), []*ModelPlan{draft, announced, active, ended, paused, canceled})

	assert.Equal(t, []*ModelPlan{draft, announced}, plans.InDevelopment())
	assert.Equal(t, []*ModelPlan{active}, plans.Active())
	assert.Equal(t, []*ModelPlan{ended}, plans.Ended())
	assert.True(t, plans.UsedInActiveModels())

	noActive := NewCommonWaiverModelPlans(uuid.New(), []*ModelPlan{draft, ended})
	assert.False(t, noActive.UsedInActiveModels())

	empty := NewCommonWaiverModelPlans(uuid.New(), nil)
	assert.Empty(t, empty.InDevelopment())
	assert.Empty(t, empty.Active())
	assert.Empty(t, empty.Ended())
	assert.False(t, empty.UsedInActiveModels())
}

// Every status should land in exactly one group, except PAUSED and CANCELED, which aren't in any group
func TestCommonWaiverModelPlansStatusCoverage(t *testing.T) {
	ungrouped := map[ModelStatus]bool{ModelStatusPaused: true, ModelStatusCanceled: true}

	for _, statuses := range ModelPlanStatusGroupToModelStatus {
		for _, status := range statuses {
			plans := NewCommonWaiverModelPlans(uuid.New(), []*ModelPlan{{Status: status}})
			groups := len(plans.InDevelopment()) + len(plans.Active()) + len(plans.Ended())

			if ungrouped[status] {
				assert.Equal(t, 0, groups, "status %s should not be in a group", status)
			} else {
				assert.Equal(t, 1, groups, "status %s should be in exactly one group", status)
			}
		}
	}
}
