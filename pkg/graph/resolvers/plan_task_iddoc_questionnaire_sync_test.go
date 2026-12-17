package resolvers

import (
	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

// TestIDDOCQuestionnairePlanTaskSync tests that the IDDOC_QUESTIONNAIRE plan task follows the
// questionnaire's needed and status fields.
func (suite *ResolverSuite) TestIDDOCQuestionnairePlanTaskSync() {
	plan := suite.createModelPlan("plan for IDDOC questionnaire plan task sync")

	getTask := func() *models.PlanTask {
		task, err := storage.PlanTaskGetByModelPlanIDAndKey(suite.testConfigs.Store, suite.testConfigs.Logger, plan.ID, models.PlanTaskKeyIddocQuestionnaire)
		suite.NoError(err)
		suite.Require().NotNil(task)
		return task
	}

	setNeeded := func(needed bool) {
		oel, err := PlanOpsEvalAndLearningGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		_, err = PlanOpsEvalAndLearningUpdate(
			suite.testConfigs.Logger,
			oel.ID,
			map[string]interface{}{"iddocSupport": needed},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}

	updateQuestionnaire := func(changes map[string]interface{}) {
		questionnaire, err := storage.IDDOCQuestionnaireGetByModelPlanIDLoader(suite.testConfigs.Store, suite.testConfigs.Logger, []uuid.UUID{plan.ID})
		suite.NoError(err)
		suite.Require().Len(questionnaire, 1)
		_, err = IDDOCQuestionnaireUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			questionnaire[0].ID,
			changes,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}

	suite.Equal(models.PlanTaskStateNotNeeded, getTask().State)

	setNeeded(true)
	suite.Equal(models.PlanTaskStateToDo, getTask().State)

	updateQuestionnaire(map[string]interface{}{"technicalContactsIdentified": true})
	task := getTask()
	suite.Equal(models.PlanTaskStateInProgress, task.State)
	suite.Equal(constants.GetSystemAccountUUID(), *task.ModifiedBy)

	updateQuestionnaire(map[string]interface{}{"isComplete": helpers.PointerTo(true)})
	task = getTask()
	suite.Equal(models.PlanTaskStateComplete, task.State)
	suite.Equal(suite.testConfigs.Principal.Account().ID, *task.CompletedBy)
	suite.NotNil(task.CompletedDts)

	// A completed task is kept when the questionnaire is no longer needed
	setNeeded(false)
	suite.Equal(models.PlanTaskStateComplete, getTask().State)

	updateQuestionnaire(map[string]interface{}{"isComplete": helpers.PointerTo(false)})
	task = getTask()
	suite.Equal(models.PlanTaskStateNotNeeded, task.State)
	suite.Nil(task.CompletedBy)
	suite.Nil(task.CompletedDts)

	setNeeded(true)
	suite.Equal(models.PlanTaskStateInProgress, getTask().State)

	setModelStatus := func(status models.ModelStatus) {
		_, err := ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			map[string]interface{}{"status": status},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}

	// Model status has no effect on the task
	setModelStatus(models.ModelStatusCleared)
	suite.Equal(models.PlanTaskStateInProgress, getTask().State)
	setModelStatus(models.ModelStatusActive)
	suite.Equal(models.PlanTaskStateInProgress, getTask().State)
}

// TestIDDOCQuestionnairePlanTaskAvailableNotification tests that the in-app "new task available"
// notification is sent when the IDDOC_QUESTIONNAIRE task moves to TO_DO, since the database trigger
// that moves it can't send it.
func (suite *ResolverSuite) TestIDDOCQuestionnairePlanTaskAvailableNotification() {
	plan := suite.createModelPlan("plan for IDDOC questionnaire task available notification")

	setNeeded := func(needed bool) {
		oel, err := PlanOpsEvalAndLearningGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		_, err = PlanOpsEvalAndLearningUpdate(
			suite.testConfigs.Logger,
			oel.ID,
			map[string]interface{}{"iddocSupport": needed},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}

	before := suite.numUnreadNotifications(suite.testConfigs.Principal)

	// NOT_NEEDED -> TO_DO notifies
	setNeeded(true)
	suite.Equal(before+1, suite.numUnreadNotifications(suite.testConfigs.Principal))

	// An unchanged answer doesn't notify again
	setNeeded(true)
	suite.Equal(before+1, suite.numUnreadNotifications(suite.testConfigs.Principal))

	// Becoming not needed doesn't notify
	setNeeded(false)
	suite.Equal(before+1, suite.numUnreadNotifications(suite.testConfigs.Principal))

	// Needed again moves the task from NOT_NEEDED back to TO_DO
	setNeeded(true)
	suite.Equal(before+2, suite.numUnreadNotifications(suite.testConfigs.Principal))
}

// TestIDDOCQuestionnairePlanTaskAvailableNotificationFromMTO tests that adding a 4i or ACO-OS
// solution in the model-to-operations matrix sends the "new task available" notification when it
// moves the IDDOC_QUESTIONNAIRE task to TO_DO.
func (suite *ResolverSuite) TestIDDOCQuestionnairePlanTaskAvailableNotificationFromMTO() {
	plan := suite.createModelPlan("plan for IDDOC questionnaire task available notification from MTO")

	before := suite.numUnreadNotifications(suite.testConfigs.Principal)

	_, err := MTOSolutionCreateCommon(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
		plan.ID,
		models.MTOCSKInnovation,
		[]uuid.UUID{},
	)
	suite.NoError(err)

	task, err := storage.PlanTaskGetByModelPlanIDAndKey(suite.testConfigs.Store, suite.testConfigs.Logger, plan.ID, models.PlanTaskKeyIddocQuestionnaire)
	suite.NoError(err)
	suite.Require().NotNil(task)
	suite.Equal(models.PlanTaskStateToDo, task.State)
	suite.Equal(before+1, suite.numUnreadNotifications(suite.testConfigs.Principal))

	// Adding a second qualifying solution doesn't notify again
	_, err = MTOSolutionCreateCommon(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
		plan.ID,
		models.MTOCSKAcoOs,
		[]uuid.UUID{},
	)
	suite.NoError(err)
	suite.Equal(before+1, suite.numUnreadNotifications(suite.testConfigs.Principal))
}
