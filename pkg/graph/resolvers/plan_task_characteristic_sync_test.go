package resolvers

import (
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
)

func (suite *ResolverSuite) TestCRAndTDLsTaskTracksMedicareFFSCharacteristic() {
	plan := suite.createModelPlan("Plan with characteristic-triggered CR and TDL task")
	gc, err := PlanGeneralCharacteristicsGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
	suite.Require().NoError(err)

	updateCharacteristics := func(characteristics []string) {
		_, err := UpdatePlanGeneralCharacteristics(
			suite.testConfigs.Logger,
			gc.ID,
			map[string]interface{}{"keyCharacteristics": characteristics},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
		)
		suite.Require().NoError(err)
	}

	task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateNotNeeded, task.State)
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context, suite.testConfigs.Logger, plan.ID,
		models.PlanTaskKeyCRAndTDLs, true, suite.testConfigs.Principal,
		suite.testConfigs.Store, nil, email.AddressBook{},
	)
	suite.Error(err)

	updateCharacteristics([]string{models.KeyCharacteristicMedicareFfsModel.String()})
	task = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateToDo, task.State)
	suite.Equal(constants.GetSystemAccountUUID(), *task.ModifiedBy)

	completed, err := PlanTaskMarkComplete(
		suite.testConfigs.Context, suite.testConfigs.Logger, plan.ID,
		models.PlanTaskKeyCRAndTDLs, true, suite.testConfigs.Principal,
		suite.testConfigs.Store, nil, email.AddressBook{},
	)
	suite.Require().NoError(err)
	suite.Require().NotNil(completed.CompletedBy)
	suite.Require().NotNil(completed.CompletedDts)

	updateCharacteristics([]string{})
	hidden := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateNotNeeded, hidden.State)
	suite.Equal(completed.CompletedBy, hidden.CompletedBy)
	suite.Equal(completed.CompletedDts, hidden.CompletedDts)
	suite.Equal(constants.GetSystemAccountUUID(), *hidden.ModifiedBy)
	modifiedDts := hidden.ModifiedDts

	updateCharacteristics([]string{})
	hiddenAgain := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(modifiedDts, hiddenAgain.ModifiedDts)
	suite.Equal(completed.CompletedDts, hiddenAgain.CompletedDts)

	updateCharacteristics([]string{models.KeyCharacteristicMedicareFfsModel.String()})
	restored := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateComplete, restored.State)
	suite.Equal(completed.CompletedBy, restored.CompletedBy)
	suite.Equal(completed.CompletedDts, restored.CompletedDts)
	suite.Equal(constants.GetSystemAccountUUID(), *restored.ModifiedBy)
}

func (suite *ResolverSuite) TestCRAndTDLsTaskReturnsToDoWhenNeverCompleted() {
	plan := suite.createModelPlan("Plan with incomplete characteristic-triggered task")
	gc, err := PlanGeneralCharacteristicsGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
	suite.Require().NoError(err)

	unreadBefore := suite.numUnreadNotifications(suite.testConfigs.Principal)

	for _, characteristics := range [][]string{
		{models.KeyCharacteristicMedicareFfsModel.String()},
		{},
		{models.KeyCharacteristicMedicareFfsModel.String()},
	} {
		_, err = UpdatePlanGeneralCharacteristics(
			suite.testConfigs.Logger, gc.ID,
			map[string]interface{}{"keyCharacteristics": characteristics},
			suite.testConfigs.Principal, suite.testConfigs.Store,
		)
		suite.Require().NoError(err)
	}

	task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateToDo, task.State)
	suite.Nil(task.CompletedBy)
	suite.Nil(task.CompletedDts)
	// one "new task available" notification each time the task becomes TO_DO
	suite.Equal(unreadBefore+2, suite.numUnreadNotifications(suite.testConfigs.Principal))
}

func (suite *ResolverSuite) TestCRAndTDLsTaskIgnoresOtherCharacteristicChanges() {
	plan := suite.createModelPlan("Plan with unrelated characteristic changes")
	gc, err := PlanGeneralCharacteristicsGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
	suite.Require().NoError(err)

	updateCharacteristics := func(characteristics []string) {
		_, err := UpdatePlanGeneralCharacteristics(
			suite.testConfigs.Logger, gc.ID,
			map[string]interface{}{"keyCharacteristics": characteristics},
			suite.testConfigs.Principal, suite.testConfigs.Store,
		)
		suite.Require().NoError(err)
	}

	initial := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	updateCharacteristics([]string{models.KeyCharacteristicMedicaidModel.String()})
	unchanged := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateNotNeeded, unchanged.State)
	suite.Equal(initial.ModifiedDts, unchanged.ModifiedDts)

	updateCharacteristics([]string{
		models.KeyCharacteristicMedicaidModel.String(),
		models.KeyCharacteristicMedicareFfsModel.String(),
	})
	activated := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateToDo, activated.State)

	updateCharacteristics([]string{models.KeyCharacteristicMedicareFfsModel.String()})
	stillActive := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyCRAndTDLs)
	suite.Equal(models.PlanTaskStateToDo, stillActive.State)
	suite.Equal(activated.ModifiedDts, stillActive.ModifiedDts)
}
