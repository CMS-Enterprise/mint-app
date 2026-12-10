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

	setModelStatus(models.ModelStatusCleared)
	task = getTask()
	suite.Equal(models.PlanTaskStateComplete, task.State)
	suite.Equal(constants.GetSystemAccountUUID(), *task.CompletedBy)

	// Later statuses and PAUSED keep the task complete
	setModelStatus(models.ModelStatusActive)
	suite.Equal(models.PlanTaskStateComplete, getTask().State)
	setModelStatus(models.ModelStatusPaused)
	suite.Equal(models.PlanTaskStateComplete, getTask().State)

	// A task that is not needed stays NOT_NEEDED on a cleared model
	setModelStatus(models.ModelStatusCleared)
	setNeeded(false)
	suite.Equal(models.PlanTaskStateNotNeeded, getTask().State)
	setNeeded(true)
	suite.Equal(models.PlanTaskStateComplete, getTask().State)

	// Moving back before CLEARED recalculates the task from the questionnaire
	setModelStatus(models.ModelStatusPlanDraft)
	suite.Equal(models.PlanTaskStateInProgress, getTask().State)
}
