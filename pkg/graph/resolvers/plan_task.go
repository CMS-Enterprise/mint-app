package resolvers

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/accesscontrol"
	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/notifications"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
)

// PlanTaskGetByIDLOADER implements resolver logic to get a plan task by its ID using a data loader
func PlanTaskGetByIDLOADER(ctx context.Context, id uuid.UUID) (*models.PlanTask, error) {
	return loaders.PlanTask.ByID.Load(ctx, id)
}

// PlanTaskGetByModelPlanIDLOADER implements resolver logic to get plan tasks by model plan ID using a data loader
func PlanTaskGetByModelPlanIDLOADER(ctx context.Context, modelPlanID uuid.UUID) ([]*models.PlanTask, error) {
	return loaders.PlanTask.ByModelPlanID.Load(ctx, modelPlanID)
}

// updatePlanTaskStateByKey updates a plan task's state in a single conditional DB call (see
// storage.PlanTaskUpdateStateByKey) rather than reading the task first, comparing in Go, and
// writing - the DB itself skips the write when nothing would change, and returns the task's prior
// state alongside the new row so the transition (for notification purposes) can be determined
// without a separate read. attributedTo is who gets credited as the actor for this specific
// change (CompletedBy/ModifiedBy) in the database and, in turn, in Change History - it is usually
// principal.Account().ID, but callers cascading an automatic side effect (see
// activateUpcomingPlanTask) pass the MINT system account instead, since no one directly acted on
// that specific task. principal is always used for access control regardless of attributedTo.
func updatePlanTaskStateByKey(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	key models.PlanTaskKey,
	newState models.PlanTaskState,
	principal authentication.Principal,
	attributedTo uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) (*models.PlanTaskWithPreviousState, error) {
	return updatePlanTaskStateByKeyOpt(ctx, np, logger, modelPlanID, key, newState, principal, attributedTo, emailService, addressBook, false)
}

// updatePlanTaskStateByKeyOpt is updatePlanTaskStateByKey with preserveComplete: when true, a
// COMPLETE task is never overwritten, even if it was completed after the caller's own read. The
// check is part of the write itself, so it cannot race with a concurrent completion.
func updatePlanTaskStateByKeyOpt(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	key models.PlanTaskKey,
	newState models.PlanTaskState,
	principal authentication.Principal,
	attributedTo uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	preserveComplete bool,
) (*models.PlanTaskWithPreviousState, error) {
	if err := accesscontrol.ErrorIfNotCollaborator(models.NewModelPlanRelation(modelPlanID), logger, principal, np); err != nil {
		return nil, err
	}

	var (
		completedBy  *uuid.UUID
		completedDts *time.Time

		modifiedBy = attributedTo
	)

	if newState == models.PlanTaskStateComplete {
		completedBy = &attributedTo
		completedDts = new(time.Now().UTC())
	}

	if newState == models.PlanTaskStateNotNeeded {
		modifiedBy = constants.GetSystemAccountUUID()
		// retrieve existing task to preserve whatever data we can
		task, err := getPlanTaskByKeyAndModelID(np, logger, modelPlanID, key)
		if err != nil {
			return nil, err
		}

		completedBy = task.CompletedBy
		completedDts = task.CompletedDts
	}

	result, err := storage.PlanTaskUpdateStateByKey(np, logger, modelPlanID, key, newState, completedBy, completedDts, modifiedBy, preserveComplete)
	if err != nil {
		return nil, err
	}
	if result == nil {
		// Either a no-op (already at newState/completion metadata) or the task doesn't exist -
		// a plain lookup tells us which, and preserves the "not found" error below.
		task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, key)
		if err != nil {
			return nil, err
		}
		if task == nil {
			return nil, fmt.Errorf("plan task not found for modelPlanID %s and key %s", modelPlanID, key)
		}
		return &models.PlanTaskWithPreviousState{PlanTask: *task, PreviousState: task.State}, nil
	}

	didTransitionToDo := result.PreviousState != models.PlanTaskStateToDo && newState == models.PlanTaskStateToDo
	didTransitionToComplete := result.PreviousState != models.PlanTaskStateComplete && newState == models.PlanTaskStateComplete

	if didTransitionToComplete {
		trySendPlanTaskCompletedNotifications(ctx, np, logger, modelPlanID, &result.PlanTask, principal, emailService, addressBook)
	}
	if didTransitionToDo {
		trySendPlanTaskNewAvailableNotifications(ctx, np, logger, modelPlanID, &result.PlanTask, principal.Account().ID, emailService, addressBook)
	}

	return result, nil
}

