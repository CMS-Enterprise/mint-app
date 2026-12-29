package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAnalyzedPlanSectionsHumanizeIncludesWaiverAssessmentSurveyComplete(t *testing.T) {
	t.Parallel()

	sections := &AnalyzedPlanSections{
		WaiverAssessmentSurveyMarkedComplete: true,
	}

	assert.False(t, sections.IsEmpty())
	assert.Contains(t, sections.Humanize(), AnalyzedPlanSectionsHumanizedWaiverAssessmentSurveyComplete)
}

func TestAnalyzedPlanSectionsHumanizeIncludesWaiverAssessmentSurveyInUpdated(t *testing.T) {
	t.Parallel()

	sections := &AnalyzedPlanSections{
		Updated: []TableName{TNWaiverAssessmentSurvey},
	}

	assert.False(t, sections.IsEmpty())
	assert.Contains(t, sections.Humanize(), "Updates to Waiver assessment survey")
}

func TestAnalyzedAuditChangeMerge(t *testing.T) {
	t.Parallel()

	leadID := uuid.New()
	earlier := AnalyzedAuditChange{
		ModelPlan:    &AnalyzedModelPlan{OldName: "Original Name", StatusChanges: []string{string(ModelStatusPlanComplete)}},
		Documents:    &AnalyzedDocuments{Count: 1},
		PlanSections: &AnalyzedPlanSections{Updated: []TableName{TNPlanBasics}, ReadyForClearance: []TableName{TNPlanBasics}},
		ModelLeads:   &AnalyzedModelLeads{Added: []AnalyzedModelLeadInfo{{ID: leadID, CommonName: "Lead"}}},
	}
	later := AnalyzedAuditChange{
		ModelPlan:       &AnalyzedModelPlan{OldName: "Intermediate Name", StatusChanges: []string{string(ModelStatusCleared)}},
		Documents:       &AnalyzedDocuments{Count: 2},
		PlanSections:    &AnalyzedPlanSections{Updated: []TableName{TNPlanBasics, TNPlanPayments}, ReadyForClearance: []TableName{TNPlanBasics}, IDDOCQuestionnaireMarkedComplete: true},
		ModelLeads:      &AnalyzedModelLeads{Added: []AnalyzedModelLeadInfo{{ID: leadID, CommonName: "Lead"}}},
		PlanDiscussions: &AnalyzedPlanDiscussions{Activity: true},
	}

	merged := earlier.Merge(later)

	assert.Equal(t, "Original Name", merged.ModelPlan.OldName)
	assert.Equal(t, []string{string(ModelStatusPlanComplete), string(ModelStatusCleared)}, merged.ModelPlan.StatusChanges)
	assert.Equal(t, 3, merged.Documents.Count)
	assert.Equal(t, []TableName{TNPlanBasics, TNPlanPayments}, merged.PlanSections.Updated)
	assert.Equal(t, []TableName{TNPlanBasics}, merged.PlanSections.ReadyForClearance)
	assert.True(t, merged.PlanSections.IDDOCQuestionnaireMarkedComplete)
	assert.Len(t, merged.ModelLeads.Added, 1)
	assert.True(t, merged.PlanDiscussions.Activity)
	assert.Nil(t, merged.CrTdls)
	assert.Nil(t, merged.PlanDataExchangeApproach)

	// The inputs are not modified
	assert.Equal(t, 1, earlier.Documents.Count)
	assert.Equal(t, []TableName{TNPlanBasics}, earlier.PlanSections.Updated)
}

func TestMergeAnalyzedAuditsByModelPlan(t *testing.T) {
	t.Parallel()

	modelA := uuid.New()
	modelB := uuid.New()
	monday := time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC)
	wednesday := monday.AddDate(0, 0, 2)

	newAudit := func(modelPlanID uuid.UUID, name string, date time.Time, docCount int) *AnalyzedAudit {
		audit, err := NewAnalyzedAudit(uuid.New(), modelPlanID, name, date, AnalyzedAuditChange{
			Documents: &AnalyzedDocuments{Count: docCount},
		})
		assert.NoError(t, err)
		return audit
	}

	// Provided out of chronological order to ensure the latest name and date are used
	audits := []*AnalyzedAudit{
		newAudit(modelA, "Zeta (renamed)", wednesday, 2),
		newAudit(modelB, "Beta", monday, 1),
		newAudit(modelA, "Alpha", monday, 1),
		nil,
	}

	merged := MergeAnalyzedAuditsByModelPlan(audits)

	assert.Len(t, merged, 2)
	assert.Equal(t, modelB, merged[0].ModelPlanID)
	assert.Equal(t, 1, merged[0].Changes.Documents.Count)

	assert.Equal(t, modelA, merged[1].ModelPlanID)
	assert.Equal(t, "Zeta (renamed)", merged[1].ModelName)
	assert.Equal(t, wednesday, merged[1].Date)
	assert.Equal(t, 3, merged[1].Changes.Documents.Count)

	assert.Equal(t, "Alpha", audits[2].ModelName)
	assert.Equal(t, 1, audits[2].Changes.Documents.Count)
	assert.Empty(t, MergeAnalyzedAuditsByModelPlan(nil))
}
