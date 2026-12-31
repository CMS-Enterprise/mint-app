package resolvers

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

func TestCTATDashboardPeriodStart(t *testing.T) {
	eastern := helpers.LoadEastern()
	tests := []struct {
		name   string
		filter models.CTATDashboardRelativeDateFilter
		now    time.Time
		want   time.Time
	}{
		{
			name:   "week begins Sunday across daylight saving change",
			filter: models.CTATDashboardRelativeDateFilterCurrentWeek,
			now:    time.Date(2026, time.March, 8, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.March, 8, 0, 0, 0, 0, eastern),
		},
		{
			name:   "Monday remains in the Sunday week",
			filter: models.CTATDashboardRelativeDateFilterCurrentWeek,
			now:    time.Date(2026, time.March, 9, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.March, 8, 0, 0, 0, 0, eastern),
		},
		{
			name:   "month begins on first day",
			filter: models.CTATDashboardRelativeDateFilterCurrentMonth,
			now:    time.Date(2026, time.December, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.December, 1, 0, 0, 0, 0, eastern),
		},
		{
			name:   "quarter begins in January",
			filter: models.CTATDashboardRelativeDateFilterCurrentQuarter,
			now:    time.Date(2026, time.March, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.January, 1, 0, 0, 0, 0, eastern),
		},
		{
			name:   "calendar year begins in January",
			filter: models.CTATDashboardRelativeDateFilterCurrentCalendarYear,
			now:    time.Date(2026, time.December, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.January, 1, 0, 0, 0, 0, eastern),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ctatDashboardPeriodStart(tt.filter, tt.now)
			if got == nil || !got.Equal(tt.want) {
				t.Fatalf("period start = %v, want %v", got, tt.want)
			}
		})
	}
}

func (suite *ResolverSuite) createDashboardRequest(
	group models.CTATCMMIGroupOption,
	division models.CTATCMMIDivisionOption,
	contractType models.CTATContractType,
	modelIDs []uuid.UUID,
	createdAt *time.Time,
) uuid.UUID {
	suite.T().Helper()
	input := &model.CTATRequestInput{
		CmmiGroup:              group,
		ContractType:           &contractType,
		RelatedMINTModels:      modelIDs,
		TypeOfHelpNeeded:       []models.CTATHelpNeededType{models.CTATHelpNeededTypeRequestForInformationRFI},
		DescribeHelpNeeded:     "Dashboard test request",
		RequestUrgency:         models.CTATRequestUrgencyHigh,
		DateAssistanceNeededBy: time.Now().AddDate(0, 0, 7),
		SupportingDocuments:    []*model.CTATRequestDocumentInput{},
	}
	if group == models.CTATCMMIGroupOptionOther {
		input.CmmiGroupOther = new("Other group")
	} else {
		input.CmmiDivision = &division
		if division == models.CTATCMMIDivisionOptionOther {
			input.CmmiDivisionOther = new("Other division")
		}
	}
	request, err := CTATRequestCreate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		input,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		suite.testConfigs.S3Client,
		nil,
		email.AddressBook{},
	)
	suite.Require().NoError(err)
	suite.Require().NotNil(request)
	if createdAt != nil {
		tx, err := suite.testConfigs.Store.Beginx()
		suite.Require().NoError(err)
		_, err = tx.Exec("UPDATE ctat_request SET created_dts = $1 WHERE id = $2", *createdAt, request.ID)
		suite.Require().NoError(err)
		suite.Require().NoError(tx.Commit())
	}
	return request.ID
}

