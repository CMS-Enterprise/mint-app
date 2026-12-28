package resolvers

import (
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/models"
)

// TestCommonWaiversGetBySurveyQuestionField verifies the waivers returned for a survey question
// match the common waivers linked to that survey column
func (suite *ResolverSuite) TestCommonWaiversGetBySurveyQuestionField() {
	allWaivers, err := GetAllCommonWaiversByModelPlanID(suite.testConfigs.Context, nil)
	suite.NoError(err)

	surveyQuestionField := "offers_patient_incentives_safe_harbor_protection"
	expected := lo.Filter(allWaivers, func(cw *models.CommonWaiver, _ int) bool {
		return cw.SurveyQuestionField == surveyQuestionField
	})
	suite.Require().NotEmpty(expected)

	waivers, err := CommonWaiversGetBySurveyQuestionField(suite.testConfigs.Context, surveyQuestionField)
	suite.NoError(err)
	suite.ElementsMatch(
		lo.Map(expected, func(cw *models.CommonWaiver, _ int) string { return cw.Name }),
		lo.Map(waivers, func(cw *models.CommonWaiver, _ int) string { return cw.Name }),
	)
	for _, waiver := range waivers {
		suite.Equal(surveyQuestionField, waiver.SurveyQuestionField)
		suite.Nil(waiver.ModelPlanID)
	}

	unknown, err := CommonWaiversGetBySurveyQuestionField(suite.testConfigs.Context, "not_a_survey_question")
	suite.NoError(err)
	suite.Empty(unknown)
}