// PrepareForClearanceActivateIfDue moves the PREPARE_FOR_CLEARANCE task for modelPlanID from
// UPCOMING to TO_DO, attributed to the MINT system account, once the plan is within
// models.PrepareForClearanceTriggerDays of its internal clearance start date. It's a no-op if the
// plan has no clearance start date set, or if that date is still further out than the trigger
// window - it re-checks the date itself rather than trusting the caller, so it's safe to call
// standalone (not just after storage.PlanTaskGetModelPlanIDsDueForPrepareForClearance has already
// filtered). Like activateUpcomingPlanTask, the actual state transition goes through
// storage.PlanTaskActivateUpcoming - a single conditional UPDATE that's a no-op if the task isn't
// currently UPCOMING (already activated or doesn't exist) - rather than a separate fetch-then-check
// followed by a write. Called by PrepareForClearanceJob (see pkg/worker) rather than a user-facing
// mutation, since this transition is purely time-triggered rather than the result of a discrete
// user action - there's no acting principal to attribute the change to or check access against, so
// unlike updatePlanTaskStateByKey this writes directly via the store layer instead of going through
// BaseStructPreUpdate.
func PrepareForClearanceActivateIfDue(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	systemAccountID := constants.GetSystemAccountUUID()
	return syncPrepareForClearancePlanTaskState(
		ctx,
		np,
		logger,
		modelPlanID,
		nil,
		systemAccountID,
		emailService,
		addressBook,
	)
}

func getPlanTaskNewState(tx *sqlx.Tx, logger *zap.Logger,
	modelPlan *models.ModelPlan, key models.PlanTaskKey, isComplete bool) (models.PlanTaskState, error) {
	if isComplete {
		return models.PlanTaskStateComplete, nil
	}

	if key == models.PlanTaskKeyApprovedIcip {
		// PAUSED / CANCELED don't record whether clearance had started, so unmarking defaults to
		// UPCOMING rather than putting a plan paused before clearance under Current. Known trade-off:
		// a plan paused after clearance began also lands in UPCOMING until its status changes.
		if state, ok := models.ApprovedIcipStateForModelStatus(modelPlan.Status); ok {
			return state, nil
		}
		return models.PlanTaskStateUpcoming, nil
	}

	if triggerKey := key.ActivationTrigger(); triggerKey != "" {
		task, err := storage.PlanTaskGetByModelPlanIDAndKey(tx, logger, modelPlan.ID, triggerKey)
		if err != nil {
			return "", err
		}

		if task.State != models.PlanTaskStateComplete {
			return models.PlanTaskStateUpcoming, nil
		}

	}

	return models.PlanTaskStateToDo, nil
}