func (suite *ResolverSuite) TestCurrentBacklogSize() {
	modelPlan, err := storage.ModelPlanCreate(suite.testConfigs.Store, suite.testConfigs.Logger,
		models.NewModelPlan(suite.testConfigs.Principal.Account().ID, "Backlog model"))
	suite.Require().NoError(err)

	contractType := models.CTATContractTypeFirmFixedPrice
	statuses := []models.CTATStatus{
		models.CTATStatusNew,
		models.CTATStatusAssigned,
		models.CTATStatusInProgress,
		models.CTATStatusClosed,
	}
	for _, status := range statuses {
		requestID := suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
			models.CTATCMMIDivisionOptionBSGDBOM, contractType, []uuid.UUID{modelPlan.ID}, nil)
		if status != models.CTATStatusNew {
			tx, err := suite.testConfigs.Store.Beginx()
			suite.Require().NoError(err)
			_, err = tx.Exec("UPDATE ctat_request SET status = $1, modified_by = $2, modified_dts = NOW() WHERE id = $3",
				status, suite.testConfigs.Principal.Account().ID, requestID)
			suite.Require().NoError(err)
			suite.Require().NoError(tx.Commit())
		}
	}

	currentWeek := models.CTATDashboardRelativeDateFilterCurrentWeek
	weekStart := ctatDashboardStartAt(&models.CTATDashboardFilter{DateFilter: &currentWeek})
	suite.Require().NotNil(weekStart)
	older := weekStart.AddDate(0, 0, -7).Add(12 * time.Hour)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, contractType, []uuid.UUID{modelPlan.ID}, &older)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionLDG,
		models.CTATCMMIDivisionOptionLDGDMLS, contractType, []uuid.UUID{modelPlan.ID}, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, contractType, nil, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, models.CTATContractTypeTimeAndMaterials, []uuid.UUID{modelPlan.ID}, nil)

	filter := &models.CTATDashboardFilter{
		DateFilter: &currentWeek,
		DivisionFilter: []models.CTATDashboardCMMIGroupFilter{
			{Group: models.CTATCMMIGroupOptionBSG, Divisions: []models.CTATCMMIDivisionOption{models.CTATCMMIDivisionOptionBSGDBOM}},
		},
		ModelFilter:        []uuid.UUID{modelPlan.ID},
		ContractTypeFilter: []models.CTATContractType{contractType},
	}
	result, err := CurrentBacklogSize(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Equal(3, result.TotalOpenRequestsCount)
	suite.Equal(1, result.NewCount)
	suite.Equal(1, result.AssignedNotYetStartedCount)
	suite.Equal(1, result.InProgressCount)

	allTime := models.CTATDashboardRelativeDateFilterAllTime
	filter.DateFilter = &allTime
	result, err = CurrentBacklogSize(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Equal(4, result.TotalOpenRequestsCount)
	suite.Equal(2, result.NewCount)
	suite.Equal(1, result.AssignedNotYetStartedCount)
	suite.Equal(1, result.InProgressCount)

	filter.ModelFilter = []uuid.UUID{uuid.New()}
	result, err = CurrentBacklogSize(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Equal(0, result.TotalOpenRequestsCount)
	suite.Equal(0, result.NewCount)
	suite.Equal(0, result.AssignedNotYetStartedCount)
	suite.Equal(0, result.InProgressCount)
}

func (suite *ResolverSuite) TestRequestStatusFunnelView() {
	firstModel, err := storage.ModelPlanCreate(suite.testConfigs.Store, suite.testConfigs.Logger,
		models.NewModelPlan(suite.testConfigs.Principal.Account().ID, "Funnel model A"))
	suite.Require().NoError(err)
	secondModel, err := storage.ModelPlanCreate(suite.testConfigs.Store, suite.testConfigs.Logger,
		models.NewModelPlan(suite.testConfigs.Principal.Account().ID, "Funnel model B"))
	suite.Require().NoError(err)

	contractType := models.CTATContractTypeFirmFixedPrice
	statuses := []models.CTATStatus{
		models.CTATStatusNew,
		models.CTATStatusAssigned,
		models.CTATStatusInProgress,
		models.CTATStatusClosed,
	}
	for _, status := range statuses {
		modelIDs := []uuid.UUID{firstModel.ID}
		if status == models.CTATStatusClosed {
			modelIDs = append(modelIDs, secondModel.ID)
		}
		requestID := suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
			models.CTATCMMIDivisionOptionBSGDBOM, contractType, modelIDs, nil)
		tx, err := suite.testConfigs.Store.Beginx()
		suite.Require().NoError(err)
		_, err = tx.Exec(
			"UPDATE ctat_request SET status = $1, modified_by = $2, modified_dts = NOW() WHERE id = $3",
			status, suite.testConfigs.Principal.Account().ID, requestID,
		)
		suite.Require().NoError(err)
		suite.Require().NoError(tx.Commit())
	}

	// These requests each miss a filter: division, model, contract type, or submission date.
	suite.createDashboardRequest(models.CTATCMMIGroupOptionLDG,
		models.CTATCMMIDivisionOptionLDGDMLS, contractType, []uuid.UUID{firstModel.ID}, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, contractType, nil, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, models.CTATContractTypeTimeAndMaterials,
		[]uuid.UUID{firstModel.ID}, nil)
	currentWeek := models.CTATDashboardRelativeDateFilterCurrentWeek
	weekStart := ctatDashboardStartAt(&models.CTATDashboardFilter{DateFilter: &currentWeek})
	suite.Require().NotNil(weekStart)
	older := weekStart.AddDate(0, 0, -7).Add(12 * time.Hour)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG,
		models.CTATCMMIDivisionOptionBSGDBOM, contractType, []uuid.UUID{firstModel.ID}, &older)

	filter := &models.CTATDashboardFilter{
		DateFilter: &currentWeek,
		DivisionFilter: []models.CTATDashboardCMMIGroupFilter{
			{Group: models.CTATCMMIGroupOptionBSG, Divisions: []models.CTATCMMIDivisionOption{models.CTATCMMIDivisionOptionBSGDBOM}},
		},
		ModelFilter:        []uuid.UUID{firstModel.ID, secondModel.ID},
		ContractTypeFilter: []models.CTATContractType{contractType},
	}
	result, err := RequestStatusFunnelView(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Require().NotNil(result.PeriodStartDate)
	suite.True(result.PeriodStartDate.Equal(*weekStart))
	suite.False(result.PeriodEndDate.IsZero())
	suite.Equal(4, result.NewCount)
	suite.Equal(3, result.AssignedCount)
	suite.Equal(2, result.InProgressCount)
	suite.Equal(1, result.ClosedCount)

	allTime := models.CTATDashboardRelativeDateFilterAllTime
	filter.DateFilter = &allTime
	result, err = RequestStatusFunnelView(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Require().NotNil(result.PeriodStartDate)
	suite.True(result.PeriodStartDate.Equal(older))
	suite.Equal(5, result.NewCount)

	filter.ModelFilter = []uuid.UUID{uuid.New()}
	result, err = RequestStatusFunnelView(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Nil(result.PeriodStartDate)
	suite.False(result.PeriodEndDate.IsZero())
	suite.Equal(0, result.NewCount)
	suite.Equal(0, result.AssignedCount)
	suite.Equal(0, result.InProgressCount)
	suite.Equal(0, result.ClosedCount)

	filter.DateFilter = &currentWeek
	result, err = RequestStatusFunnelView(suite.testConfigs.Context, suite.testConfigs.Store, filter)
	suite.Require().NoError(err)
	suite.Require().NotNil(result.PeriodStartDate)
	suite.True(result.PeriodStartDate.Equal(*weekStart))
	suite.Equal(0, result.NewCount)
}

func (suite *ResolverSuite) TestRequestsOverTimeAllTimeAndZeroFilledWeeks() {
	eastern := helpers.LoadEastern()
	now := time.Now().In(eastern)
	weekStart := ctatDashboardPeriodStart(models.CTATDashboardRelativeDateFilterCurrentWeek, now)
	suite.Require().NotNil(weekStart)
	older := weekStart.AddDate(0, 0, -14).Add(12 * time.Hour)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		models.CTATContractTypeFirmFixedPrice, nil, &older)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		models.CTATContractTypeFirmFixedPrice, nil, nil)

	allTime := models.CTATDashboardRelativeDateFilterAllTime
	for _, input := range []*models.CTATDashboardFilter{nil, {DateFilter: &allTime}} {
		result, err := RequestsOverTime(suite.testConfigs.Context, suite.testConfigs.Store, input)
		suite.Require().NoError(err)
		suite.Equal(models.CTATRequestsOverTimeGranularityWeek, result.Granularity)
		suite.Require().Len(result.Data, 3)
		suite.True(result.Data[0].PeriodStartDate.Equal(older.Add(-12*time.Hour)),
			"first period: %v", result.Data[0].PeriodStartDate)
		suite.Equal(1, result.Data[0].Count)
		suite.Equal(0, result.Data[1].Count)
		suite.True(result.Data[2].PeriodStartDate.Equal(*weekStart),
			"last period: %v", result.Data[2].PeriodStartDate)
		suite.Equal(1, result.Data[2].Count)
	}
}

func (suite *ResolverSuite) TestRequestsOverTimeCombinedFilters() {
	firstModel, err := storage.ModelPlanCreate(suite.testConfigs.Store, suite.testConfigs.Logger,
		models.NewModelPlan(suite.testConfigs.Principal.Account().ID, "Dashboard model A"))
	suite.Require().NoError(err)
	secondModel, err := storage.ModelPlanCreate(suite.testConfigs.Store, suite.testConfigs.Logger,
		models.NewModelPlan(suite.testConfigs.Principal.Account().ID, "Dashboard model B"))
	suite.Require().NoError(err)
	contractA := models.CTATContractTypeFirmFixedPrice
	contractB := models.CTATContractTypeCostPlusFixedFee
	contractExcluded := models.CTATContractTypeTimeAndMaterials
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		contractA, []uuid.UUID{firstModel.ID, secondModel.ID}, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionPPG, models.CTATCMMIDivisionOptionOther,
		contractA, []uuid.UUID{secondModel.ID}, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionOther, "",
		contractB, []uuid.UUID{firstModel.ID}, nil)
	// Each excluded request misses one category of the combined filter.
	suite.createDashboardRequest(models.CTATCMMIGroupOptionLDG, models.CTATCMMIDivisionOptionLDGDMLS,
		contractA, []uuid.UUID{firstModel.ID}, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		contractA, nil, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		contractExcluded, []uuid.UUID{firstModel.ID}, nil)

	currentWeek := models.CTATDashboardRelativeDateFilterCurrentWeek
	result, err := RequestsOverTime(suite.testConfigs.Context, suite.testConfigs.Store, &models.CTATDashboardFilter{
		DateFilter: &currentWeek,
		DivisionFilter: []models.CTATDashboardCMMIGroupFilter{
			{Group: models.CTATCMMIGroupOptionBSG, Divisions: []models.CTATCMMIDivisionOption{models.CTATCMMIDivisionOptionBSGDBOM}},
			{Group: models.CTATCMMIGroupOptionPPG, Divisions: []models.CTATCMMIDivisionOption{models.CTATCMMIDivisionOptionOther}},
			{Group: models.CTATCMMIGroupOptionOther, Divisions: []models.CTATCMMIDivisionOption{}},
		},
		ModelFilter:        []uuid.UUID{firstModel.ID, secondModel.ID},
		ContractTypeFilter: []models.CTATContractType{contractA, contractB},
	})
	suite.Require().NoError(err)
	suite.Equal(models.CTATRequestsOverTimeGranularityDay, result.Granularity)
	var total int
	for _, bucket := range result.Data {
		total += bucket.Count
	}
	suite.Equal(3, total, "requests linked to two selected models must be counted once")
}

