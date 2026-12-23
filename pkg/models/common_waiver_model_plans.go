package models

import (
	"github.com/google/uuid"
	"github.com/samber/lo"
)

// commonWaiverModelPlansInDevelopmentStatuses are the model statuses before ACTIVE.
// PAUSED and CANCELED aren't part of any group.
var commonWaiverModelPlansInDevelopmentStatuses = []ModelStatus{
	ModelStatusPlanDraft,
	ModelStatusPlanComplete,
	ModelStatusIcipComplete,
	ModelStatusInternalCmmiClearance,
	ModelStatusCmsClearance,
	ModelStatusHhsClearance,
	ModelStatusOmbAsrfClearance,
	ModelStatusCleared,
	ModelStatusAnnounced,
}

// CommonWaiverModelPlans wraps the model plans that will use a common waiver. The plans are fetched once,
// and the methods below split them into status groups.
type CommonWaiverModelPlans struct {
	CommonWaiverID uuid.UUID    `json:"commonWaiverID"`
	ModelPlans     []*ModelPlan `json:"modelPlans"`
}

// NewCommonWaiverModelPlans returns a new CommonWaiverModelPlans object
func NewCommonWaiverModelPlans(commonWaiverID uuid.UUID, modelPlans []*ModelPlan) *CommonWaiverModelPlans {
	return &CommonWaiverModelPlans{
		CommonWaiverID: commonWaiverID,
		ModelPlans:     modelPlans,
	}
}

// InDevelopment returns the model plans with a status before ACTIVE
func (c *CommonWaiverModelPlans) InDevelopment() []*ModelPlan {
	return c.withStatuses(commonWaiverModelPlansInDevelopmentStatuses...)
}

// Active returns the model plans with an ACTIVE status
func (c *CommonWaiverModelPlans) Active() []*ModelPlan {
	return c.withStatuses(ModelStatusActive)
}

// Ended returns the model plans with an ENDED status
func (c *CommonWaiverModelPlans) Ended() []*ModelPlan {
	return c.withStatuses(ModelStatusEnded)
}

// UsedInActiveModels returns true when at least one ACTIVE model plan will use the common waiver
func (c *CommonWaiverModelPlans) UsedInActiveModels() bool {
	return len(c.Active()) >= 1
}

func (c *CommonWaiverModelPlans) withStatuses(statuses ...ModelStatus) []*ModelPlan {
	return lo.Filter(c.ModelPlans, func(plan *ModelPlan, _ int) bool {
		return lo.Contains(statuses, plan.Status)
	})
}
