package resolvers

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/accesscontrol"
	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
)

// Plan task status updates: MODEL_PLAN, DATA_EXCHANGE, MTO, and WAIVER_ASSESSMENT_SURVEY rows in
// plan_task are updated from multiple resolvers. This file is the source of truth for *when* each
// UpdatePlanTaskStatusOn* runs.
//
// Not every PlanTaskKey is calculated here. Some (e.g. TWO_PAGER) have no calculated state and are
// only ever changed by direct user action, via PlanTaskMarkComplete (plan_task.go) and the
// markPlanTaskComplete mutation. Whether a key is calculated (belongs in this file) or manually
// markable (goes through PlanTaskMarkComplete instead) is decided by
// models.PlanTaskKey.IsManuallyMarkable (pkg/models/plan_task.go) — add new calculated keys to a
// function here, and new manually-markable keys to that allow-list, not both.
//
// Task state logic:
//
//	MODEL_PLAN
//    - IN_PROGRESS — any model plan section status is not READY.
//    - COMPLETE — model plan status is CLEARED.
//	DATA_EXCHANGE
//    - IN_PROGRESS — DEA status is IN_PROGRESS.
//    - COMPLETE — DEA status is COMPLETE, or model status is CLEARED.
//	MTO
//    - IN_PROGRESS — MTO-related data is created or updated.
//    - COMPLETE — model plan status is ACTIVE.
//	WAIVER_ASSESSMENT_SURVEY
//    - IN_PROGRESS — waiver assessment survey status is IN_PROGRESS.
//    - COMPLETE — waiver assessment survey status is COMPLETE.
//	APPROVED_ICIP (manually markable, but its availability is calculated)
//    - UPCOMING — model status is before INTERNAL_CMMI_CLEARANCE.
//    - TO_DO — model status is INTERNAL_CMMI_CLEARANCE through ENDED.
//    - COMPLETE — set by the user; never overwritten by the calculation above.
//    - PAUSED / CANCELED model status leaves an existing state alone.
//	IDDOC_QUESTIONNAIRE (synced by database triggers, not by this file; see V306)
//    - NOT_NEEDED — the questionnaire is not needed and not complete.
//    - TO_DO / IN_PROGRESS — the questionnaire is needed and READY / IN_PROGRESS.
//    - COMPLETE — the questionnaire is complete, even if no longer needed, or it is needed and the
//      model status is CLEARED or later.
//    - PAUSED / CANCELED model status leaves an existing state alone.

