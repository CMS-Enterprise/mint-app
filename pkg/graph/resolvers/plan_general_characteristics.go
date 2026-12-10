package resolvers

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/accesscontrol"
	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
)

// UpdatePlanGeneralCharacteristics implements resolver logic to update a plan general characteristics object
func UpdatePlanGeneralCharacteristics(logger *zap.Logger, id uuid.UUID, changes map[string]interface{}, principal authentication.Principal, store *storage.Store) (*models.PlanGeneralCharacteristics, error) {
	// Ensure that if we are updating the currentModelPlanID to a non-empty non-null value, that we are setting the
	// existingModelID to null and vice-versa.
	if _, ok := changes["currentModelPlanID"]; ok {
		if changes["currentModelPlanID"] != nil && changes["currentModelPlanID"] != "" {
			changes["existingModelID"] = nil
		}
	} else if _, ok := changes["existingModelID"]; ok {
		if changes["existingModelID"] != nil {
			changes["currentModelPlanID"] = nil
		}
	}

	// The pre-update, save, and post-update calls share a transaction so a failed save can never
	// leave the model plan task advanced or the edit partially committed.
	return sqlutils.WithTransaction(store, func(tx *sqlx.Tx) (*models.PlanGeneralCharacteristics, error) {
		// Read once to find the model plan this section belongs to
		section, err := storage.PlanGeneralCharacteristicsGetByID(tx, logger, id)
		if err != nil {
			return nil, err
		}

		// Authorize before taking the plan-row lock, so a non-collaborator can't take (or queue behind) it
		if err := accesscontrol.ErrorIfNotCollaborator(section, logger, principal, tx); err != nil {
			return nil, err
		}

		// Concurrent saves must not compare key characteristics against a stale snapshot, so lock the
		// model plan and then read the section again. Manual task completion takes the same lock.
		if _, err := storage.ModelPlanGetByIDForUpdate(tx, section.ModelPlanID); err != nil {
			return nil, err
		}

		existing, err := storage.PlanGeneralCharacteristicsGetByID(tx, logger, id)
		if err != nil {
			return nil, err
		}

		// hold onto these for post-save trigger checks
		oldKeyCharacteristics := slices.Clone(existing.KeyCharacteristics)

		err = BaseTaskListSectionPreUpdate(logger, existing, changes, principal, tx)
		if err != nil {
			return nil, err
		}

		retGeneralCharacteristics, err := storage.PlanGeneralCharacteristicsUpdate(tx, logger, existing)
		if err != nil {
			return nil, err
		}

		if err := updatePlanTaskStateOnKeyCharacteristicsSync(
			context.Background(),
			tx,
			logger,
			existing.ModelPlanID,
			oldKeyCharacteristics,
			retGeneralCharacteristics.KeyCharacteristics,
			principal,
		); err != nil {
			return nil, err
		}

		if err := BaseTaskListSectionAfterUpdate(
			context.Background(),
			tx,
			logger,
			existing.ModelPlanID,
			principal,
			nil,
			email.AddressBook{},
		); err != nil {
			return nil, err
		}

		return retGeneralCharacteristics, nil
	})
}

// PlanGeneralCharacteristicsGetByModelPlanIDLOADER implements resolver logic to get plan general characteristics by a model plan ID using a data loader
func PlanGeneralCharacteristicsGetByModelPlanIDLOADER(ctx context.Context, modelPlanID uuid.UUID) (*models.PlanGeneralCharacteristics, error) {
	allLoaders, err := loaders.Loaders(ctx)
	if err != nil {
		return nil, err
	}
	gcLoader := allLoaders.GeneralCharacteristicsLoader
	key := loaders.NewKeyArgs()
	key.Args["model_plan_id"] = modelPlanID

	thunk := gcLoader.Loader.Load(ctx, key)
	result, err := thunk()

	if err != nil {
		return nil, err
	}

	return result.(*models.PlanGeneralCharacteristics), nil
}

func PlanGeneralCharacteristicsGetExistingModelName(ctx context.Context, planGeneralCharacteristics *models.PlanGeneralCharacteristics) (*string, error) {
	if planGeneralCharacteristics.ExistingModelID == nil && planGeneralCharacteristics.CurrentModelPlanID == nil {
		return nil, nil
	}

	if planGeneralCharacteristics.ExistingModelID != nil {
		existingModel, err := ExistingModelGetByIDLOADER(ctx, *planGeneralCharacteristics.ExistingModelID)
		if err != nil {
			return nil, err
		}

		return models.StringPointer(existingModel.ModelName), nil
	}

	if planGeneralCharacteristics.CurrentModelPlanID != nil {
		currentModel, err := ModelPlanGetByIDLOADER(ctx, *planGeneralCharacteristics.CurrentModelPlanID)
		if err != nil {
			return nil, err
		}

		return models.StringPointer(currentModel.ModelName), nil
	}

	return nil, nil
}
