package resolvers

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/samber/lo"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/echimpcache"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/notifications"
	"github.com/cms-enterprise/mint-app/pkg/s3"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
	"github.com/cms-enterprise/mint-app/pkg/userhelpers"
)

// ModelPlanRecentEditTables is a list of tables that are used to determine the most recent edits to a model plan.
var ModelPlanRecentEditTables = []models.TableName{
	models.TNModelPlan,

	models.TNPlanBasics,
	models.TNPlanBeneficiaries,
	models.TNPlanCollaborator,
	models.TNPlanDocument,
	models.TNPlanGeneralCharacteristics,
	models.TNPlanOpsEvalAndLearning,
	models.TNPlanParticipantsAndProviders,
	models.TNPlanPayments,
	// we purposely exclude the tag table.

	models.TNPlanDataExchangeApproach,

	models.TNMTOCategory,
	models.TNMTOMilestone,
	models.TNMTOSolution,
	models.TNMTOMilestoneSolutionLink,
	models.TNMTOInfo,
	models.TNMTOTemplate,
	//exclude suggestedMilestone

	models.TNPlanTimeline,
	models.TNCustomTimelineDate,
}

// ModelPlanRecentEditsExcludedFields is a list of fields that are excluded from the recent edits query for model plans.
var ModelPlanRecentEditsExcludedFields = []string{"previous_suggested_phase"}