func (suite *ResolverSuite) TestRequestsOverTimeSkipsNamedGroupsWithNoDivisions() {
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		models.CTATContractTypeFirmFixedPrice, nil, nil)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionLDG, models.CTATCMMIDivisionOptionLDGDMLS,
		models.CTATContractTypeFirmFixedPrice, nil, nil)

	allTime := models.CTATDashboardRelativeDateFilterAllTime
	for _, test := range []struct {
		name   string
		groups []models.CTATDashboardCMMIGroupFilter
		count  int
	}{
		{
			name: "only an empty named group",
			groups: []models.CTATDashboardCMMIGroupFilter{
				{Group: models.CTATCMMIGroupOptionBSG, Divisions: []models.CTATCMMIDivisionOption{}},
			},
			count: 2,
		},
		{
			name: "empty named group alongside a selected division",
			groups: []models.CTATDashboardCMMIGroupFilter{
				{Group: models.CTATCMMIGroupOptionBSG, Divisions: []models.CTATCMMIDivisionOption{}},
				{Group: models.CTATCMMIGroupOptionLDG, Divisions: []models.CTATCMMIDivisionOption{models.CTATCMMIDivisionOptionLDGDMLS}},
			},
			count: 1,
		},
	} {
		suite.Run(test.name, func() {
			result, err := RequestsOverTime(suite.testConfigs.Context, suite.testConfigs.Store, &models.CTATDashboardFilter{
				DateFilter:     &allTime,
				DivisionFilter: test.groups,
			})
			suite.Require().NoError(err)
			suite.Equal(models.CTATRequestsOverTimeGranularityWeek, result.Granularity)
			var total int
			for _, bucket := range result.Data {
				total += bucket.Count
			}
			suite.Equal(test.count, total)
		})
	}
}

