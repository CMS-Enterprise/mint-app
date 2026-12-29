package resolvers

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/logging"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/storage/loaders"
	"github.com/cms-enterprise/mint-app/pkg/userhelpers"
)

// This file sends a weekly digest email to a user based on models they follow.
// The weekly digest is email only. Users receive the same changes in-app through the daily digest notification.

// WeeklyDigestDays is the number of days (inclusive of the end date) summarized in a weekly digest
const WeeklyDigestDays = 7

const weeklyDigestDateFormat = "January 2, 2006"

// WeeklyDigestStartDate returns the first day summarized by a weekly digest that ends on endDate
func WeeklyDigestStartDate(endDate time.Time) time.Time {
	return endDate.AddDate(0, 0, -(WeeklyDigestDays - 1))
}

// WeeklyDigestNotificationSend sends a single email to a user summarizing the changes to their favorited models
// for the week ending on (and including) endDate.
// It only sends an email if the user has opted in to the weekly digest email.
func WeeklyDigestNotificationSend[T logging.ChainableErrorOrWarnLogger[T]](
	ctx context.Context,
	np sqlutils.NamedPreparer,
	logger T,

	endDate time.Time,
	userID uuid.UUID,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,

) error {
	if emailService == nil {
		return nil
	}

	pref, err := loaders.UserNotificationPreferencesGetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("unable to get user notification preference, weekly digest not sent %w", err)
	}

	if !pref.WeeklyDigestComplete.SendEmail() {
		return nil
	}

	account, err := userhelpers.UserAccountGetByIDLOADER(ctx, userID)
	if err != nil {
		return err
	}

	if !account.CanReceiveEmail() {
		return nil
	}

	startDate := WeeklyDigestStartDate(endDate)

	analyzedAudits, err := getWeeklyDigestAnalyzedAudits(np, userID, startDate, endDate, logger)
	if err != nil {
		return err
	}

	if len(analyzedAudits) == 0 {
		return nil
	}

	emailSubject, emailBody, err := generateWeeklyDigestEmail(analyzedAudits, startDate, endDate, emailService)
	if err != nil {
		return err
	}

	recipientEmail := account.Email

	return emailService.Send(
		addressBook.DefaultSender,
		&recipientEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
}

// getWeeklyDigestAnalyzedAudits gets AnalyzedAudits for a users favorited plans between startDate and endDate (inclusive),
// merged so there is a single AnalyzedAudit per model plan
func getWeeklyDigestAnalyzedAudits(
	np sqlutils.NamedPreparer,
	userID uuid.UUID,
	startDate time.Time,
	endDate time.Time,
	logger logging.ILogger,
) ([]*models.AnalyzedAudit, error) {

	planFavorites, err := storage.PlanFavoriteGetCollectionByUserID(np, logger, userID)
	if err != nil {
		return nil, err
	}
	if len(planFavorites) == 0 {
		return nil, nil
	}

	modelPlanIDs := lo.Map(planFavorites, func(p *models.PlanFavorite, _ int) uuid.UUID {
		return p.ModelPlanID
	})

	analyzedAudits, err := storage.AnalyzedAuditGetByModelPlanIDsAndDateRange(np, logger, modelPlanIDs, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return models.MergeAnalyzedAuditsByModelPlan(analyzedAudits), nil
}

// generateWeeklyDigestEmail will generate the weekly digest email from template
func generateWeeklyDigestEmail(
	analyzedAudits []*models.AnalyzedAudit,
	startDate time.Time,
	endDate time.Time,
	emailService oddmail.EmailService,
) (string, string, error) {
	return email.DailyDigestEmails.WeeklyDigest.GetContent(
		email.WeeklyDigestSubjectContent{},
		email.WeeklyDigestBodyContent{
			AnalyzedAudits: analyzedAudits,
			ClientAddress:  emailService.GetConfig().GetClientAddress(),
			StartDate:      startDate.Format(weeklyDigestDateFormat),
			EndDate:        endDate.Format(weeklyDigestDateFormat),
		},
	)
}
