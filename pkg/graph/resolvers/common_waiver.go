package resolvers

import (
	"context"

	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
)

// GetAllCommonWaiversByModelPlanID returns all common waivers via dataloader
// it takes an optional modelPlanID to provide contextual information about the waivers in relation to a model plan
func GetAllCommonWaiversByModelPlanID(ctx context.Context, modelPlanID *uuid.UUID) ([]*models.CommonWaiver, error) {
	// Translate a nil key to UUID nil, as we need a primitive type for translating results later
	var key uuid.UUID
	if modelPlanID != nil {
		key = *modelPlanID
	}
	return loaders.CommonWaiver.GetAllByModelPlanID.Load(ctx, key)
}

// CommonWaiverGetByID returns a common waiver by ID via dataloader
func CommonWaiverGetByID(ctx context.Context, id uuid.UUID) (*models.CommonWaiver, error) {
	return loaders.CommonWaiver.ByID.Load(ctx, id)
}

// CommonWaiversGetBySurveyQuestionField returns the common waivers linked to a waiver_assessment_survey
// column name (e.g. bundles_payments) via dataloader
func CommonWaiversGetBySurveyQuestionField(ctx context.Context, surveyQuestionField string) ([]*models.CommonWaiver, error) {
	return loaders.CommonWaiver.GetBySurveyQuestionField.Load(ctx, surveyQuestionField)
}
