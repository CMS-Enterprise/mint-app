package worker

import (
	"time"

	faktory "github.com/contribsys/faktory/client"
	faktory_worker "github.com/contribsys/faktory_worker_go"
	"github.com/golang/mock/gomock"
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

// TestAnalyzedAuditBatchJobSuccessQueuesWeeklyDigest verifies the weekly digest batch is only queued once the last day of the week is analyzed
func (suite *WorkerSuite) TestAnalyzedAuditBatchJobSuccessQueuesWeeklyDigest() {
	worker := &Worker{
		Store: suite.testConfigs.Store,
	}
	sunday := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	monday := sunday.AddDate(0, 0, 1)

	testCases := []struct {
		date             time.Time
		expectedJobTypes []string
	}{
		{date: monday, expectedJobTypes: []string{digestEmailBatchJobName}},
		{date: sunday, expectedJobTypes: []string{digestEmailBatchJobName, weeklyDigestEmailBatchJobName}},
	}

	for _, tc := range testCases {
		dateStr := tc.date.Format("2006-01-02")
		pool, err := faktory.NewPool(5)
		suite.NoError(err)
		perf := faktory_worker.NewTestExecutor(pool)

		callbackJob := faktory.NewJob(analyzedAuditBatchJobSuccessName, dateStr)
		callbackJob.Queue = criticalQueue
		suite.NoError(perf.Execute(callbackJob, worker.AnalyzedAuditBatchJobSuccess))

		err = pool.With(func(cl *faktory.Client) error {
			queues, err2 := cl.QueueSizes()
			suite.NoError(err2)
			suite.EqualValues(len(tc.expectedJobTypes), queues[criticalQueue], dateStr)

			for _, expectedType := range tc.expectedJobTypes {
				job, err2 := cl.Fetch(criticalQueue)
				suite.NoError(err2)
				suite.Equal(expectedType, job.Type)
				suite.Equal(dateStr, job.Args[0].(string))
				suite.NoError(cl.Ack(job.Jid))
			}
			return nil
		})
		suite.NoError(err)
	}
}

// TestWeeklyDigestEmailBatchJobIntegration verifies a WeeklyDigestEmailJob is queued for each user that follows a model
func (suite *WorkerSuite) TestWeeklyDigestEmailBatchJobIntegration() {
	worker := &Worker{
		Store: suite.testConfigs.Store,
	}
	endDate := "2026-12-20"

	mp := suite.createModelPlan("Test Plan")
	collaborator := suite.createPlanCollaborator(
		mp,
		"MINT",
		"Test User",
		[]models.TeamRole{models.TeamRoleModelLead},
		"testuser@email.com",
	)
	userIDs := []string{collaborator.UserID.String(), suite.testConfigs.Principal.Account().ID.String()}

	pool, err := faktory.NewPool(10)
	suite.NoError(err)
	perf := faktory_worker.NewTestExecutor(pool)

	batchJob := faktory.NewJob(weeklyDigestEmailBatchJobName, endDate)
	batchJob.Queue = criticalQueue
	suite.NoError(perf.Execute(batchJob, worker.WeeklyDigestEmailBatchJob))

	err = pool.With(func(cl *faktory.Client) error {
		queueSize, err2 := cl.QueueSizes()
		suite.NoError(err2)
		suite.EqualValues(len(userIDs), queueSize[emailQueue])

		var batchID string
		for range userIDs {
			job, fetchErr := cl.Fetch(emailQueue)
			suite.NoError(fetchErr)
			suite.Equal(weeklyDigestEmailJobName, job.Type)
			suite.Equal(endDate, job.Args[0].(string))
			suite.True(lo.Contains(userIDs, job.Args[1].(string)))
			batchID = job.Custom["bid"].(string)
			suite.NoError(cl.Ack(job.Jid))
		}

		batchStatus, err2 := cl.BatchStatus(batchID)
		suite.NoError(err2)
		suite.Equal("2", batchStatus.CompleteState)

		callbackJob, err2 := cl.Fetch(defaultQueue)
		suite.NoError(err2)
		suite.Equal(weeklyDigestEmailBatchJobSuccessName, callbackJob.Type)
		return err2
	})
	suite.NoError(err)
}

// TestWeeklyDigestEmailJobIntegration ensures the weekly digest email job runs with Faktory and sends an email to an opted in user.
// It is not responsible for testing the code called by the job.
func (suite *WorkerSuite) TestWeeklyDigestEmailJobIntegration() {
	mockController := gomock.NewController(suite.T())
	defer mockController.Finish()
	mockEmailService := oddmail.NewMockEmailService(mockController)
	addressBook := email.AddressBook{
		DefaultSender: "unit-test-execution@mint.cms.gov",
	}
	mockEmailService.
		EXPECT().
		GetConfig().
		Return(&oddmail.GoSimpleMailServiceConfig{ClientAddress: "http://localhost:3005"}).
		AnyTimes()

	worker := &Worker{
		Store:        suite.testConfigs.Store,
		EmailService: mockEmailService,
		AddressBook:  addressBook,
	}

	endDate := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	mp := suite.createModelPlan("Test Plan")
	collaborator := suite.createPlanCollaborator(
		mp,
		"MINT",
		"Test User",
		[]models.TeamRole{models.TeamRoleModelLead},
		"testuser@email.com",
	)
	collaboratorAccount, err := storage.UserAccountGetByID(suite.testConfigs.Store, collaborator.UserID)
	suite.NoError(err)

	pref, err := storage.UserNotificationPreferencesGetByUserID(suite.testConfigs.Store, collaborator.UserID)
	suite.NoError(err)
	pref.WeeklyDigestComplete = models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceEmail}
	pref.ModifiedBy = &collaborator.UserID
	_, err = storage.UserNotificationPreferencesUpdate(suite.testConfigs.Store, pref)
	suite.NoError(err)

	suite.createAnalyzedAudit(mp, endDate.AddDate(0, 0, -3), models.AnalyzedAuditChange{
		Documents: &models.AnalyzedDocuments{Count: 1},
	})

	mockEmailService.
		EXPECT().
		Send(gomock.Any(), gomock.Eq(&collaboratorAccount.Email), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(1)

	pool, err := faktory.NewPool(5)
	suite.NoError(err)
	perf := faktory_worker.NewTestExecutor(pool)

	job := faktory.NewJob(weeklyDigestEmailJobName, endDate.Format("2006-01-02"), collaborator.UserID.String())
	job.Queue = emailQueue
	suite.NoError(suite.ExecuteWithLoaders(perf, job, worker.WeeklyDigestEmailJob))
}