// PlanTaskMarkComplete directly sets a manually-markable plan task's status to COMPLETE or TO_DO/UPCOMING.
// Unlike the calculated task keys (MODEL_PLAN, MTO, DATA_EXCHANGE), which are derived from other
// model state and updated via updatePlanTaskStateByKey's other callers, manually-markable keys
// (see models.PlanTaskKey.IsManuallyMarkable) have no calculated status and are only ever changed
// by direct user action, so a key is rejected here if it isn't on that allow-list.
//
// Marking a key complete may also activate another task (see models.PlanTaskKey.ActivationTargets),
// moving it from UPCOMING to TO_DO. Marking APPROVED_ICIP incomplete restores the state implied by
// the model status (UPCOMING before clearance, TO_DO after) rather than always TO_DO.
func PlanTaskMarkComplete(
	ctx context.Context,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	key models.PlanTaskKey,
	isComplete bool,
	principal authentication.Principal,
	store *storage.Store,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) (*models.PlanTask, error) {
	if !key.IsManuallyMarkable() {
		return nil, fmt.Errorf("plan task key %s can not be manually marked complete", key)
	}

	return sqlutils.WithTransaction[models.PlanTask](store, func(tx *sqlx.Tx) (*models.PlanTask, error) {
		// Authorize before any data access, including the plan-row lock taken below, so a
		// non-collaborator can't take (or queue behind) that lock before being rejected.
		if err := accesscontrol.ErrorIfNotCollaborator(models.NewModelPlanRelation(modelPlanID), logger, principal, tx); err != nil {
			return nil, err
		}

		modelPlan, err := storage.ModelPlanGetByIDForUpdate(tx, modelPlanID)
		if err != nil {
			return nil, err
		}

		task, err := getPlanTaskByKeyAndModelID(tx, logger, modelPlanID, key)
		if err != nil {
			return nil, err
		}
		if task.State == models.PlanTaskStateNotNeeded {
			return nil, fmt.Errorf("plan task %s is not needed for model plan %s", key, modelPlanID)
		}

		newState, err := getPlanTaskNewState(tx, logger, modelPlan, key, isComplete)
		if err != nil {
			return nil, err
		}

		result, err := updatePlanTaskStateByKey(ctx, tx, logger, modelPlanID, key, newState, principal, principal.Account().ID, emailService, addressBook)
		if err != nil {
			return nil, err
		}

		if isComplete {
			if targetKeys, ok := key.ActivationTargets(); ok {
				for _, targetKey := range targetKeys {
					if err := activateUpcomingPlanTask(ctx, tx, logger, modelPlanID, targetKey, principal, emailService, addressBook); err != nil {
						return nil, err
					}
				}
			}
		} else {
			if targetKeys, ok := key.ActivationTargets(); ok {
				for _, targetKey := range targetKeys {
					if err := deactivateToDoPlanTask(ctx, tx, logger, modelPlanID, targetKey, principal, emailService, addressBook); err != nil {
						return nil, err
					}
				}
			}
		}

		return &result.PlanTask, nil
	})
}

// activateUpcomingPlanTask moves a plan task from UPCOMING to TO_DO via a single conditional
// update (see storage.PlanTaskActivateUpcoming). It is a no-op if the task isn't currently
// UPCOMING (already activated, has otherwise progressed, or doesn't exist), since activation must
// never regress a task that has already moved on. The change is attributed to the MINT system
// account rather than principal (the user who triggered the cascade by completing another task),
// since no one directly acted on this specific task - see updatePlanTaskStateByKey.
func activateUpcomingPlanTask(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	key models.PlanTaskKey,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	task, err := storage.PlanTaskActivateUpcoming(np, logger, modelPlanID, key, constants.GetSystemAccountUUID())
	if err != nil {
		return err
	}
	if task == nil {
		return nil
	}

	trySendPlanTaskNewAvailableNotifications(ctx, np, logger, modelPlanID, task, principal.Account().ID, emailService, addressBook)
	return nil
}

// deactivateToDoPlanTask moves a plan task from TO_DO to UPCOMING via a single conditional
func deactivateToDoPlanTask(
	ctx context.Context,
	tx *sqlx.Tx,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	key models.PlanTaskKey,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) error {
	_, err := updatePlanTaskStateByKeyOpt(
		ctx,
		tx,
		logger,
		modelPlanID,
		key,
		models.PlanTaskStateUpcoming,
		principal,
		constants.GetSystemAccountUUID(),
		emailService,
		addressBook,
		true,
	)
	return err
}