// updatePlanTaskStateOnKeyCharacteristicsSync keeps characteristic-triggered tasks available
// only while their triggering characteristic is selected. Completion metadata is retained while
// hidden so a completed task can return to COMPLETE if the characteristic is selected again.
// The caller must hold the model plan row lock (storage.ModelPlanGetByIDForUpdate).
func updatePlanTaskStateOnKeyCharacteristicsSync(
	ctx context.Context,
	tx *sqlx.Tx,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	oldCharacteristics []string,
	newCharacteristics []string,
	principal authentication.Principal,
) error {
	previouslyNeededTaskKeys := models.PlanTaskKeysForCharacteristics(oldCharacteristics)
	currentlyNeededTaskKeys := models.PlanTaskKeysForCharacteristics(newCharacteristics)

	changedKeys := make(map[models.PlanTaskKey]bool)
	for key, needed := range previouslyNeededTaskKeys {
		if needed != currentlyNeededTaskKeys[key] {
			changedKeys[key] = true
		}
	}
	for key, needed := range currentlyNeededTaskKeys {
		if needed != previouslyNeededTaskKeys[key] {
			changedKeys[key] = true
		}
	}
	if len(changedKeys) == 0 {
		return nil
	}

	systemAccountID := constants.GetSystemAccountUUID()
	for key := range changedKeys {
		task, err := storage.PlanTaskGetByModelPlanIDAndKey(tx, logger, modelPlanID, key)
		if err != nil {
			return err
		}
		if task == nil {
			return fmt.Errorf("plan task not found for modelPlanID %s and key %s", modelPlanID, key)
		}

		if !currentlyNeededTaskKeys[key] {
			if task.State != models.PlanTaskStateNotNeeded {
				_, err = updatePlanTaskStateByKey(ctx, tx, logger, modelPlanID, key, models.PlanTaskStateNotNeeded, principal, systemAccountID, nil, email.AddressBook{})
			}
		} else if task.State == models.PlanTaskStateNotNeeded {
			newState := models.PlanTaskStateToDo
			// if we have a `completed_dts` timestamp on record, then we can put this task back into `COMPLETE`
			if task.CompletedDts != nil {
				newState = models.PlanTaskStateComplete
			}
			// Preserve the original completion date and actor when restoring a completed task.
			var result *models.PlanTaskWithPreviousState
			result, err = storage.PlanTaskUpdateStateByKey(tx, logger, modelPlanID, key, newState, task.CompletedBy, task.CompletedDts, systemAccountID, false)
			if err == nil && result != nil && result.PreviousState != models.PlanTaskStateToDo && newState == models.PlanTaskStateToDo {
				trySendPlanTaskNewAvailableNotifications(ctx, tx, logger, modelPlanID, &result.PlanTask, principal.Account().ID, nil, email.AddressBook{})
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// UpdatePlanTaskStateOnModelPlanStarted runs when a model plan section goes from READY to IN_PROGRESS.
func UpdatePlanTaskStateOnModelPlanStarted(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) error {
	_, err := updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyModelPlan, models.PlanTaskStateInProgress, principal, principal.Account().ID, nil, email.AddressBook{})
	return err
}

// updatePlanTaskStateOnModelCleared runs when model plan status becomes CLEARED: MODEL_PLAN and DATA_EXCHANGE tasks complete.
func updatePlanTaskStateOnModelCleared(
	ctx context.Context,
	tx *sqlx.Tx,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) ([]*models.PlanTaskWithPreviousState, error) {
	modelPlanState, err := calculateModelPlanTaskState(tx, logger, modelPlanID)
	if err != nil {
		return nil, err
	}
	modelPlanTask, err := updatePlanTaskStateByKey(ctx, tx, logger, modelPlanID, models.PlanTaskKeyModelPlan, modelPlanState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}

	dataExchangeState, err := calculateDataExchangeTaskState(tx, logger, modelPlanID)
	if err != nil {
		return nil, err
	}
	dataExchangeTask, err := updatePlanTaskStateByKey(ctx, tx, logger, modelPlanID, models.PlanTaskKeyDataExchange, dataExchangeState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}
	return []*models.PlanTaskWithPreviousState{modelPlanTask, dataExchangeTask}, nil
}

// UpdatePlanTaskStateOnModelNoLongerCleared runs when model plan status regresses from CLEARED:
// MODEL_PLAN and DATA_EXCHANGE tasks are recalculated from current section/DEA/model status.
func UpdatePlanTaskStateOnModelNoLongerCleared(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) ([]*models.PlanTaskWithPreviousState, error) {
	modelPlanState, err := calculateModelPlanTaskState(np, logger, modelPlanID)
	if err != nil {
		return nil, err
	}
	modelPlanTask, err := updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyModelPlan, modelPlanState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}

	dataExchangeState, err := calculateDataExchangeTaskState(np, logger, modelPlanID)
	if err != nil {
		return nil, err
	}

	dataExchangeTask, err := updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyDataExchange, dataExchangeState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}
	return []*models.PlanTaskWithPreviousState{modelPlanTask, dataExchangeTask}, nil
}

func calculateModelPlanTaskState(
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
) (models.PlanTaskState, error) {
	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		return "", err
	}

	if modelPlan.Status == models.ModelStatusCleared {
		return models.PlanTaskStateComplete, nil
	}

	basics, err := storage.PlanBasicsGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(basics) > 0 && basics[0] != nil && basics[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	timeline, err := storage.PlanTimelineGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(timeline) > 0 && timeline[0] != nil && timeline[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	key := loaders.NewKeyArgs()
	key.Args["model_plan_id"] = modelPlanID
	paramTableJSON, jsonErr := loaders.KeyArgsArray{key}.ToJSONArray()
	if jsonErr != nil {
		return "", *jsonErr
	}

	generalCharacteristics, err := storage.PlanGeneralCharacteristicsGetByModelPlanIDLOADER(np, logger, paramTableJSON)
	if err != nil {
		return "", err
	}
	if len(generalCharacteristics) > 0 && generalCharacteristics[0] != nil && generalCharacteristics[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	beneficiaries, err := storage.PlanBeneficiariesGetByModelPlanIDLOADER(np, logger, paramTableJSON)
	if err != nil {
		return "", err
	}
	if len(beneficiaries) > 0 && beneficiaries[0] != nil && beneficiaries[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	participantsAndProviders, err := storage.PlanParticipantsAndProvidersGetByModelPlanIDLOADER(np, logger, paramTableJSON)
	if err != nil {
		return "", err
	}
	if len(participantsAndProviders) > 0 && participantsAndProviders[0] != nil && participantsAndProviders[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	opsEvalAndLearning, err := storage.PlanOpsEvalAndLearningGetByModelPlanIDLOADER(np, logger, paramTableJSON)
	if err != nil {
		return "", err
	}
	if len(opsEvalAndLearning) > 0 && opsEvalAndLearning[0] != nil && opsEvalAndLearning[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	payments, err := storage.PlanPaymentsGetByModelPlanIDLOADER(np, logger, paramTableJSON)
	if err != nil {
		return "", err
	}
	if len(payments) > 0 && payments[0] != nil && payments[0].Status != models.TaskReady {
		return models.PlanTaskStateInProgress, nil
	}

	return models.PlanTaskStateToDo, nil
}

// UpdatePlanTaskStateOnDataExchangeApproachStarted runs when DEA status changes to IN_PROGRESS.
func UpdatePlanTaskStateOnDataExchangeApproachStarted(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) error {
	dataExchangeState, err := calculateDataExchangeTaskState(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyDataExchange, dataExchangeState, principal, principal.Account().ID, nil, email.AddressBook{})
	return err
}

// UpdatePlanTaskStateOnDataExchangeApproachComplete runs when the data exchange approach status changes to COMPLETE.
func UpdatePlanTaskStateOnDataExchangeApproachComplete(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	dataExchangeState, err := calculateDataExchangeTaskState(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyDataExchange, dataExchangeState, principal, principal.Account().ID, emailService, addressBook)
	return err
}

// UpdatePlanTaskStateOnDataExchangeApproachNoLongerComplete runs when DEA status regresses from COMPLETE:
// DATA_EXCHANGE task is recalculated from current DEA/model status.
func UpdatePlanTaskStateOnDataExchangeApproachNoLongerComplete(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	dataExchangeState, err := calculateDataExchangeTaskState(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyDataExchange, dataExchangeState, principal, principal.Account().ID, emailService, addressBook)
	return err
}

func calculateDataExchangeTaskState(
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
) (models.PlanTaskState, error) {
	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		return "", err
	}

	if modelPlan.Status == models.ModelStatusCleared {
		return models.PlanTaskStateComplete, nil
	}

	deas, err := storage.PlanDataExchangeApproachGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(deas) == 0 || deas[0] == nil {
		return models.PlanTaskStateToDo, nil
	}

	switch deas[0].Status {
	case models.DataExchangeApproachStatusComplete:
		return models.PlanTaskStateComplete, nil
	case models.DataExchangeApproachStatusInProgress:
		return models.PlanTaskStateInProgress, nil
	default:
		return models.PlanTaskStateToDo, nil
	}
}

// UpdatePlanTaskStateOnMTOStarted runs when MTO-related data is created or updated.
func UpdatePlanTaskStateOnMTOStarted(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) error {
	mtoState, err := calculateMTOTaskState(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyMto, mtoState, principal, principal.Account().ID, nil, email.AddressBook{})
	return err
}

// UpdatePlanTaskStateOnModelActive runs when model plan status changes to ACTIVE: MTO task completes.
func UpdatePlanTaskStateOnModelActive(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) ([]*models.PlanTaskWithPreviousState, error) {
	mtoState, err := calculateMTOTaskState(np, logger, modelPlanID)
	if err != nil {
		return nil, err
	}

	mtoTask, err := updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyMto, mtoState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}
	return []*models.PlanTaskWithPreviousState{mtoTask}, nil
}

// UpdatePlanTaskStateOnMTODataDeleted recalculates and applies MTO task status when MTO data is deleted.
func UpdatePlanTaskStateOnMTODataDeleted(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	mtoState, err := calculateMTOTaskState(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyMto, mtoState, principal, principal.Account().ID, emailService, addressBook)
	return err
}

// UpdatePlanTaskStateOnModelNoLongerActive runs when model plan status regresses from ACTIVE.
func UpdatePlanTaskStateOnModelNoLongerActive(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) ([]*models.PlanTaskWithPreviousState, error) {
	mtoState, err := calculateMTOTaskState(np, logger, modelPlanID)
	if err != nil {
		return nil, err
	}

	mtoTask, err := updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyMto, mtoState, principal, principal.Account().ID, nil, email.AddressBook{})
	if err != nil {
		return nil, err
	}
	return []*models.PlanTaskWithPreviousState{mtoTask}, nil
}

func calculateMTOTaskState(
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
) (models.PlanTaskState, error) {
	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		return "", err
	}

	if modelPlan.Status == models.ModelStatusActive {
		return models.PlanTaskStateComplete, nil
	}

	mtoCategories, err := storage.MTOCategoryGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(mtoCategories) > 0 {
		return models.PlanTaskStateInProgress, nil
	}

	mtoMilestones, err := storage.MTOMilestoneGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(mtoMilestones) > 0 {
		return models.PlanTaskStateInProgress, nil
	}

	mtoSolutions, err := storage.MTOSolutionGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	if len(mtoSolutions) > 0 {
		return models.PlanTaskStateInProgress, nil
	}

	return models.PlanTaskStateToDo, nil
}

// calculatePrepareForClearanceTaskState derives the PREPARE_FOR_CLEARANCE plan task state from
// clearance timing and section readiness (mirrors prepare_for_clearance.calculateStatus).
func calculatePrepareForClearanceTaskState(
	clearanceData *models.PrepareForClearanceResponse,
	now time.Time,
) models.PlanTaskState {
	if clearanceData.PlanTimelineClearanceStarts == nil {
		return models.PlanTaskStateUpcoming
	}

	triggerDts := clearanceData.PlanTimelineClearanceStarts.AddDate(0, 0, -models.PrepareForClearanceTriggerDays)
	if now.Before(triggerDts) {
		return models.PlanTaskStateUpcoming
	}

	if clearanceData.AllReadyForClearance {
		return models.PlanTaskStateComplete
	}

	if clearanceData.MostRecentClearanceDts != nil {
		return models.PlanTaskStateInProgress
	}

	return models.PlanTaskStateToDo
}

// syncPrepareForClearancePlanTaskState recalculates and persists the PREPARE_FOR_CLEARANCE task
// state. When the task should return to UPCOMING, section ready-for-clearance marks are cleared.
// attributedTo is credited in change history (typically the MINT system account).
func syncPrepareForClearancePlanTaskState(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	attributedTo uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	clearanceData, err := storage.ReadyForClearanceGetByModelPlanID(np, logger, modelPlanID)
	if err != nil {
		return err
	}

	newState := calculatePrepareForClearanceTaskState(clearanceData, time.Now())

	if newState == models.PlanTaskStateUpcoming {
		clearModifiedBy := attributedTo
		if principal != nil && principal.Account() != nil {
			clearModifiedBy = principal.Account().ID
		}
		if err := storage.ClearReadyForClearanceByModelPlanID(np, logger, modelPlanID, clearModifiedBy); err != nil {
			return err
		}
	}

	return applyPrepareForClearancePlanTaskState(
		ctx,
		np,
		logger,
		modelPlanID,
		newState,
		principal,
		attributedTo,
		emailService,
		addressBook,
	)
}

// applyPrepareForClearancePlanTaskState writes a target PREPARE_FOR_CLEARANCE task state.
func applyPrepareForClearancePlanTaskState(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	newState models.PlanTaskState,
	principal authentication.Principal,
	attributedTo uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	if principal != nil {
		if err := accesscontrol.ErrorIfNotCollaborator(models.NewModelPlanRelation(modelPlanID), logger, principal, np); err != nil {
			return err
		}
	}

	var completedBy *uuid.UUID
	var completedDts *time.Time
	if newState == models.PlanTaskStateComplete {
		completedBy = &attributedTo
		completedDts = helpers.PointerTo(time.Now().UTC())
	}

	result, err := storage.PlanTaskUpdateStateByKey(
		np,
		logger,
		modelPlanID,
		models.PlanTaskKeyPrepareForClearance,
		newState,
		completedBy,
		completedDts,
		attributedTo,
		false,
	)
	if err != nil {
		return err
	}
	if result == nil {
		return nil
	}

	didTransitionToDo := result.PreviousState == models.PlanTaskStateUpcoming && newState == models.PlanTaskStateToDo
	didTransitionToComplete := result.PreviousState != models.PlanTaskStateComplete && newState == models.PlanTaskStateComplete

	if didTransitionToComplete && principal != nil {
		trySendPlanTaskCompletedNotifications(ctx, np, logger, modelPlanID, &result.PlanTask, principal, emailService, addressBook)
	}
	if didTransitionToDo {
		trySendPlanTaskNewAvailableNotifications(ctx, np, logger, modelPlanID, &result.PlanTask, attributedTo, emailService, addressBook)
	}

	return nil
}

// UpdatePlanTaskStatusOnWaiverAssessmentStarted runs when the waiver assessment survey status changes.
func UpdatePlanTaskStatusOnWaiverAssessmentStarted(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	store *storage.Store,
	emailService oddmail.EmailService,
	emailAddressBook email.AddressBook,
) error {
	status, err := calculateWaiverAssessmentTaskStatus(np, logger, modelPlanID, store)
	if err != nil {
		return err
	}
	_, err = updatePlanTaskStateByKey(ctx, np, logger, modelPlanID, models.PlanTaskKeyWaiverAssessmentSurvey, status, principal, principal.Account().ID, emailService, emailAddressBook)
	return err
}

// calculateWaiverAssessmentTaskStatus derives the WAIVER_ASSESSMENT_SURVEY task status from the
// waiver_assessment_survey section status. Mirrors the DATA_EXCHANGE pattern.
func calculateWaiverAssessmentTaskStatus(
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	_ *storage.Store,
) (models.PlanTaskState, error) {
	surveys, err := storage.WaiverAssessmentSurveyGetByModelPlanIDLoader(np, logger, []uuid.UUID{modelPlanID})
	if err != nil {
		return "", err
	}
	// waiver_assessment_survey has UNIQUE(model_plan_id), so at most one row exists per plan.
	if len(surveys) == 0 || surveys[0] == nil {
		return models.PlanTaskStateToDo, nil
	}
	survey := surveys[0]

	switch survey.Status {
	case models.WaiverAssessmentSurveyStatusComplete:
		return models.PlanTaskStateComplete, nil
	case models.WaiverAssessmentSurveyStatusInProgress:
		return models.PlanTaskStateInProgress, nil
	default:
		return models.PlanTaskStateToDo, nil
	}
}

// UpdatePlanTaskStateOnPrepareForClearanceSync recalculates PREPARE_FOR_CLEARANCE after section or
// timeline changes.
func UpdatePlanTaskStateOnPrepareForClearanceSync(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	return syncPrepareForClearancePlanTaskState(
		ctx,
		np,
		logger,
		modelPlanID,
		principal,
		constants.GetSystemAccountUUID(),
		emailService,
		addressBook,
	)
}

// UpdatePlanTaskStateOnApprovedIcipSync recalculates the APPROVED_ICIP task after a model status
// change: UPCOMING before clearance starts, TO_DO once it has. A COMPLETE task is never changed, so
// completed work is kept if the status regresses. It returns nil when nothing changed so callers
// only act on real transitions.
func UpdatePlanTaskStateOnApprovedIcipSync(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	principal authentication.Principal,
) (*models.PlanTaskWithPreviousState, error) {
	task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, models.PlanTaskKeyApprovedIcip)
	if err != nil {
		return nil, err
	}
	if task == nil || task.State == models.PlanTaskStateComplete {
		return nil, nil
	}

	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		return nil, err
	}
	// PAUSED / CANCELED (or unknown) statuses say nothing about clearance progress: leave it alone.
	newState, ok := models.ApprovedIcipStateForModelStatus(modelPlan.Status)
	if !ok || newState == task.State {
		return nil, nil
	}

	// The read above is only a shortcut: another collaborator can mark the task COMPLETE before this
	// write, so the write itself refuses to overwrite a COMPLETE task.
	update, err := updatePlanTaskStateByKeyOpt(ctx, np, logger, modelPlanID, models.PlanTaskKeyApprovedIcip, newState, principal, constants.GetSystemAccountUUID(), nil, email.AddressBook{}, true)
	if err != nil || update == nil || update.PreviousState == update.State {
		return nil, err
	}
	return update, nil
}
