package models

import (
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