// planTaskNotificationRecipientsByRole gets lists of both all model leads (regardless of settings) and non-model-leads (respecting settings) for notification purposes
func planTaskNotificationRecipientsByRole(
	logger *zap.Logger,
	np sqlutils.NamedPreparer,
	modelPlanID uuid.UUID,
	recipients []*models.UserAccountAndNotificationPreferences,
) ([]*models.UserAccountAndNotificationPreferences, []*models.UserAccountAndNotificationPreferences, error) {
	collaborators, err := storage.PlanCollaboratorGetByModelPlanID(np, logger, modelPlanID)
	if err != nil {
		return nil, nil, err
	}

	modelLeadByUserID := map[uuid.UUID]bool{}
	for _, collaborator := range collaborators {
		teamRoles := models.ConvertEnums[models.TeamRole](collaborator.TeamRoles)
		if lo.Contains(teamRoles, models.TeamRoleModelLead) {
			modelLeadByUserID[collaborator.UserID] = true
		}
	}

	var (
		leadRecipients    []*models.UserAccountAndNotificationPreferences
		nonLeadRecipients []*models.UserAccountAndNotificationPreferences
	)
	for _, recipient := range recipients {
		if modelLeadByUserID[recipient.ID] {
			// force model leads to receive notifications, they cannot opt out of notifications where they are model leads
			recipient.PreferenceFlags = models.UserNotificationPreferenceFlags{
				models.UserNotificationPreferenceInApp,
				models.UserNotificationPreferenceEmail,
			}
			leadRecipients = append(leadRecipients, recipient)
		} else {
			nonLeadRecipients = append(nonLeadRecipients, recipient)
		}
	}

	return leadRecipients, nonLeadRecipients, nil
}

func trySendPlanTaskNewAvailableNotifications(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	actorID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	trySendPlanTaskNewAvailableNotificationsParts(ctx, np, logger, modelPlanID, task, actorID, emailService, addressBook, true)
}

// getIDDOCQuestionnaireTaskState returns the current state of the model plan's IDDOC_QUESTIONNAIRE
// task, or "" if it can't be read. The task is moved by a database trigger, so callers read it
// before and after a write that can change it, and pass both to
// trySendIDDOCQuestionnaireTaskAvailableNotification.
func getIDDOCQuestionnaireTaskState(
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
) models.PlanTaskState {
	task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, models.PlanTaskKeyIddocQuestionnaire)
	if err != nil {
		logger.Error("failed to get IDDOC questionnaire task state", zap.Error(err))
		return ""
	}
	if task == nil {
		return ""
	}
	return task.State
}

// trySendIDDOCQuestionnaireTaskAvailableNotification creates the in-app "new task available"
// notification and sends the "new task available" email if the IDDOC_QUESTIONNAIRE task moved to
// TO_DO since previousState was read. The database trigger that moves the task can't send
// notifications itself.
func trySendIDDOCQuestionnaireTaskAvailableNotification(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	previousState models.PlanTaskState,
	actorID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	if previousState == "" || previousState == models.PlanTaskStateToDo {
		return
	}
	task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, models.PlanTaskKeyIddocQuestionnaire)
	if err != nil {
		logger.Error("failed to get IDDOC questionnaire task", zap.Error(err))
		return
	}
	if task == nil || task.State != models.PlanTaskStateToDo {
		return
	}
	trySendPlanTaskNewAvailableNotifications(ctx, np, logger, modelPlanID, task, actorID, emailService, addressBook)
}

// trySendIDDOCQuestionnaireTaskCompletedEmail sends the "task completed" email if the
// IDDOC_QUESTIONNAIRE task moved to COMPLETE since previousState was read. The in-app notification
// for the questionnaire's completion is created separately (see TrySendIDDOCQuestionnaireNotifications).
func trySendIDDOCQuestionnaireTaskCompletedEmail(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	previousState models.PlanTaskState,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	if previousState == "" || previousState == models.PlanTaskStateComplete {
		return
	}
	task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, models.PlanTaskKeyIddocQuestionnaire)
	if err != nil {
		logger.Error("failed to get IDDOC questionnaire task", zap.Error(err))
		return
	}
	if task == nil || task.State != models.PlanTaskStateComplete {
		return
	}
	trySendPlanTaskCompletedEmails(ctx, np, logger, modelPlanID, task, principal, emailService, addressBook)
}

func trySendPlanTaskNewAvailableEmails(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	actorID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	trySendPlanTaskNewAvailableNotificationsParts(ctx, np, logger, modelPlanID, task, actorID, emailService, addressBook, false)
}

