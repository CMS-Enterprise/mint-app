package resolvers

import (
	"context"
	"fmt"
	"time"

	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

func RequestsOverTime(ctx context.Context, store *storage.Store, input *models.CTATDashboardFilter) (*model.RequestsOverTime, error) {
	if input == nil {
		input = &models.CTATDashboardFilter{}
	}
	var startAt *time.Time
	var bucketGranularity model.CTATRequestsOverTimeGranularity
	if input.DateFilter == nil || *input.DateFilter == models.CTATDashboardRelativeDateFilterAllTime {
		// determine granularity to use - this is especially important in the early CTAT days as there will not be enough year-over-year or month-over-month data
		// to be useful in the UI
		var err error
		bucketGranularity, err = storage.CTATDashboardAllTimeGranularity(ctx, store, input)
		if err != nil {
			return nil, fmt.Errorf("problem getting CTAT dashboard All Time granularity: %w", err)
		}
	} else {
		bucketGranularity = convertFilterToGranularity(*input.DateFilter)
		startAt = ctatDashboardPeriodStart(*input.DateFilter, time.Now().In(helpers.LoadEastern()))
	}

	data, err := storage.CTATDashboardRequestsOverTimeBuckets(store, input, bucketGranularity, startAt)
	if err != nil {
		return nil, fmt.Errorf("problem getting CTAT requests over time buckets: %w", err)
	}
	return &model.RequestsOverTime{Granularity: bucketGranularity, Data: data}, nil
}

func ctatDashboardPeriodStart(filter models.CTATDashboardRelativeDateFilter, easternNow time.Time) *time.Time {
	year, month, day := easternNow.Date()
	switch filter {
	case models.CTATDashboardRelativeDateFilterCurrentWeek:
		weekdayOffset := int(easternNow.Weekday()) // Sunday starts the week.
		start := time.Date(year, month, day, 0, 0, 0, 0, easternNow.Location()).AddDate(0, 0, -weekdayOffset)
		return &start
	case models.CTATDashboardRelativeDateFilterCurrentMonth:
		start := time.Date(year, month, 1, 0, 0, 0, 0, easternNow.Location())
		return &start
	case models.CTATDashboardRelativeDateFilterCurrentQuarter:
		quarterMonth := time.Month(((int(month)-1)/3)*3 + 1)
		start := time.Date(year, quarterMonth, 1, 0, 0, 0, 0, easternNow.Location())
		return &start
	case models.CTATDashboardRelativeDateFilterCurrentCalendarYear:
		start := time.Date(year, time.January, 1, 0, 0, 0, 0, easternNow.Location())
		return &start
	default:
		return nil
	}
}

func convertFilterToGranularity(inputGranularity models.CTATDashboardRelativeDateFilter) model.CTATRequestsOverTimeGranularity {
	switch inputGranularity {
	case models.CTATDashboardRelativeDateFilterCurrentCalendarYear:
		return model.CTATRequestsOverTimeGranularityMonth
	case models.CTATDashboardRelativeDateFilterCurrentQuarter, models.CTATDashboardRelativeDateFilterCurrentMonth:
		return model.CTATRequestsOverTimeGranularityWeek
	case models.CTATDashboardRelativeDateFilterCurrentWeek:
		return model.CTATRequestsOverTimeGranularityDay
	case models.CTATDashboardRelativeDateFilterAllTime:
		return model.CTATRequestsOverTimeGranularityWeek
	}

	return model.CTATRequestsOverTimeGranularityWeek
}
