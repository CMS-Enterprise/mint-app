package resolvers

import (
	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
)

func (suite *ResolverSuite) TestCommonWaiverModelPlansGetByCommonWaiverID() {
	commonWaiver := suite.getCommonWaiverByName("Non-duplication")

	draft := suite.createModelPlanUsingWaiver("zeta draft plan", commonWaiver.ID, true)
	announced := suite.createModelPlanUsingWaiver("Alpha announced plan", commonWaiver.ID, true)
	active := suite.createModelPlanUsingWaiver("active plan", commonWaiver.ID, true)
	ended := suite.createModelPlanUsingWaiver("ended plan", commonWaiver.ID, true)
	paused := suite.createModelPlanUsingWaiver("paused plan", commonWaiver.ID, true)
	notUsing := suite.createModelPlanUsingWaiver("not using plan", commonWaiver.ID, false)
	archived := suite.createModelPlanUsingWaiver("archived plan", commonWaiver.ID, true)

	suite.updateModelPlan(announced, map[string]any{"status": models.ModelStatusAnnounced})
	suite.updateModelPlan(active, map[string]any{"status": models.ModelStatusActive})
	suite.updateModelPlan(ended, map[string]any{"status": models.ModelStatusEnded})
	suite.updateModelPlan(paused, map[string]any{"status": models.ModelStatusPaused})
	suite.updateModelPlan(notUsing, map[string]any{"status": models.ModelStatusActive})
	suite.updateModelPlan(archived, map[string]any{"status": models.ModelStatusActive, "archived": true})

	result, err := CommonWaiverModelPlansGetByCommonWaiverID(suite.testConfigs.Context, commonWaiver.ID)
	suite.NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(commonWaiver.ID, result.CommonWaiverID)

	// Plans that won't use the waiver and archived plans are excluded, and names sort case-insensitively
	suite.Equal(
		[]string{"active plan", "Alpha announced plan", "ended plan", "paused plan", "zeta draft plan"},
		modelPlanNames(result.ModelPlans),
	)
	suite.Equal([]string{"Alpha announced plan", "zeta draft plan"}, modelPlanNames(result.InDevelopment()))
	suite.Equal([]string{"active plan"}, modelPlanNames(result.Active()))
	suite.Equal([]string{"ended plan"}, modelPlanNames(result.Ended()))
	suite.True(result.UsedInActiveModels())

	suite.Equal(draft.ID, result.InDevelopment()[1].ID)
}

func (suite *ResolverSuite) TestCommonWaiverModelPlansGetByCommonWaiverIDNoModelPlans() {
	commonWaiver := suite.getCommonWaiverByName("Non-duplication")

	result, err := CommonWaiverModelPlansGetByCommonWaiverID(suite.testConfigs.Context, commonWaiver.ID)
	suite.NoError(err)
	suite.Require().NotNil(result)
	suite.Empty(result.ModelPlans)
	suite.Empty(result.InDevelopment())
	suite.Empty(result.Active())
	suite.Empty(result.Ended())
	suite.False(result.UsedInActiveModels())
}

func (suite *ResolverSuite) getCommonWaiverByName(name string) *models.CommonWaiver {
	commonWaivers, err := GetAllCommonWaiversByModelPlanID(suite.testConfigs.Context, nil)
	suite.Require().NoError(err)

	commonWaiver, found := lo.Find(commonWaivers, func(cw *models.CommonWaiver) bool {
		return cw.Name == name
	})
	suite.Require().True(found)
	return commonWaiver
}

func (suite *ResolverSuite) createModelPlanUsingWaiver(planName string, commonWaiverID uuid.UUID, willUseWaiver bool) *models.ModelPlan {
	plan := suite.createModelPlan(planName)

	_, err := UpdateSelectedWaivers(
		suite.testConfigs.Logger,
		plan.ID,
		[]*models.WaiverSelectionInput{
			{
				CommonWaiverID: commonWaiverID,
				WillUseWaiver:  &willUseWaiver,
			},
		},
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
	)
	suite.Require().NoError(err)
	return plan
}

func (suite *ResolverSuite) updateModelPlan(plan *models.ModelPlan, changes map[string]any) {
	_, err := ModelPlanUpdate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		changes,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.Require().NoError(err)
}

func modelPlanNames(plans []*models.ModelPlan) []string {
	return lo.Map(plans, func(plan *models.ModelPlan, _ int) string {
		return plan.ModelName
	})
}
