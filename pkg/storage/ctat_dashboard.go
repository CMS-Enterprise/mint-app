package storage

import (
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

type ctatDashboardRequestStatusFunnel struct {
	PeriodStartDate *time.Time `db:"period_start_date"`
	PeriodEndDate   time.Time  `db:"period_end_date"`
	NewCount        int        `db:"new_count"`
	AssignedCount   int        `db:"assigned_count"`
	InProgressCount int        `db:"in_progress_count"`
	ClosedCount     int        `db:"closed_count"`
}

// CTATDashboardEarliestTicket finds the earliest request matching the dashboard filters.
// this would normally only be done for when "All Time" (or no date filter, which becomes "All Time") is selected
func CTATDashboardEarliestTicket(
	np sqlutils.NamedPreparer,
	filter *models.CTATDashboardFilter,
) (*time.Time, error) {
	args := ctatDashboardFilterArgs(filter)
	earliest, err := sqlutils.GetProcedure[ctatDashboardEarliestSubmission](
		np, sqlqueries.CTATDashboard.EarliestMatchingSubmission, args,
	)
	if err != nil {
		return nil, fmt.Errorf("get earliest matching CTAT submission: %w", err)
	}

	return earliest.EarliestSubmittedDts, nil
}

// CTATDashboardRequestsOverTimeBuckets returns matching request counts for each Eastern-time period.
func CTATDashboardRequestsOverTimeBuckets(
	np sqlutils.NamedPreparer,
	filter *models.CTATDashboardFilter,
	granularity models.CTATRequestsOverTimeGranularity,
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

// CTATDashboardRequestStatusFunnel counts matching requests at each current-status stage.
func CTATDashboardRequestStatusFunnel(
	np sqlutils.NamedPreparer,
	filter *models.CTATDashboardFilter,
	startAt *time.Time,
) (*model.RequestStatusFunnel, error) {
	args := ctatDashboardFilterArgs(filter)
	args["start_at"] = startAt

	counts, err := sqlutils.GetProcedure[ctatDashboardRequestStatusFunnel](
		np, sqlqueries.CTATDashboard.RequestStatusFunnel, args,
	)
	if err != nil {
		return nil, fmt.Errorf("get CTAT request status funnel: %w", err)
	}

	return &model.RequestStatusFunnel{
		PeriodStartDate: counts.PeriodStartDate,
		PeriodEndDate:   counts.PeriodEndDate,
		NewCount:        counts.NewCount,
		AssignedCount:   counts.AssignedCount,
		InProgressCount: counts.InProgressCount,
		ClosedCount:     counts.ClosedCount,
	}, nil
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
		// Empty named groups contribute no selected divisions and do not activate this filter.
		"apply_division_filter":      len(namedDivisions) > 0 || len(otherDivisionGroups) > 0 || includeOtherGroup,
		"named_divisions":            pq.Array(namedDivisions),
		"other_division_groups":      pq.Array(otherDivisionGroups),
		"include_other_group":        includeOtherGroup,
		"apply_model_filter":         len(filter.ModelFilter) > 0,
		"model_ids":                  pq.Array(filter.ModelFilter),
		"apply_contract_type_filter": len(contractTypes) > 0,
		"contract_types":             pq.Array(contractTypes),
	}
}
