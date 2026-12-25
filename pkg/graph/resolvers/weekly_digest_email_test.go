package resolvers

import (
	"strings"
	"time"

	"github.com/golang/mock/gomock"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/notifications"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/storage"
	"github.com/cms-enterprise/mint-app/pkg/testconfig/emailtestconfigs"
)

// setupWeeklyDigestTest creates a user who follows a model plan with analyzed audits across (and just outside of) the week ending endDate
func (suite *ResolverSuite) setupWeeklyDigestTest(userName string, endDate time.Time, optInToWeeklyEmail bool) (*models.ModelPlan, *authentication.ApplicationPrincipal) {
	mp := suite.createModelPlan("Weekly Digest Plan")
	userAccount := suite.getTestPrincipal(suite.testConfigs.Store, userName)

	_, err := PlanFavoriteCreate(suite.testConfigs.Store, suite.testConfigs.Logger, userAccount, userAccount.Account().ID, suite.testConfigs.Store, mp.ID)
	suite.NoError(err)

	if optInToWeeklyEmail {
		pref, prefErr := storage.UserNotificationPreferencesGetByUserID(suite.testConfigs.Store, userAccount.Account().ID)
		suite.NoError(prefErr)
		pref.WeeklyDigestComplete = models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceEmail}
		pref.ModifiedBy = &userAccount.Account().ID
		_, prefErr = storage.UserNotificationPreferencesUpdate(suite.testConfigs.Store, pref)
		suite.NoError(prefErr)
	}

	startDate := WeeklyDigestStartDate(endDate)
	suite.createAnalyzedAudit(mp, startDate, models.AnalyzedAuditChange{
		Documents: &models.AnalyzedDocuments{Count: 1},
	})
	suite.createAnalyzedAudit(mp, startDate.AddDate(0, 0, 2), models.AnalyzedAuditChange{
		Documents:       &models.AnalyzedDocuments{Count: 2},
		PlanDiscussions: &models.AnalyzedPlanDiscussions{Activity: true},
	})
	// The day before the week starts should not be included in the digest
	suite.createAnalyzedAudit(mp, startDate.AddDate(0, 0, -1), models.AnalyzedAuditChange{
		CrTdls: &models.AnalyzedCrTdls{Activity: true},
	})

	return mp, userAccount
}

func (suite *ResolverSuite) TestWeeklyDigestNotificationSend() {
	mockController := gomock.NewController(suite.T())
	defer mockController.Finish()
	addressBook := emailtestconfigs.InitializeAddressBook()
	mockEmailService := emailtestconfigs.InitializeMockEmailService(mockController)
	mockEmailService.EXPECT().GetConfig().Return(&emailtestconfigs.TestEmailServiceConfig).AnyTimes()

	endDate := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	mp, principal := suite.setupWeeklyDigestTest("WEEK", endDate, true)
	account := principal.Account()

	var sentSubject, sentBody string
	mockEmailService.
		EXPECT().
		Send(addressBook.DefaultSender, gomock.Eq(&account.Email), gomock.Nil(), gomock.Any(), "text/html", gomock.Any()).
		DoAndReturn(func(_ string, _ *string, _ *string, subject string, _ string, body string, _ ...oddmail.EmailOption) error {
			sentSubject = subject
			sentBody = body
			return nil
		}).
		Times(1)

	err := WeeklyDigestNotificationSend(suite.testConfigs.Context, suite.testConfigs.Store, suite.testConfigs.ZapLogger, endDate, account.ID, mockEmailService, addressBook)
	suite.NoError(err)

	suite.EqualValues("Weekly updates on the models you’re following", sentSubject)
	suite.True(strings.Contains(sentBody, mp.ModelName))
	suite.True(strings.Contains(sentBody, "December 14, 2026 – December 20, 2026"))
	// Changes from each day of the week are merged into a single section for the model
	suite.Equal(1, strings.Count(sentBody, mp.ModelName))
	suite.True(strings.Contains(sentBody, "3 new documents have been added"))
	suite.True(strings.Contains(sentBody, models.AnalyzedPlanDiscussionsHumanizedActivity))
	suite.False(strings.Contains(sentBody, "Updates to CR/TDLs"))

	// The weekly digest is email only, so no in-app notification is created
	userNotifications, err := notifications.UserNotificationCollectionGetByUser(suite.testConfigs.Context, suite.testConfigs.Store, principal)
	suite.NoError(err)
	suite.Len(userNotifications.Notifications, 0)
}

func (suite *ResolverSuite) TestWeeklyDigestNotificationSendNotOptedIn() {
	mockController := gomock.NewController(suite.T())
	defer mockController.Finish()
	addressBook := emailtestconfigs.InitializeAddressBook()
	mockEmailService := emailtestconfigs.InitializeMockEmailService(mockController)
	mockEmailService.EXPECT().GetConfig().Return(&emailtestconfigs.TestEmailServiceConfig).AnyTimes()
	mockEmailService.EXPECT().Send(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	endDate := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	_, principal := suite.setupWeeklyDigestTest("NOWEEK", endDate, false)

	err := WeeklyDigestNotificationSend(suite.testConfigs.Context, suite.testConfigs.Store, suite.testConfigs.ZapLogger, endDate, principal.Account().ID, mockEmailService, addressBook)
	suite.NoError(err)
}
