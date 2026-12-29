package sqlqueries

import _ "embed"

//go:embed SQL/ctat_dashboard/earliest_matching_submission.sql
var ctatDashboardEarliestMatchingSubmissionSQL string

//go:embed SQL/ctat_dashboard/requests_over_time_buckets.sql
var ctatDashboardRequestsOverTimeBucketsSQL string

//go:embed SQL/ctat_dashboard/request_status_funnel.sql
var ctatDashboardRequestStatusFunnelSQL string

type ctatDashboardScripts struct {
	EarliestMatchingSubmission string
	RequestsOverTimeBuckets    string
	RequestStatusFunnel        string
}

// CTATDashboard houses SQL queries for CTAT dashboard data.
var CTATDashboard = ctatDashboardScripts{
	EarliestMatchingSubmission: ctatDashboardEarliestMatchingSubmissionSQL,
	RequestsOverTimeBuckets:    ctatDashboardRequestsOverTimeBucketsSQL,
	RequestStatusFunnel:        ctatDashboardRequestStatusFunnelSQL,
}