// ModelPlanCreate implements resolver logic to create a model plan, and send relevant notifications about it's creation
// It also creates a record for all the task list items at the same time.
// It utilizes transactions to ensure that the data can be rolled back if there is an error at any point along the way.
func ModelPlanCreate(
	ctx context.Context,
	logger *zap.Logger,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	modelName string,
	id *uuid.UUID,
	store *storage.Store,
	principal authentication.Principal,
	getAccountInformation userhelpers.GetAccountInfoFunc,
) (*models.ModelPlan, error) {

	var newModelPlanEmailPrefs []*models.UserAccountAndNotificationPreferences

	newPlan, err := sqlutils.WithTransaction[models.ModelPlan](store, func(tx *sqlx.Tx) (*models.ModelPlan, error) {
		plan := models.NewModelPlan(principal.Account().ID, modelName)
		if id != nil {
			plan.ID = *id
		}

		err := BaseStructPreCreate(logger, plan, principal, store, false) //We don't check access here, because the user can't yet be a collaborator. Collaborators are created after ModelPlan initiation.
		if err != nil {
			return nil, err
		}

		userAccount := principal.Account()

		createdPlan, err := storage.ModelPlanCreate(tx, logger, plan)
		if err != nil {
			return nil, err
		}

		// Create default tasks for the model plan.
		for _, defaultTask := range models.DefaultPlanTasks {
			task := models.NewPlanTask(userAccount.ID, createdPlan.ID, defaultTask.Key, defaultTask.State)
			_, err = storage.PlanTaskCreate(tx, logger, task)
			if err != nil {
				return nil, err
			}
		}

		baseTaskListUser := models.NewBaseTaskListSection(userAccount.ID, createdPlan.ID)

		// Create a default plan basics object
		basics := models.NewPlanBasics(baseTaskListUser)

		_, err = storage.PlanBasicsCreate(tx, logger, basics)
		if err != nil {
			return nil, err
		}

		// Create a default plan general characteristics object
		generalCharacteristics := models.NewPlanGeneralCharacteristics(baseTaskListUser)

		_, err = storage.PlanGeneralCharacteristicsCreate(tx, logger, generalCharacteristics)
		if err != nil {
			return nil, err
		}

		// Create a default Plan Beneficiaries object
		beneficiaries := models.NewPlanBeneficiaries(baseTaskListUser)

		_, err = storage.PlanBeneficiariesCreate(tx, logger, beneficiaries)
		if err != nil {
			return nil, err
		}

		//Create a default Plan Participants and Providers object
		participantsAndProviders := models.NewPlanParticipantsAndProviders(baseTaskListUser)

		_, err = storage.PlanParticipantsAndProvidersCreate(tx, logger, participantsAndProviders)
		if err != nil {
			return nil, err
		}

		//Create default Plan OpsEvalAndLearning object
		opsEvalAndLearning := models.NewPlanOpsEvalAndLearning(baseTaskListUser)

		_, err = storage.PlanOpsEvalAndLearningCreate(tx, logger, opsEvalAndLearning)
		if err != nil {
			return nil, err
		}

		//Create default PlanPayments object
		planPayments := models.NewPlanPayments(baseTaskListUser)

		_, err = storage.PlanPaymentsCreate(tx, logger, planPayments)
		if err != nil {
			return nil, err
		}

		// Create default Plan Data Exchange Approach object
		dataExchangeApproach := models.NewPlanDataExchangeApproach(baseTaskListUser.CreatedBy, baseTaskListUser.ModelPlanID)

		_, err = storage.PlanDataExchangeApproachCreate(tx, logger, dataExchangeApproach)
		if err != nil {
			return nil, err
		}

		mtoInfo := models.NewMTOInfo(baseTaskListUser.CreatedBy, baseTaskListUser.ModelPlanID)
		_, err = storage.MTOInfoCreate(tx, logger, mtoInfo)
		if err != nil {
			return nil, err
		}

		// Create default IDDOC Questionnaire object
		iddocQuestionnaire := models.NewIDDOCQuestionnaire(baseTaskListUser.CreatedBy, baseTaskListUser.ModelPlanID)

		_, err = storage.IDDOCQuestionnaireCreate(tx, logger, iddocQuestionnaire)
		if err != nil {
			return nil, err
		}

		// Create default Waiver Assessment Survey object
		waiverAssessmentSurvey := models.NewWaiverAssessmentSurvey(baseTaskListUser.CreatedBy, baseTaskListUser.ModelPlanID)

		_, err = storage.WaiverAssessmentSurveyCreate(tx, logger, waiverAssessmentSurvey)
		if err != nil {
			return nil, err
		}

		// Create a default planTimeline object
		planTimeline := models.NewPlanTimeline(baseTaskListUser)

		_, err = storage.PlanTimelineCreate(tx, logger, planTimeline)
		if err != nil {
			return nil, err
		}

		// Create an initial collaborator for the plan
		_, _, err = PlanCollaboratorCreate(
			ctx,
			tx,
			store,
			logger,
			nil,
			email.AddressBook{},
			&model.PlanCollaboratorCreateInput{
				ModelPlanID: createdPlan.ID,
				UserName:    *userAccount.Username,
				TeamRoles:   []models.TeamRole{models.TeamRoleModelLead},
			},
			principal,
			false,
			getAccountInformation,
			false,
		)
		if err != nil {
			return nil, err
		}

		notifPreferences, err := storage.UserAccountNotificationPreferencesNewModelPlan(tx)
		if err != nil {
			return nil, err
		}

		newModelPlanEmailPrefs, _ = models.FilterNotificationPreferences(notifPreferences)

		_, err = notifications.ActivityNewModelPlanCreate(
			ctx,
			tx,
			principal.Account().ID,
			plan.ID,
			notifPreferences,
		)
		if err != nil {
			return nil, err
		}

		return createdPlan, nil
	})
	if err != nil {
		return nil, err
	}

	if emailService != nil {
		go func() {
			sendEmailErr := sendModelPlanCreatedEmail(
				ctx,
				emailService,
				addressBook,
				[]string{addressBook.MINTTeamEmail},
				newPlan,
				false,
			)
			if sendEmailErr != nil {
				logger.Error("failed to send model plan created email to dev team", zap.String(
					"createdPlanID",
					newPlan.ID.String(),
				), zap.Error(sendEmailErr))
			}
		}()

		receiverEmails := lo.Map(
			newModelPlanEmailPrefs,
			func(pref *models.UserAccountAndNotificationPreferences, _ int) string {
				return pref.Email
			},
		)

		go func() {
			sendEmailErr := sendModelPlanCreatedEmail(
				ctx,
				emailService,
				addressBook,
				receiverEmails,
				newPlan,
				true,
			)
			if sendEmailErr != nil {
				logger.Error("failed to send model plan created email to user", zap.String(
					"createdPlanID",
					newPlan.ID.String(),
				), zap.Error(sendEmailErr))
			}
		}()
	}

	return newPlan, err
}

