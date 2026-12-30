package models

import (
	"time"

	"github.com/google/uuid"
)

type CTATDashboardRelativeDateFilter string

const (
	CTATDashboardRelativeDateFilterCurrentWeek         CTATDashboardRelativeDateFilter = "CURRENT_WEEK"
	CTATDashboardRelativeDateFilterCurrentMonth        CTATDashboardRelativeDateFilter = "CURRENT_MONTH"
	CTATDashboardRelativeDateFilterCurrentQuarter      CTATDashboardRelativeDateFilter = "CURRENT_QUARTER"
	CTATDashboardRelativeDateFilterCurrentCalendarYear CTATDashboardRelativeDateFilter = "CURRENT_CALENDAR_YEAR"
	CTATDashboardRelativeDateFilterAllTime             CTATDashboardRelativeDateFilter = "ALL_TIME"
)

type CTATRequestsOverTimeGranularity string

const (
	CTATRequestsOverTimeGranularityDay   CTATRequestsOverTimeGranularity = "DAY"
	CTATRequestsOverTimeGranularityWeek  CTATRequestsOverTimeGranularity = "WEEK"
	CTATRequestsOverTimeGranularityMonth CTATRequestsOverTimeGranularity = "MONTH"
	CTATRequestsOverTimeGranularityYear  CTATRequestsOverTimeGranularity = "YEAR"
)

func (e CTATRequestsOverTimeGranularity) String() string {
	return string(e)
}

var filterGranularity = map[CTATDashboardRelativeDateFilter]CTATRequestsOverTimeGranularity{
	CTATDashboardRelativeDateFilterCurrentCalendarYear: CTATRequestsOverTimeGranularityMonth,
	CTATDashboardRelativeDateFilterCurrentQuarter:      CTATRequestsOverTimeGranularityWeek,
	CTATDashboardRelativeDateFilterCurrentMonth:        CTATRequestsOverTimeGranularityWeek,
	CTATDashboardRelativeDateFilterCurrentWeek:         CTATRequestsOverTimeGranularityDay,
}

func (f CTATDashboardRelativeDateFilter) Granularity() CTATRequestsOverTimeGranularity {
	if granularity, ok := filterGranularity[f]; ok {
		return granularity
	}

	return CTATRequestsOverTimeGranularityWeek
}

// Input for filtering CTAT Dashboard data
type CTATDashboardFilter struct {
	DivisionFilter     []CTATDashboardCMMIGroupFilter   `json:"divisionFilter,omitempty"`
	ModelFilter        []uuid.UUID                      `json:"modelFilter,omitempty"`
	ContractTypeFilter []CTATContractType               `json:"contractTypeFilter,omitempty"`
	DateFilter         *CTATDashboardRelativeDateFilter `json:"dateFilter,omitempty"`
}

// Input for specific in-group filtering
type CTATDashboardCMMIGroupFilter struct {
	Group     CTATCMMIGroupOption      `json:"group"`
	Divisions []CTATCMMIDivisionOption `json:"divisions"`
}

// CurrentBacklogSize contains the four counts that power the UI backlog-size component
// `totalOpenRequestsCount` contains the count for all open (i.e., non-`CLOSED` requests)
// `newCount` contains the count for all requests in `NEW` status
// `assignedNotYetStartedCount` contains the count for all requests in `ASSIGNED` status but not yet started (`IN PROGRESS`)
// `inProgressCount` contains the count for all requests in `IN PROGRESS` status
type CurrentBacklogSize struct {
	TotalOpenRequestsCount     int `json:"totalOpenRequestsCount" db:"total_open_requests_count"`
	NewCount                   int `json:"newCount" db:"new_count"`
	AssignedNotYetStartedCount int `json:"assignedNotYetStartedCount" db:"assigned_not_yet_started_count"`
	InProgressCount            int `json:"inProgressCount" db:"in_progress_count"`
}

// RequestStatusFunnel contains cumulative counts for CTAT requests submitted in a period.
// The counts correspond to all new requests, then those currently assigned or later,
// in progress or later, and closed.
type RequestStatusFunnel struct {
	// PeriodStartDate is the selected period start, or the earliest matching submission
	// for All Time. It is nil when All Time has no matching requests.
	PeriodStartDate *time.Time `json:"periodStartDate,omitempty" db:"period_start_date"`
	// PeriodEndDate is the time at which the counts were queried.
	PeriodEndDate   time.Time `json:"periodEndDate" db:"period_end_date"`
	NewCount        int       `json:"newCount" db:"new_count"`
	AssignedCount   int       `json:"assignedCount" db:"assigned_count"`
	InProgressCount int       `json:"inProgressCount" db:"in_progress_count"`
	ClosedCount     int       `json:"closedCount" db:"closed_count"`
}
