package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"

	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/sqlqueries"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
)

type ctatDashboardEarliestSubmission struct {
	EarliestSubmittedDts *time.Time `db:"earliest_submitted_dts"`
}

type ctatDashboardRequestsOverTimeBucket struct {
	PeriodStartDate time.Time `db:"period_start_date"`
	Count           int       `db:"count"`
}

// CTATDashboardAllTimeGranularity determines the bucket size for requests matching the dashboard filters.
// this is only done for when "All Time" (or no date filter, which becomes "All Time") is selected
func CTATDashboardAllTimeGranularity(
	ctx context.Context,
	np sqlutils.NamedPreparer,
	filter *models.CTATDashboardFilter,
) (model.CTATRequestsOverTimeGranularity, error) {
	args := ctatDashboardFilterArgs(filter)
	earliest, err := sqlutils.GetProcedure[ctatDashboardEarliestSubmission](
		np, sqlqueries.CTATDashboard.EarliestMatchingSubmission, args,
	)
	if err != nil {
		return "", fmt.Errorf("get earliest matching CTAT submission: %w", err)
	}
	if earliest.EarliestSubmittedDts == nil {
		return model.CTATRequestsOverTimeGranularityWeek, nil
	}

	// arbitrary choice, 2 months (8 weeks) is the cutoff for when we display weeks vs months
	if earliest.EarliestSubmittedDts.Before(time.Now().AddDate(0, -2, 0)) {
		return model.CTATRequestsOverTimeGranularityMonth, nil
	}

	// The granularity thresholds will use earliest.EarliestSubmittedDts in the next step.
	return model.CTATRequestsOverTimeGranularityWeek, nil
}

// CTATDashboardRequestsOverTimeBuckets returns matching request counts for each Eastern-time period.
func CTATDashboardRequestsOverTimeBuckets(
	np sqlutils.NamedPreparer,
	filter *models.CTATDashboardFilter,
	granularity model.CTATRequestsOverTimeGranularity,
	startAt *time.Time,
) ([]*model.RequestsOverTimeData, error) {
	args := ctatDashboardFilterArgs(filter)
	args["granularity"] = granularity
	args["start_at"] = startAt

	rows, err := sqlutils.SelectProcedure[ctatDashboardRequestsOverTimeBucket](
		np, sqlqueries.CTATDashboard.RequestsOverTimeBuckets, args,
	)
	if err != nil {
		return nil, fmt.Errorf("get CTAT requests over time buckets: %w", err)
	}

	data := make([]*model.RequestsOverTimeData, 0, len(rows))
	for _, row := range rows {
		data = append(data, &model.RequestsOverTimeData{
			PeriodStartDate: row.PeriodStartDate,
			Count:           row.Count,
		})
	}
	return data, nil
}

func ctatDashboardFilterArgs(filter *models.CTATDashboardFilter) map[string]any {
	if filter == nil {
		filter = &models.CTATDashboardFilter{}
	}

	namedDivisions := []string{}
	otherDivisionGroups := []string{}
	includeOtherGroup := false
	for _, group := range filter.DivisionFilter {
		if group.Group == models.CTATCMMIGroupOptionOther {
			includeOtherGroup = true
			continue
		}
		for _, division := range group.Divisions {
			if division == models.CTATCMMIDivisionOptionOther {
				otherDivisionGroups = append(otherDivisionGroups, string(group.Group))
			} else {
				namedDivisions = append(namedDivisions, string(division))
			}
		}
	}

	contractTypes := make([]string, 0, len(filter.ContractTypeFilter))
	for _, contractType := range filter.ContractTypeFilter {
		contractTypes = append(contractTypes, string(contractType))
	}

	return map[string]any{
		"apply_division_filter":      len(filter.DivisionFilter) > 0,
		"named_divisions":            pq.Array(namedDivisions),
		"other_division_groups":      pq.Array(otherDivisionGroups),
		"include_other_group":        includeOtherGroup,
		"apply_model_filter":         len(filter.ModelFilter) > 0,
		"model_ids":                  pq.Array(filter.ModelFilter),
		"apply_contract_type_filter": len(contractTypes) > 0,
		"contract_types":             pq.Array(contractTypes),
	}
}