func (suite *ResolverSuite) TestRequestsOverTimeAllTimeNoMatches() {
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		models.CTATContractTypeFirmFixedPrice, nil, nil)
	allTime := models.CTATDashboardRelativeDateFilterAllTime
	result, err := RequestsOverTime(suite.testConfigs.Context, suite.testConfigs.Store, &models.CTATDashboardFilter{
		DateFilter:  &allTime,
		ModelFilter: []uuid.UUID{uuid.New()},
	})
	suite.Require().NoError(err)
	suite.Equal(models.CTATRequestsOverTimeGranularityWeek, result.Granularity)
	suite.Empty(result.Data)
}

func (suite *ResolverSuite) TestRequestsOverTimeAllTimeOlderDataUsesMonths() {
	older := time.Now().AddDate(0, -3, 0)
	suite.createDashboardRequest(models.CTATCMMIGroupOptionBSG, models.CTATCMMIDivisionOptionBSGDBOM,
		models.CTATContractTypeFirmFixedPrice, nil, &older)
	result, err := RequestsOverTime(suite.testConfigs.Context, suite.testConfigs.Store, nil)
	suite.Require().NoError(err)
	suite.Equal(models.CTATRequestsOverTimeGranularityMonth, result.Granularity)
	suite.NotEmpty(result.Data)
}