func trySendPlanTaskNewAvailableNotificationsParts(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	actorID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	createInApp bool,
) {
	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		logger.Error("failed to create new task available notifications", zap.Error(err))
		return
	}

	recipients, err := storage.UserAccountGetNotificationPreferencesForNewTaskAdded(np, modelPlanID)
	if err != nil {
		logger.Error("failed to get new task available notification preferences", zap.Error(err))
		return
	}

	leadRecipients, nonLeadRecipients, err := planTaskNotificationRecipientsByRole(logger, np, modelPlanID, recipients)
	if err != nil {
		logger.Error("failed to get new task available model lead recipients", zap.Error(err))
		return
	}

	nonLeadEmailRecipients, nonLeadInAppRecipients := models.FilterNotificationPreferences(nonLeadRecipients)
	inAppRecipients := append(leadRecipients, nonLeadInAppRecipients...)
	if createInApp && len(inAppRecipients) > 0 {
		_, err = notifications.ActivityNewTaskAddedCreate(
			ctx,
			actorID,
			np,
			inAppRecipients,
			modelPlanID,
			task,
		)
		if err != nil {
			logger.Error("failed to create new task available in-app notification", zap.Error(err))
		}
	}

	if emailService == nil {
		return
	}

	// leads skip FilterNotificationPreferences (they can't opt out), so check they can receive email here
	leadEmails := lo.FilterMap(leadRecipients, func(recipient *models.UserAccountAndNotificationPreferences, _ int) (string, bool) {
		return recipient.Email, recipient.CanReceiveEmail()
	})

	nonLeadEmails := lo.FilterMap(nonLeadEmailRecipients, func(recipient *models.UserAccountAndNotificationPreferences, _ int) (string, bool) {
		return recipient.Email, recipient.Email != ""
	})

	if len(leadEmails) == 0 && len(nonLeadEmails) == 0 {
		return
	}

	subjectContent := email.PlanTaskNewAvailableSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.PlanTaskNewAvailableBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		ModelID:       modelPlanID.String(),
		ModelName:     modelPlan.ModelName,
		TaskList:      []string{task.Key.DisplayName()},
	}

	if len(leadEmails) > 0 {
		bodyContent.IsModelLead = true
		emailSubject, emailBody, err := email.PlanTask.NewAvailable.GetContent(subjectContent, bodyContent)
		if err != nil {
			logger.Error("failed to build new task available model lead email notification", zap.Error(err))
		} else {
			go func() {
				err := emailService.Send(
					addressBook.DefaultSender,
					nil,
					nil,
					emailSubject,
					"text/html",
					emailBody,
					oddmail.WithBCC(leadEmails),
				)
				if err != nil {
					logger.Error("failed to send new task available model lead email notification", zap.Error(err))
				}
			}()
		}
	}

	if len(nonLeadEmails) > 0 {
		bodyContent.IsModelLead = false
		emailSubject, emailBody, err := email.PlanTask.NewAvailable.GetContent(subjectContent, bodyContent)
		if err != nil {
			logger.Error("failed to build new task available email notification", zap.Error(err))
		} else {
			go func() {
				err := emailService.Send(
					addressBook.DefaultSender,
					nil,
					nil,
					emailSubject,
					"text/html",
					emailBody,
					oddmail.WithBCC(nonLeadEmails),
				)
				if err != nil {
					logger.Error("failed to send new task available email notification", zap.Error(err))
				}
			}()
		}
	}
}

func trySendPlanTaskCompletedNotifications(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	trySendPlanTaskCompletedNotificationsParts(ctx, np, logger, modelPlanID, task, principal, emailService, addressBook, true)
}

func trySendPlanTaskCompletedEmails(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	trySendPlanTaskCompletedNotificationsParts(ctx, np, logger, modelPlanID, task, principal, emailService, addressBook, false)
}

