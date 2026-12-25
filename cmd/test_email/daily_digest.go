package main

import (
	"time"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
)

// sendTestDailyDigestEmail sends a test daily digest email including MTO, data exchange, and plan section updates.
func sendTestDailyDigestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	analyzedAudit := &models.AnalyzedAudit{
		ModelName: "Test Model Plan",
		Date:      time.Now(),
		Changes: models.AnalyzedAuditChange{
			PlanDataExchangeApproach: &models.AnalyzedPlanDataExchangeApproach{
				Activity: true,
			},
			PlanSections: &models.AnalyzedPlanSections{
				Updated: []models.TableName{
					models.TNPlanBasics,
					models.TNPlanOpsEvalAndLearning,
					models.TNModelPlan,
					models.TNMTOCategory,
					models.TNMTOMilestone,
					models.TNWaiverAssessmentSurvey,
				},
				ReadyForReview: []models.TableName{
					models.TNPlanTimeline,
					models.TNPlanOpsEvalAndLearning,
					models.TNMTOSolution,
				},
				IDDOCQuestionnaireMarkedComplete:     true,
				WaiverAssessmentSurveyMarkedComplete: true,
			},
		},
	}

	subject, body, err := email.DailyDigestEmails.DailyDigest.GetContent(
		email.DailyDigestSubjectContent{},
		email.DailyDigestBodyContent{
			AnalyzedAudits: []*models.AnalyzedAudit{analyzedAudit},
			ClientAddress:  emailService.GetConfig().GetClientAddress(),
		},
	)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.DefaultSender,
		nil,
		subject,
		"text/html",
		body,
	)
	noErr(err)
}

// sendTestDailyDigestEmailAggregated sends a test daily digest email including MTO, data exchange, and plan section updates.
func sendTestDailyDigestEmailAggregated(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	analyzedAudit := &models.AnalyzedAudit{
		ModelName: "Test Model Plan",
		Date:      time.Now(),
		Changes: models.AnalyzedAuditChange{
			PlanDataExchangeApproach: &models.AnalyzedPlanDataExchangeApproach{
				Activity: true,
			},
			PlanSections: &models.AnalyzedPlanSections{
				Updated: []models.TableName{
					models.TNPlanBasics,
					models.TNPlanOpsEvalAndLearning,
					models.TNModelPlan,
					models.TNMTOCategory,
					models.TNMTOMilestone,
					models.TNWaiverAssessmentSurvey,
				},
				ReadyForReview: []models.TableName{
					models.TNPlanTimeline,
					models.TNPlanOpsEvalAndLearning,
					models.TNMTOSolution,
				},
				IDDOCQuestionnaireMarkedComplete:     true,
				WaiverAssessmentSurveyMarkedComplete: true,
			},
		},
	}
	analyzedAudit2 := &models.AnalyzedAudit{
		ModelName: "Test Model Plan 2",
		Date:      time.Now(),
		Changes: models.AnalyzedAuditChange{
			PlanDataExchangeApproach: &models.AnalyzedPlanDataExchangeApproach{
				Activity: true,
			},
			PlanSections: &models.AnalyzedPlanSections{
				Updated: []models.TableName{
					models.TNPlanBasics,
					models.TNPlanOpsEvalAndLearning,
					models.TNModelPlan,
					models.TNMTOCategory,
					models.TNMTOMilestone,
					models.TNWaiverAssessmentSurvey,
				},
				ReadyForReview: []models.TableName{
					models.TNPlanTimeline,
					models.TNPlanOpsEvalAndLearning,
					models.TNMTOSolution,
				},
				IDDOCQuestionnaireMarkedComplete:     true,
				WaiverAssessmentSurveyMarkedComplete: true,
			},
		},
	}

	subject, body, err := email.DailyDigestEmails.AggregatedDailyDigest.GetContent(
		email.AggregatedDailyDigestSubjectContent{},
		email.AggregatedDailyDigestBodyContent{
			AnalyzedAudits: []*models.AnalyzedAudit{analyzedAudit, analyzedAudit2},
			ClientAddress:  emailService.GetConfig().GetClientAddress(),
		},
	)
	noErr(err)

	// Send generated email
	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.MINTTeamEmail,
		nil,
		subject,
		"text/html",
		body,
	)
	noErr(err)
}

// sendTestWeeklyDigestEmail sends a test weekly digest email to a user
func sendTestWeeklyDigestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	endDate := time.Now()
	analyzedAudit := &models.AnalyzedAudit{
		ModelName: "Test Model Plan",
		Date:      endDate,
		Changes: models.AnalyzedAuditChange{
			Documents: &models.AnalyzedDocuments{
				Count: 3,
			},
			PlanDiscussions: &models.AnalyzedPlanDiscussions{
				Activity: true,
			},
			PlanSections: &models.AnalyzedPlanSections{
				Updated: []models.TableName{
					models.TNPlanBasics,
					models.TNPlanOpsEvalAndLearning,
				},
				IDDOCQuestionnaireMarkedComplete: true,
			},
		},
	}

	subject, body, err := email.DailyDigestEmails.WeeklyDigest.GetContent(
		email.WeeklyDigestSubjectContent{},
		email.WeeklyDigestBodyContent{
			AnalyzedAudits: []*models.AnalyzedAudit{analyzedAudit},
			ClientAddress:  emailService.GetConfig().GetClientAddress(),
			StartDate:      endDate.AddDate(0, 0, -6).Format("January 2, 2006"),
			EndDate:        endDate.Format("January 2, 2006"),
		},
	)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.DefaultSender,
		nil,
		subject,
		"text/html",
		body,
	)
	noErr(err)
}