func sendModelPlanCreatedEmail(
	ctx context.Context,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	receiverEmails []string,
	modelPlan *models.ModelPlan,
	isGeneralUser bool,
) error {
	createdByAccount, err := modelPlan.CreatedByUserAccount(ctx)
	if err != nil {
		return fmt.Errorf("unable to get the user account for the user who created the model. err %w", err)
	}

	subjectContent := email.ModelPlanCreatedSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.ModelPlanCreatedBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		ModelName:     modelPlan.ModelName,
		ModelID:       modelPlan.GetModelPlanID().String(),
		UserName:      createdByAccount.CommonName,
		IsGeneralUser: isGeneralUser,
	}

	emailSubject, emailBody, err := email.ModelPlan.Created.GetContent(subjectContent, bodyContent)
	if err != nil {
		return err
	}

	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(receiverEmails),
	)
	if err != nil {
		return err
	}
	return nil
}

// ModelPlanUpdate implements resolver logic to update a model plan
func ModelPlanUpdate(
	ctx context.Context,
	logger *zap.Logger,
	id uuid.UUID,
	changes map[string]interface{},
	principal authentication.Principal,
	store *storage.Store,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) (*models.ModelPlan, error) {
	var taskUpdates []*models.PlanTaskWithPreviousState
	updatedPlan, err := sqlutils.WithTransaction(store, func(tx *sqlx.Tx) (*models.ModelPlan, error) {
		// Get existing plan
		existingPlan, err := storage.ModelPlanGetByID(tx, logger, id)
		if err != nil {
			return nil, err
		}

		oldStatus := existingPlan.Status

		err = BaseStructPreUpdate(logger, existingPlan, changes, principal, tx, true, true)
		if err != nil {
			return nil, err
		}

		retPlan, err := storage.ModelPlanUpdate(tx, logger, existingPlan)
		if err != nil {
			return nil, err
		}

		// Plan tasks: CLEARED model status completes MODEL_PLAN and DATA_EXCHANGE tasks
		if oldStatus != models.ModelStatusCleared && retPlan.Status == models.ModelStatusCleared {
			updates, updErr := updatePlanTaskStateOnModelCleared(ctx, tx, logger, retPlan.ID, principal)
			if updErr != nil {
				return nil, updErr
			}
			taskUpdates = append(taskUpdates, updates...)
		}

		// Plan tasks: Regress DATA_EXCHANGE and MODEL_PLAN tasks if model status moves backwards from CLEARED
		if oldStatus == models.ModelStatusCleared &&
			models.GetModelStatusChronologicalIndex(retPlan.Status) < models.GetModelStatusChronologicalIndex(models.ModelStatusCleared) {
			updates, updErr := UpdatePlanTaskStateOnModelNoLongerCleared(ctx, tx, logger, retPlan.ID, principal)
			if updErr != nil {
				return nil, updErr
			}
			taskUpdates = append(taskUpdates, updates...)
		}

		// Plan tasks: ACTIVE model status completes MTO task
		if oldStatus != models.ModelStatusActive && retPlan.Status == models.ModelStatusActive {
			updates, updErr := UpdatePlanTaskStateOnModelActive(ctx, tx, logger, retPlan.ID, principal)
			if updErr != nil {
				return nil, updErr
			}
			taskUpdates = append(taskUpdates, updates...)
		}
		// Plan tasks: Regress MTO task if model status moves backwards from ACTIVE
		if oldStatus == models.ModelStatusActive &&
			models.GetModelStatusChronologicalIndex(retPlan.Status) < models.GetModelStatusChronologicalIndex(models.ModelStatusActive) {
			updates, updErr := UpdatePlanTaskStateOnModelNoLongerActive(ctx, tx, logger, retPlan.ID, principal)
			if updErr != nil {
				return nil, updErr
			}
			taskUpdates = append(taskUpdates, updates...)
		}

		// Plan tasks: APPROVED_ICIP availability depends on the model status
		if oldStatus != retPlan.Status {
			update, updErr := UpdatePlanTaskStateOnApprovedIcipSync(ctx, tx, logger, retPlan.ID, principal)
			if updErr != nil {
				return nil, updErr
			}
			if update != nil {
				taskUpdates = append(taskUpdates, update)
			}
		}

		return retPlan, err
	})
	if err != nil {
		return nil, err
	}
	// Email delivery cannot be rolled back, so send only after the task updates commit.
	for _, update := range taskUpdates {
		if update.PreviousState != models.PlanTaskStateComplete && update.State == models.PlanTaskStateComplete {
			trySendPlanTaskCompletedEmails(ctx, store, logger, id, &update.PlanTask, principal, emailService, addressBook)
		}
		if update.PreviousState != models.PlanTaskStateToDo && update.State == models.PlanTaskStateToDo {
			trySendPlanTaskNewAvailableEmails(ctx, store, logger, id, &update.PlanTask, principal.Account().ID, emailService, addressBook)
		}
	}
	return updatedPlan, nil
}