func trySendPlanTaskCompletedNotificationsParts(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	task *models.PlanTask,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	createInApp bool,
) {
	modelPlan, err := storage.ModelPlanGetByID(np, logger, modelPlanID)
	if err != nil {
		logger.Error("failed to create task completed notifications", zap.Error(err))
		return
	}

	recipients, err := storage.UserAccountGetNotificationPreferencesForTaskCompleted(np, modelPlanID)
	if err != nil {
		logger.Error("failed to get task completed notification preferences", zap.Error(err))
		return
	}

	leadRecipients, nonLeadRecipients, err := planTaskNotificationRecipientsByRole(logger, np, modelPlanID, recipients)
	if err != nil {
		logger.Error("failed to get task completed model lead recipients", zap.Error(err))
		return
	}

	// we only want to filter our non-leads. all leads receive these notifications regardless of their settings
	nonLeadEmailRecipients, nonLeadInAppRecipients := models.FilterNotificationPreferences(nonLeadRecipients)
	inAppRecipients := append(leadRecipients, nonLeadInAppRecipients...)
	if createInApp && len(inAppRecipients) > 0 {
		_, err = notifications.ActivityTaskCompletedCreate(
			ctx,
			principal.Account().ID,
			np,
			inAppRecipients,
			modelPlanID,
			task,
			principal.Account().ID,
		)
		if err != nil {
			logger.Error("failed to create task completed in-app notification", zap.Error(err))
		}
	}

	if emailService == nil {
		return
	}

	// leads skip FilterNotificationPreferences (they can't opt out), so check they can receive email here
	leadEmails := lo.FilterMap(leadRecipients, func(recipient *models.UserAccountAndNotificationPreferences, _ int) (string, bool) {
		return recipient.Email, recipient.CanReceiveEmail()
	})

	nonLeadEmails := lo.FilterMap(nonLeadEmailRecipients, func(recipient *models.UserAccountAndNotificationPreferences, _ int) (string, bool) {
		return recipient.Email, recipient.Email != ""
	})

	if len(leadEmails) == 0 && len(nonLeadEmails) == 0 {
		return
	}

	subjectContent := email.PlanTaskCompletedSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.PlanTaskCompletedBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		ModelID:       modelPlanID.String(),
		ModelName:     modelPlan.ModelName,
		TaskName:      task.Key.DisplayName(),
	}

	// send lead email (one email with all leads BCC'd)
	if len(leadEmails) > 0 {
		bodyContent.IsModelLead = true
		emailSubject, emailBody, err := email.PlanTask.Completed.GetContent(subjectContent, bodyContent)
		if err != nil {
			logger.Error("failed to build task completed model lead email notification", zap.Error(err))
		} else {
			go func() {
				err := emailService.Send(
					addressBook.DefaultSender,
					nil,
					nil,
					emailSubject,
					"text/html",
					emailBody,
					oddmail.WithBCC(leadEmails),
				)
				if err != nil {
					logger.Error("failed to send task completed model lead email notification", zap.Error(err))
				}
			}()
		}
	}

	// send non-lead email (one email with all non-leads BCC'd, but only those with the notification settings)
	if len(nonLeadEmails) > 0 {
		bodyContent.IsModelLead = false
		emailSubject, emailBody, err := email.PlanTask.Completed.GetContent(subjectContent, bodyContent)
		if err != nil {
			logger.Error("failed to build task completed email notification", zap.Error(err))
		} else {
			go func() {
				err := emailService.Send(
					addressBook.DefaultSender,
					nil,
					nil,
					emailSubject,
					"text/html",
					emailBody,
					oddmail.WithBCC(nonLeadEmails),
				)
				if err != nil {
					logger.Error("failed to send task completed email notification", zap.Error(err))
				}
			}()
		}
	}
}

func getPlanTaskByKeyAndModelID(np sqlutils.NamedPreparer, logger *zap.Logger, modelPlanID uuid.UUID, taskKey models.PlanTaskKey) (*models.PlanTask, error) {
	task, err := storage.PlanTaskGetByModelPlanIDAndKey(np, logger, modelPlanID, taskKey)
	if err != nil {
		return nil, err
	}

	if task == nil {
		return nil, fmt.Errorf("no task found by key: %s", taskKey)
	}

	return task, nil
}
