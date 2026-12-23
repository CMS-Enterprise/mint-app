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

// CommonWaiverModelPlansGetByCommonWaiverID returns the model plans that will use a common waiver, wrapped so
// they are fetched once and split into status groups by the convenience fields
func CommonWaiverModelPlansGetByCommonWaiverID(ctx context.Context, commonWaiverID uuid.UUID) (*models.CommonWaiverModelPlans, error) {
	modelPlans, err := loaders.ModelPlan.ByCommonWaiverID.Load(ctx, commonWaiverID)
	if err != nil {
		return nil, err
	}
	return models.NewCommonWaiverModelPlans(commonWaiverID, modelPlans), nil
}
