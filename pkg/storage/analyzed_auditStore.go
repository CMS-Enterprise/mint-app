package storage

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/pkg/logging"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/sqlqueries"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
)

// AnalyzedAuditCreate creates and returns an AnalyzedAudit object
func AnalyzedAuditCreate(
	np sqlutils.NamedPreparer,
	logger logging.ILogger,
	AnalyzedAudit *models.AnalyzedAudit,
) (*models.AnalyzedAudit, error) {

	if AnalyzedAudit.ID == uuid.Nil {
		AnalyzedAudit.ID = uuid.New()
	}

	stmt, err := np.PrepareNamed(sqlqueries.AnalyzedAudit.Create)
	if err != nil {
		logger.Error(
			fmt.Sprintf("Failed to create analyzed_audit with error %s", err),
			zap.String("user", AnalyzedAudit.CreatedBy.String()),
		)
		return nil, err
	}
	defer stmt.Close()

	retAnalyzedAudit := models.AnalyzedAudit{}

	err = stmt.Get(&retAnalyzedAudit, AnalyzedAudit)
	if err != nil {
		logger.Error(
			fmt.Sprintf("Failed to analyzed_audit with error %s", err),
			zap.String("user", AnalyzedAudit.CreatedBy.String()),
		)
		return nil, err
	}

	return &retAnalyzedAudit, nil
}

// AnalyzedAuditGetByModelPlanIDAndDate gets and returns all AnalyzedAudits by modelPlanID
func AnalyzedAuditGetByModelPlanIDAndDate(
	np sqlutils.NamedPreparer,
	_ *zap.Logger,
	modelPlanID uuid.UUID,
	date time.Time,
) (*models.AnalyzedAudit, error) {

	analyzedAudit := models.AnalyzedAudit{}

	stmt, err := np.PrepareNamed(sqlqueries.AnalyzedAudit.GetByModelPlanIDAndDate)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	arg := map[string]interface{}{
		"model_plan_id": modelPlanID,
		"date":          date.Format("2006-01-02"),
	}

	err = stmt.Get(&analyzedAudit, arg)

	if err != nil {
		return nil, err
	}
	return &analyzedAudit, nil
}

// AnalyzedAuditGetByModelPlanIDsAndDate gets and returns all AnalyzedAudits by modelPlanIDs and date
func AnalyzedAuditGetByModelPlanIDsAndDate(
	np sqlutils.NamedPreparer,
	_ logging.ILogger,
	modelPlanIDs []uuid.UUID,
	date time.Time,
) ([]*models.AnalyzedAudit, error) {

	var analyzedAudits []*models.AnalyzedAudit

	stmt, err := np.PrepareNamed(sqlqueries.AnalyzedAudit.CollectionGetByModelPlanIDsAndDate)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	arg := map[string]interface{}{
		"model_plan_ids": pq.Array(modelPlanIDs),
		"date":           date.Format("2006-01-02"),
	}

	err = stmt.Select(&analyzedAudits, arg)

	if err != nil {
		return nil, err
	}
	return analyzedAudits, nil
}

// AnalyzedAuditGetByModelPlanIDsAndDateRange gets and returns all AnalyzedAudits by modelPlanIDs between startDate and endDate (inclusive)
func AnalyzedAuditGetByModelPlanIDsAndDateRange(
	np sqlutils.NamedPreparer,
	_ logging.ILogger,
	modelPlanIDs []uuid.UUID,
	startDate time.Time,
	endDate time.Time,
) ([]*models.AnalyzedAudit, error) {

	var analyzedAudits []*models.AnalyzedAudit

	stmt, err := np.PrepareNamed(sqlqueries.AnalyzedAudit.CollectionGetByModelPlanIDsAndDateRange)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	arg := map[string]interface{}{
		"model_plan_ids": pq.Array(modelPlanIDs),
		"start_date":     startDate.Format("2006-01-02"),
		"end_date":       endDate.Format("2006-01-02"),
	}

	err = stmt.Select(&analyzedAudits, arg)

	if err != nil {
		return nil, err
	}
	return analyzedAudits, nil
}

// AnalyzedAuditGetByDate gets and returns all AnalyzedAudits by date
func AnalyzedAuditGetByDate(np sqlutils.NamedPreparer, _ logging.ILogger, date time.Time) ([]*models.AnalyzedAudit, error) {

	var analyzedAudits []*models.AnalyzedAudit

	stmt, err := np.PrepareNamed(sqlqueries.AnalyzedAudit.GetByDate)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	arg := map[string]interface{}{
		"date": date.Format("2006-01-02"),
	}

	err = stmt.Select(&analyzedAudits, arg)

	if err != nil {
		return nil, err
	}
	return analyzedAudits, nil
}

// AnalyzedAuditGetByModelPlanIDsAndDateLoader gets and returns all AnalyzedAudits by modelPlanIDs and date using a dataLoader
func AnalyzedAuditGetByModelPlanIDsAndDateLoader(
	np sqlutils.NamedPreparer,
	paramTableJSON string,
) ([]*models.AnalyzedAudit, error) {

	arg := map[string]interface{}{
		"paramTableJSON": paramTableJSON,
	}

	retAnalyzedAudits, err := sqlutils.SelectProcedure[models.AnalyzedAudit](np, sqlqueries.AnalyzedAudit.CollectionGetByModelPlanIDsAndDateLoader, arg)
	if err != nil {
		return nil, fmt.Errorf("issue selecting analyzed audits by date and model plan ids with the data loader, %w", err)
	}

	return retAnalyzedAudits, nil
}
