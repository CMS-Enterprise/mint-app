package email

import "github.com/cms-enterprise/mint-app/pkg/shared/emailtemplates"

// dailyDigestEmails holds all daily and weekly digest email templates
type dailyDigestEmails struct {
	DailyDigest           *emailtemplates.GenEmailTemplate[DailyDigestSubjectContent, DailyDigestBodyContent]
	AggregatedDailyDigest *emailtemplates.GenEmailTemplate[AggregatedDailyDigestSubjectContent, AggregatedDailyDigestBodyContent]
	WeeklyDigest          *emailtemplates.GenEmailTemplate[WeeklyDigestSubjectContent, WeeklyDigestBodyContent]
}

// DailyDigestEmails is the exported daily and weekly digest emails registry
var DailyDigestEmails = dailyDigestEmails{
	DailyDigest:           dailyDigest,
	AggregatedDailyDigest: aggregatedDailyDigest,
	WeeklyDigest:          weeklyDigest,
}