// ModelPlanGetByID implements resolver logic to get a model plan by its ID
func ModelPlanGetByID(logger *zap.Logger, id uuid.UUID, store *storage.Store) (*models.ModelPlan, error) {
	plan, err := storage.ModelPlanGetByID(store, logger, id)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

// ModelPlanGetByIDLOADER implements resolver logic to get Model Plan by a model plan ID using a data loader
func ModelPlanGetByIDLOADER(ctx context.Context, id uuid.UUID) (*models.ModelPlan, error) {
	return loaders.ModelPlan.GetByID.Load(ctx, id)
}

// ModelPlanGetSampleModel returns the sample model plan
func ModelPlanGetSampleModel(logger *zap.Logger, store *storage.Store) (*models.ModelPlan, error) {
	plan, err := storage.ModelPlanGetByName(store, logger, constants.SampleModelName)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

// ModelPlansWithEchimpCRAndTDLS returns all model plans that have an echimp cr or tdl associated with it
func ModelPlansWithEchimpCRAndTDLS(ctx context.Context, echimpS3Client *s3.S3Client, viperConfig *viper.Viper, logger *zap.Logger, store *storage.Store) ([]*models.ModelPlan, error) {
	data, err := echimpcache.GetECHIMPCrAndTDLCache(ctx, echimpS3Client, viperConfig, logger)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return []*models.ModelPlan{}, nil
	}

	modelPlanIDs := data.ReadModelPlanIDsWithCRsAndTDLs()
	if len(modelPlanIDs) < 1 {
		return []*models.ModelPlan{}, nil
	}

	return storage.ModelPlansGetByModePlanIDsLOADER(store, logger, modelPlanIDs)

}

// ModelPlanCollection implements resolver logic to get a list of model plans by who's a collaborator on them (TODO)
func ModelPlanCollection(ctx context.Context, echimpS3Client *s3.S3Client, viperConfig *viper.Viper, logger *zap.Logger, principal authentication.Principal, store *storage.Store, filter model.ModelPlanFilter) ([]*models.ModelPlan, error) {
	var modelPlans []*models.ModelPlan
	var err error
	switch filter {
	case model.ModelPlanFilterIncludeAll:
		modelPlans, err = storage.ModelPlanCollection(store, logger, false)
	case model.ModelPlanFilterCollabOnly:
		modelPlans, err = storage.ModelPlanCollectionCollaboratorOnly(store, logger, false, principal.Account().ID)
	case model.ModelPlanFilterWithCrTdls:
		modelPlans, err = ModelPlansWithEchimpCRAndTDLS(ctx, echimpS3Client, viperConfig, logger, store)
	case model.ModelPlanFilterFavorited:
		modelPlans, err = storage.ModelPlanCollectionFavorited(store, logger, false, principal.Account().ID)
	case model.ModelPlanFilterApproachingClearance:
		modelPlans, err = storage.ModelPlanCollectionApproachingClearance(store, logger)
	case model.ModelPlanFilterNewlyCreated:
		modelPlans, err = storage.ModelPlanCollectionNewlyCreated(store, logger)
	default:
		modelPlans = nil
		err = fmt.Errorf("model plan filter not defined for filter: %s", filter)
	}

	return modelPlans, err
}

// ModelPlanNameHistory returns a slice of AuditChanges, with the only values returned being the model_name field
func ModelPlanNameHistory(logger *zap.Logger, modelPlanID uuid.UUID, sortDir models.SortDirection, store *storage.Store) ([]string, error) {
	fieldName := "model_name"

	changes, err := storage.AuditChangeCollectionByIDAndTableAndField(store, logger, "model_plan", modelPlanID, fieldName, sortDir)
	nameHistory := make([]string, len(changes)) // more efficient than appending
	for i := 0; i < len(changes); i++ {

		nameField := changes[i].Fields[fieldName]
		name := fmt.Sprintf("%s", nameField.New)

		nameHistory[i] = name

	}
	if err != nil {
		return nil, err
	}

	return nameHistory, nil
}

// ModelPlanShare implements resolver logic to share a model plan with a list of emails
func ModelPlanShare(
	ctx context.Context,
	logger *zap.Logger,
	store *storage.Store,
	principal authentication.Principal,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	modelPlanID uuid.UUID,
	viewFilter *models.ModelViewFilter,
	shareSection *models.ModelShareSection,
	usernames []string,
	optionalMessage *string,
	getAccountInformation userhelpers.GetAccountInfoFunc,
) (bool, error) {

	modelPlan, err := ModelPlanGetByIDLOADER(ctx, modelPlanID)
	if err != nil {
		return false, err
	}

	planBasics, err := PlanBasicsGetByModelPlanIDLOADER(ctx, modelPlanID)
	if err != nil {
		return false, err
	}

	receiverEmails := make([]string, 0)
	receiverIDs := make([]uuid.UUID, 0)

	for _, username := range usernames {
		collabAccount, err := userhelpers.GetOrCreateUserAccount(
			ctx,
			store,
			store,
			username,
			false,
			false,
			getAccountInformation,
		)
		if err != nil {
			return false, fmt.Errorf("failed to get or create user account: %w", err)
		}

		userPrefs, err := loaders.UserNotificationPreferencesGetByUserID(ctx, collabAccount.ID)
		if err != nil {
			return false, fmt.Errorf("failed to get user notification preferences: %w", err)
		}

		receiverIDs = append(receiverIDs, collabAccount.ID)

		if userPrefs.ModelPlanShared.SendEmail() && collabAccount.CanReceiveEmail() {
			receiverEmails = append(receiverEmails, collabAccount.Email)
		}
	}

	// Send notification to all the users
	_, err = notifications.ActivityModelPlanSharedCreate(ctx, store, principal.Account().ID, receiverIDs, modelPlanID, optionalMessage, loaders.UserNotificationPreferencesGetByUserID)
	if err != nil {
		return false, fmt.Errorf("failed to create activity: %w", err)
	}

	// Get client address
	clientAddress := emailService.GetConfig().GetClientAddress()

	// Get email subject and body
	subjectContent := email.ModelPlanShareSubjectContent{
		UserName: principal.Account().CommonName,
	}

	var modelPlanCategoriesHumanized []string
	if planBasics.ModelCategory != nil {
		modelPlanCategoriesHumanized = append(modelPlanCategoriesHumanized, models.ModelCategoryHumanized[*planBasics.ModelCategory])
	}

	for _, category := range planBasics.AdditionalModelCategories {
		// Have to cast the additional category as a models.ModelCategory so we can fetch it from the models.ModelCategoryHumanized map
		modelPlanCategoriesHumanized = append(modelPlanCategoriesHumanized, models.ModelCategoryHumanized[models.ModelCategory(category)])
	}

	// TODO: we likely will want to refactor this to use change history to get the last updated information for the entire model plan
	lastModified := modelPlan.CreatedDts
	if modelPlan.ModifiedDts != nil {
		lastModified = *modelPlan.ModifiedDts
	}

	planCollaborators, err := PlanCollaboratorGetByModelPlanIDLOADER(ctx, modelPlanID)
	if err != nil {
		return false, fmt.Errorf("failed to get plan collaborators: %w", err)
	}

	var modelLeads []string
	for _, collaborator := range planCollaborators {
		for _, role := range collaborator.TeamRoles {
			if role == string(models.TeamRoleModelLead) {
				collabAccount, accountErr := collaborator.UserAccount(ctx)
				if accountErr != nil {
					return false, fmt.Errorf("failed to get model lead collaborator user account for model_plan_share")
				}
				modelLeads = append(modelLeads, collabAccount.CommonName)
				break
			}
		}
	}

	humanizedModelStatus := models.ModelStatusHumanized[modelPlan.Status]

	var humanizedViewFilter *string
	var lowercasedViewFilter *string
	var shareSectionRoute *string
	var shareSectionHumanized *string
	if viewFilter != nil {
		humanizedViewFilter = models.StringPointer(
			models.ModelViewFilterHumanized[*viewFilter])

		lowercasedViewFilter = models.StringPointer(
			strings.ToLower(string(*viewFilter)))
	}

	if shareSection != nil {
		shareSectionRoute = helpers.PointerTo(models.ModelShareSectionToRouteTranslation[*shareSection])
		shareSectionHumanized = helpers.PointerTo(models.ModelShareSectionHumanized[*shareSection])
	}

	bodyContent := email.ModelPlanShareBodyContent{
		UserName:                   principal.Account().CommonName,
		OptionalMessage:            optionalMessage,
		ModelName:                  modelPlan.ModelName,
		ModelShortName:             modelPlan.Abbreviation,
		ModelCategories:            modelPlanCategoriesHumanized,
		ModelStatus:                humanizedModelStatus,
		ModelLastUpdated:           lastModified,
		ModelLeads:                 modelLeads,
		ModelViewFilter:            lowercasedViewFilter,
		ModelShareSectionRoute:     shareSectionRoute,
		ModelShareSectionHumanized: shareSectionHumanized,
		HumanizedModelViewFilter:   humanizedViewFilter,
		ClientAddress:              clientAddress,
		ModelID:                    modelPlan.ID.String(),
	}

	emailSubject, emailBody, err := email.ModelPlan.Shared.GetContent(subjectContent, bodyContent)
	if err != nil {
		return false, fmt.Errorf("failed to execute email: %w", err)
	}

	// Send email
	if len(receiverEmails) > 0 {
		err = emailService.Send(
			addressBook.DefaultSender,
			nil,
			nil,
			emailSubject,
			"text/html",
			emailBody,
			oddmail.WithBCC(receiverEmails),
		)
		if err != nil {
			return false, fmt.Errorf("failed to send email: %w", err)
		}
	}

	return true, nil
}

func ModelPlanGetTaskListStatus(
	logger *zap.Logger,
	modelPlanID uuid.UUID,
	store *storage.Store,
) (
	models.TaskStatus,
	error,
) {
	taskListStatus, err := storage.ModelPlanGetTaskListStatus(store, logger, modelPlanID)
	if err != nil {
		return "", err
	}

	return taskListStatus, nil
}

// ModelPlanMostRecentTranslatedAudit returns the most recent translated audit for a given model plan id.
// It looks at specific tables to include in the query.
func ModelPlanMostRecentTranslatedAudit(
	ctx context.Context,
	logger *zap.Logger,
	modelPlanID uuid.UUID,
) (*models.TranslatedAudit, error) {
	return TranslatedAuditGetMostRecentByModelPlanIDAndTableNames(ctx, logger, modelPlanID, ModelPlanRecentEditTables, ModelPlanRecentEditsExcludedFields)
}
