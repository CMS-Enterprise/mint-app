package worker

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/graph/resolvers"
	"github.com/cms-enterprise/mint-app/pkg/logfields"
	"github.com/cms-enterprise/mint-app/pkg/storage"

	faktory "github.com/contribsys/faktory/client"
	faktory_worker "github.com/contribsys/faktory_worker_go"
	"github.com/google/uuid"
)

/*
##########################
# WeeklyDigestEmail Jobs #
##########################
*/

const (
	weeklyDigestEmailBatchJobName        string = "WeeklyDigestEmailBatchJob"
	weeklyDigestEmailBatchJobSuccessName string = "WeeklyDigestEmailBatchJobSuccess"
	weeklyDigestEmailJobName             string = "WeeklyDigestEmailJob"

	// weeklyDigestEndDay is the last day of the week summarized by the weekly digest.
	// The weekly digest is queued once the analyzed audits for this day are complete.
	weeklyDigestEndDay = time.Sunday
)

// isWeeklyDigestEndDate returns true if the analyzed date is the last day of a weekly digest period
func isWeeklyDigestEndDate(dateAnalyzed time.Time) bool {
	return dateAnalyzed.Weekday() == weeklyDigestEndDay
}

// WeeklyDigestEmailBatchJob is the batch job for WeeklyDigestEmailJobs
// args[0] end date of the week (inclusive)
func (w *Worker) WeeklyDigestEmailBatchJob(ctx context.Context, args ...interface{}) error {
	logger := FaktoryLoggerFromContext(ctx)

	if len(args) < 1 {
		logger.Error("insufficient arguments for WeeklyDigestEmailBatchJob", zap.Int("argCount", len(args)))
		return fmt.Errorf("expected 1 argument, got %d", len(args))
	}

	endDate, ok := args[0].(string)
	if !ok {
		logger.Error("args[0] is not a string", zap.String("type", fmt.Sprintf("%T", args[0])))
		return fmt.Errorf("args[0] must be a string, got %T", args[0])
	}

	helper := faktory_worker.HelperFor(ctx)

	logger.Info("getting collection of unique userIds that have favorited a model for the weekly digest")

	userIDs, err := storage.PlanFavoriteCollectionGetUniqueUserIDs(w.Store)
	if err != nil {
		return err
	}

	return helper.With(func(cl *faktory.Client) error {
		batch := faktory.NewBatch(cl)
		batch.Description = "Send Weekly Digest Emails"
		batch.Success = faktory.NewJob(weeklyDigestEmailBatchJobSuccessName, endDate)
		batch.Success.Queue = defaultQueue
		logger = logger.With(logfields.BID(batch.Bid))
		logger.Info("Creating a new batch for the weekly digest email batch job")
		return batch.Jobs(func() error {
			for _, id := range userIDs {
				innerLogger := logger.With(logfields.Date(endDate), logfields.UserID(id))
				innerLogger.Info("creating weekly digest email job")
				job := faktory.NewJob(weeklyDigestEmailJobName, endDate, id)
				job.Queue = emailQueue
				err = batch.Push(job)
				if err != nil {
					innerLogger.ErrorOrWarn("issue pushing weekly digest email job", zap.Error(err))
					return err
				}
			}
			return nil
		})
	})
}

// WeeklyDigestEmailBatchJobSuccess is the callback function for WeeklyDigestEmailBatchJob
// args[0] end date of the week (inclusive)
func (w *Worker) WeeklyDigestEmailBatchJobSuccess(ctx context.Context, args ...interface{}) error {
	logger := FaktoryLoggerFromContext(ctx)
	logger.Info("Weekly Digest Email Batch Job Succeeded")
	return nil
}

// WeeklyDigestEmailJob will generate and send a weekly digest email based on a users favorited Models.
// args[0] end date of the week (inclusive), args[1] userID
func (w *Worker) WeeklyDigestEmailJob(ctx context.Context, args ...interface{}) error {
	logger := FaktoryLoggerFromContext(ctx)

	if len(args) < 2 {
		logger.Error("insufficient arguments for WeeklyDigestEmailJob", zap.Int("argCount", len(args)))
		return fmt.Errorf("expected 2 arguments, got %d", len(args))
	}

	dateStr, ok := args[0].(string)
	if !ok {
		logger.Error("args[0] is not a string", zap.String("type", fmt.Sprintf("%T", args[0])))
		return fmt.Errorf("args[0] must be a string, got %T", args[0])
	}

	endDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		logger.Error("failed to parse date", zap.String("dateStr", dateStr), zap.Error(err))
		return err
	}

	userIDString, ok := args[1].(string)
	if !ok {
		logger.Error("args[1] is not a string", zap.String("type", fmt.Sprintf("%T", args[1])))
		return fmt.Errorf("args[1] must be a string, got %T", args[1])
	}

	userID, err := uuid.Parse(userIDString)
	if err != nil {
		logger.Error("failed to parse user ID", zap.String("userIDString", userIDString), zap.Error(err))
		return err
	}
	logger = logger.With(logfields.Date(endDate), logfields.UserID(userID))
	logger.Info("preparing to send weekly digest email")

	sendErr := resolvers.WeeklyDigestNotificationSend(ctx, w.Store, logger, endDate, userID, w.EmailService, w.AddressBook)
	if sendErr != nil {
		logger.ErrorOrWarn("error sending weekly digest email", zap.Error(sendErr))
	}
	return sendErr
}
