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

func CurrentBacklogSize(ctx context.Context, store *storage.Store, input *models.CTATDashboardFilter) (*models.CurrentBacklogSize, error) {
	startAt := ctatDashboardStartAt(input)
	data, err := storage.CTATDashboardCurrentBacklogSize(store, input, startAt)
	if err != nil {
		return nil, fmt.Errorf("problem getting CTAT current backlog size: %w", err)
	}

	return data, nil
}

func RequestsOverTime(ctx context.Context, store *storage.Store, input *models.CTATDashboardFilter) (*model.RequestsOverTime, error) {
	bucketGranularity, err := ctatDashboardGranularity(store, input)
	if err != nil {
		return nil, err
	}
	startAt := ctatDashboardStartAt(input)

	data, err := storage.CTATDashboardRequestsOverTimeBuckets(store, input, bucketGranularity, startAt)
	if err != nil {
		return nil, fmt.Errorf("problem getting CTAT requests over time buckets: %w", err)
	}
	return &model.RequestsOverTime{Granularity: bucketGranularity, Data: data}, nil
}

func RequestStatusFunnelView(ctx context.Context, store *storage.Store, input *models.CTATDashboardFilter) (*models.RequestStatusFunnel, error) {
	startAt := ctatDashboardStartAt(input)
	funnel, err := storage.CTATDashboardRequestStatusFunnel(store, input, startAt)
	if err != nil {
		return nil, fmt.Errorf("problem getting CTAT request status funnel: %w", err)
	}
	return funnel, nil
}

// ctatDashboardGranularity resolves the chart granularity for the selected submission-date period.
func ctatDashboardGranularity(store *storage.Store, filter *models.CTATDashboardFilter) (models.CTATRequestsOverTimeGranularity, error) {
	if filter == nil || filter.DateFilter == nil || *filter.DateFilter == models.CTATDashboardRelativeDateFilterAllTime {
		// All Time uses the earliest matching request to avoid overly broad buckets when data is sparse.
		granularity, err := ctatDashboardAllTimeGranularity(store, filter)
		if err != nil {
			return "", fmt.Errorf("problem getting CTAT dashboard All Time granularity: %w", err)
		}
		return granularity, nil
	}

	return filter.DateFilter.Granularity(), nil
}

// ctatDashboardStartAt returns the Eastern-time start of the selected submission-date period.
// All Time and an omitted date filter have no lower bound.
func ctatDashboardStartAt(filter *models.CTATDashboardFilter) *time.Time {
	if filter == nil || filter.DateFilter == nil {
		return nil
	}
	return ctatDashboardPeriodStart(*filter.DateFilter, time.Now().In(helpers.LoadEastern()))
}

func ctatDashboardAllTimeGranularity(store *storage.Store, filter *models.CTATDashboardFilter) (models.CTATRequestsOverTimeGranularity, error) {
	earliest, err := storage.CTATDashboardEarliestTicket(store, filter)
	if err != nil {
		return models.CTATRequestsOverTimeGranularityWeek, err
	}

	if earliest == nil {
		return models.CTATRequestsOverTimeGranularityWeek, nil
	}

	// arbitrary choice, 2 months (8 weeks) is the cutoff for when we display weeks vs months
	if earliest.Before(time.Now().AddDate(0, -2, 0)) {
		return models.CTATRequestsOverTimeGranularityMonth, nil
	}

	return models.CTATRequestsOverTimeGranularityWeek, nil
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
