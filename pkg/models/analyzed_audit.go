package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/constants"
)

// AnalyzedAudit represents a analyzed_audit to a table row in the database
type AnalyzedAudit struct {
	baseStruct
	modelPlanRelation
	ModelName string              `json:"modelName" db:"model_name"`
	Date      time.Time           `json:"date" db:"date"`
	Changes   AnalyzedAuditChange `json:"changes" db:"changes"`
}

// UTCDate returns the date fields formatted to show only the date, and in UTC format
func (aa *AnalyzedAudit) UTCDate() string {
	return aa.Date.UTC().Format("2006-01-02")
}

// NewAnalyzedAudit returns a new AnalyzedAudit object
func NewAnalyzedAudit(createdBy uuid.UUID, modelPlanID uuid.UUID, modelName string, date time.Time, changes AnalyzedAuditChange) (*AnalyzedAudit, error) {
	return &AnalyzedAudit{
		Date:              date,
		Changes:           changes,
		ModelName:         modelName,
		baseStruct:        NewBaseStruct(createdBy),
		modelPlanRelation: NewModelPlanRelation(modelPlanID),
	}, nil
}

// AnalyzedAuditChange represents Changes in an AnalyzedAudit
type AnalyzedAuditChange struct {
	ModelPlan                *AnalyzedModelPlan                `json:"modelPlan,omitempty"`
	Documents                *AnalyzedDocuments                `json:"documents,omitempty"`
	CrTdls                   *AnalyzedCrTdls                   `json:"crTdls,omitempty"`
	PlanSections             *AnalyzedPlanSections             `json:"planSections,omitempty"`
	ModelLeads               *AnalyzedModelLeads               `json:"modelLeads,omitempty"`
	PlanDiscussions          *AnalyzedPlanDiscussions          `json:"planDiscussion,omitempty"`
	PlanDataExchangeApproach *AnalyzedPlanDataExchangeApproach `json:"planDataExchangeApproach,omitempty"`
}

// IsEmpty returns if AnalyzedAuditChange struct is empty
func (a AnalyzedAuditChange) IsEmpty() bool {
	return a == AnalyzedAuditChange{}
}

// Scan implements the scanner interface so we can translate the JSONb from the db to an object in GO
func (a *AnalyzedAuditChange) Scan(src interface{}) error {
	if src == nil {
		return nil
	}
	source, ok := src.([]byte)
	if !ok {
		return errors.New("type assertion .([]byte) failed")
	}
	err := json.Unmarshal(source, a)
	if err != nil {
		return err
	}

	return nil
}

// Value let's the SQL driver transform the data to the AnalyzedAuditChange type
func (a AnalyzedAuditChange) Value() (driver.Value, error) {
	j, err := json.Marshal(a)
	return j, err
}

// Merge returns a new AnalyzedAuditChange that combines the receiver with a later AnalyzedAuditChange.
// It is used to summarize multiple days of changes to a model (e.g. for the weekly digest).
// The receiver should be the earlier change so the earliest previous model name is preserved.
func (a AnalyzedAuditChange) Merge(later AnalyzedAuditChange) AnalyzedAuditChange {
	return AnalyzedAuditChange{
		ModelPlan:                a.ModelPlan.merge(later.ModelPlan),
		Documents:                a.Documents.merge(later.Documents),
		CrTdls:                   a.CrTdls.merge(later.CrTdls),
		PlanSections:             a.PlanSections.merge(later.PlanSections),
		ModelLeads:               a.ModelLeads.merge(later.ModelLeads),
		PlanDiscussions:          a.PlanDiscussions.merge(later.PlanDiscussions),
		PlanDataExchangeApproach: a.PlanDataExchangeApproach.merge(later.PlanDataExchangeApproach),
	}
}

// MergeAnalyzedAuditsByModelPlan combines analyzed audits that belong to the same model plan into a single analyzed audit per model plan.
// The merged audit uses the most recent model name and date, and the result is sorted by model name.
// The provided audits are not modified.
func MergeAnalyzedAuditsByModelPlan(audits []*AnalyzedAudit) []*AnalyzedAudit {
	chronological := lo.Filter(audits, func(audit *AnalyzedAudit, _ int) bool {
		return audit != nil
	})
	sort.SliceStable(chronological, func(i, j int) bool {
		return chronological[i].Date.Before(chronological[j].Date)
	})

	mergedByModelPlanID := map[uuid.UUID]*AnalyzedAudit{}
	var merged []*AnalyzedAudit

	for _, audit := range chronological {
		existing, ok := mergedByModelPlanID[audit.ModelPlanID]
		if !ok {
			auditCopy := *audit
			mergedByModelPlanID[audit.ModelPlanID] = &auditCopy
			merged = append(merged, &auditCopy)
			continue
		}

		existing.Changes = existing.Changes.Merge(audit.Changes)
		existing.ModelName = audit.ModelName
		existing.Date = audit.Date
	}

	sort.SliceStable(merged, func(i, j int) bool {
		return merged[i].ModelName < merged[j].ModelName
	})

	return merged
}

const (
	// AnalyzedAuditChangeMoreChanges is human readable sentence template
	// if there are more changes than requested
	AnalyzedAuditChangeMoreChanges = "+%d more changes"
)

// HumanizedSubset returns a subset of length size of humanized audit changes
func (a AnalyzedAuditChange) HumanizedSubset(size int) []string {
	humanizedAuditChanges := a.Humanize()
	humanizedAuditChangesCount := len(humanizedAuditChanges)

	if humanizedAuditChangesCount > 5 {
		humanizedAuditChanges = lo.Subset(humanizedAuditChanges, 0, uint(size)) // nolint:gosec
		humanizedAuditChanges = append(humanizedAuditChanges,
			fmt.Sprintf(AnalyzedAuditChangeMoreChanges, humanizedAuditChangesCount-size))
	}
	return humanizedAuditChanges
}

// Humanize returns AnalyzedAuditChanges in human readable sentences
func (a AnalyzedAuditChange) Humanize() []string {
	var humanizedAuditChanges []string

	humanizedAuditChanges = append(humanizedAuditChanges, a.ModelPlan.Humanize()...)
	humanizedAuditChanges = append(humanizedAuditChanges, a.PlanSections.Humanize()...)
	humanizedAuditChanges = append(humanizedAuditChanges, a.ModelLeads.Humanize()...)

	humanizedAuditChanges = append(humanizedAuditChanges, a.Documents.Humanize())
	humanizedAuditChanges = append(humanizedAuditChanges, a.CrTdls.Humanize())
	humanizedAuditChanges = append(humanizedAuditChanges, a.PlanDiscussions.Humanize())
	humanizedAuditChanges = append(humanizedAuditChanges, a.PlanDataExchangeApproach.Humanize())

	return lo.Compact(humanizedAuditChanges)
}

// AnalyzedModelPlan represents an AnalyzedModelPlan in an AnalyzedAuditChange
type AnalyzedModelPlan struct {
	OldName       string   `json:"nameChange,omitempty"`
	StatusChanges []string `json:"statusChanges,omitempty"`
}

const (
	// AnalyzedModelHumanizedOldName is human readable
	// sentence template of AnalyzedModelPlan.OldName
	AnalyzedModelHumanizedOldName = "The model has been renamed (previously %s)"

	// AnalyzedModelHumanizedPlanComplete is human readable
	// sentence template of Complete status shange
	AnalyzedModelHumanizedPlanComplete = "The model plan is complete"

	// AnalyzedModelHumanizedIcipComplete is human readable
	// sentence template of ICIP status change
	AnalyzedModelHumanizedIcipComplete = "The ICIP for this model is complete"

	// AnalyzedModelHumanizedInternalCmmiClearance is human readable
	// sentence template of CMMI status change
	AnalyzedModelHumanizedInternalCmmiClearance = "This model is in internal (CMMI) clearance"

	// AnalyzedModelHumanizedCmsClearance is human readable
	// sentence template of CMS clearance status change
	AnalyzedModelHumanizedCmsClearance = "This model is in CMS clearance"

	// AnalyzedModelHumanizedHhsClearance is human readable
	// sentence template of HHS status change
	AnalyzedModelHumanizedHhsClearance = "This model is in HHS clearance"

	// AnalyzedModelHumanizedOmbAsrfClearance is human readable
	// sentence template of OMB/ASRF status change
	AnalyzedModelHumanizedOmbAsrfClearance = "This model is in OMB/ASRF clearance"

	// AnalyzedModelHumanizedCleared is human readable
	// sentence template of Cleared status change
	AnalyzedModelHumanizedCleared = "This model has been cleared"

	// AnalyzedModelHumanizedAnnounced is human readable
	// sentence template of Announced status change
	AnalyzedModelHumanizedAnnounced = "This model has been announced"

	// AnalyzedModelHumanizedActive is human readable
	// sentence template of Active status change
	AnalyzedModelHumanizedActive = "This model is now active"

	// AnalyzedModelHumanizedEnded is human readable
	// sentence template of Ended status change
	AnalyzedModelHumanizedEnded = "This model has ended"

	// AnalyzedModelHumanizedPaused is human readable
	// sentence template of Paused status change
	AnalyzedModelHumanizedPaused = "This model has been paused"

	// AnalyzedModelHumanizedCanceled is human readable
	// sentence template of Canceled status change
	AnalyzedModelHumanizedCanceled = "This model has been canceled"

	// AnalyzedModelHumanizedPlanDraft is human readable
	// sentence template of Draft status change
	AnalyzedModelHumanizedPlanDraft = "This model plan is in draft"
)

// Humanize returns AnalyzedModelPlan in human readable sentences
func (a *AnalyzedModelPlan) Humanize() []string {
	if a == nil {
		return nil
	}

	var humanizedOldName string
	var humanizedStatusChanges []string

	if a.OldName != "" {
		humanizedOldName = fmt.Sprintf(AnalyzedModelHumanizedOldName, a.OldName)
	}

	if len(a.StatusChanges) > 0 {
		humanizedStatusChanges = lo.Map(a.StatusChanges, func(status string, index int) string {
			switch status {
			case string(ModelStatusPlanDraft):
				return AnalyzedModelHumanizedPlanDraft
			case string(ModelStatusPlanComplete):
				return AnalyzedModelHumanizedPlanComplete
			case string(ModelStatusIcipComplete):
				return AnalyzedModelHumanizedIcipComplete
			case string(ModelStatusInternalCmmiClearance):
				return AnalyzedModelHumanizedInternalCmmiClearance
			case string(ModelStatusCmsClearance):
				return AnalyzedModelHumanizedCmsClearance
			case string(ModelStatusHhsClearance):
				return AnalyzedModelHumanizedHhsClearance
			case string(ModelStatusOmbAsrfClearance):
				return AnalyzedModelHumanizedOmbAsrfClearance
			case string(ModelStatusCleared):
				return AnalyzedModelHumanizedCleared
			case string(ModelStatusAnnounced):
				return AnalyzedModelHumanizedAnnounced
			case string(ModelStatusActive):
				return AnalyzedModelHumanizedActive
			case string(ModelStatusEnded):
				return AnalyzedModelHumanizedEnded
			case string(ModelStatusPaused):
				return AnalyzedModelHumanizedPaused
			case string(ModelStatusCanceled):
				return AnalyzedModelHumanizedCanceled
			default:
				return ""
			}
		})
	}

	return append(humanizedStatusChanges, humanizedOldName)
}

// IsEmpty returns if AnalyzedModelPlan fields are empty
func (a AnalyzedModelPlan) IsEmpty() bool {
	return len(a.StatusChanges) == 0 && a.OldName == ""
}

// AnalyzedDocuments represents an AnalyzedDocuments in an AnalyzedAuditChange
type AnalyzedDocuments struct {
	Count int `json:"count,omitempty"`
}

const (
	// AnalyzedDocumentsHumanizedCounts is human readable
	// sentence template of multiple AnalyzedDocument.Count
	AnalyzedDocumentsHumanizedCounts = "%d new documents have been added"

	// AnalyzedDocumentsHumanizedCount is human readable
	// sentence template of a singular AnalyzedDocument.Count
	AnalyzedDocumentsHumanizedCount = "%d new document has been added"
)

// Humanize returns AnalyzedDocuments in a human readable sentence
func (a *AnalyzedDocuments) Humanize() string {
	if a == nil {
		return ""
	}

	if a.Count > 0 {
		if a.Count > 1 {
			return fmt.Sprintf(AnalyzedDocumentsHumanizedCounts, a.Count)
		}

		return fmt.Sprintf(AnalyzedDocumentsHumanizedCount, a.Count)

	}

	return ""
}

// AnalyzedCrTdls represents an AnalyzedCrTdls in an AnalyzedAuditChange
type AnalyzedCrTdls struct {
	Activity bool `json:"activity,omitempty"`
}

// Humanize returns AnalyzedCrTdls in a human readable sentence
func (a *AnalyzedCrTdls) Humanize() string {
	if a == nil {
		return ""
	}

	if a.Activity {
		return "Updates to CR/TDLs"
	}

	return ""
}

// AnalyzedPlanSections represents an AnalyzedPlanSections in an AnalyzedAuditChange
type AnalyzedPlanSections struct {
	Updated                              []TableName `json:"updated,omitempty"`
	ReadyForReview                       []TableName `json:"readyForReview,omitempty"`
	ReadyForClearance                    []TableName `json:"readyForClearance,omitempty"`
	DataExchangeApproachMarkedComplete   bool        `json:"dataExchangeApproachMarkedComplete,omitempty"`
	IDDOCQuestionnaireMarkedComplete     bool        `json:"iddocQuestionnaireMarkedComplete,omitempty"`
	WaiverAssessmentSurveyMarkedComplete bool        `json:"waiverAssessmentSurveyMarkedComplete,omitempty"`
}

const (
	// AnalyzedPlanSectionsHumanizedUpdated is human readable
	// sentence template of AnalyzedPlanSections.Updated
	AnalyzedPlanSectionsHumanizedUpdated = "Updates to %s"

	// AnalyzedPlanSectionsHumanizedReview is human readable
	// sentence template of a singule AnalyzedPlanSections.ReadyForReview
	AnalyzedPlanSectionsHumanizedReview = "%s is ready for review"

	// AnalyzedPlanSectionsHumanizedReviews is human readable
	// sentence template of multiple AnalyzedPlanSections.ReadyForReview
	AnalyzedPlanSectionsHumanizedReviews = "%s are ready for review"

	// AnalyzedPlanSectionsHumanizedClearance is human readable
	// sentence template of a single AnalyzedPlanSections.ReadyForClearance
	AnalyzedPlanSectionsHumanizedClearance = "%s is ready for clearance"

	// AnalyzedPlanSectionsHumanizedClearances is human readable
	// sentence template of multiple AnalyzedPlanSections.ReadyForClearance
	AnalyzedPlanSectionsHumanizedClearances = "%s are ready for clearance"

	// AnalyzedPlanSectionsHumanizedDataExchangeComplete is human readable
	// sentence template of AnalyzedPlanSections.DataExchangeApproachMarkedComplete
	AnalyzedPlanSectionsHumanizedDataExchangeComplete = "Data exchange approach is complete"

	// AnalyzedPlanSectionsHumanizedIDDOCQuestionnaireComplete is human readable
	// sentence template of AnalyzedPlanSections.IDDOCQuestionnaireMarkedComplete
	AnalyzedPlanSectionsHumanizedIDDOCQuestionnaireComplete = "4i/ACO-OS questionnaire is complete"

	// AnalyzedPlanSectionsHumanizedWaiverAssessmentSurveyComplete is human readable
	// sentence template of AnalyzedPlanSections.WaiverAssessmentSurveyMarkedComplete
	AnalyzedPlanSectionsHumanizedWaiverAssessmentSurveyComplete = "Waiver assessment survey is complete"
)

// IsEmpty returns if AnalyzedPlanSections fields are empty
func (a AnalyzedPlanSections) IsEmpty() bool {
	return len(a.ReadyForClearance) == 0 &&
		len(a.ReadyForReview) == 0 &&
		len(a.Updated) == 0 &&
		!a.DataExchangeApproachMarkedComplete &&
		!a.IDDOCQuestionnaireMarkedComplete &&
		!a.WaiverAssessmentSurveyMarkedComplete
}

// Humanize returns AnalyzedPlanSections in human readable sentences
func (a *AnalyzedPlanSections) Humanize() []string {
	if a == nil {
		return nil
	}

	var humanizedAnalyzedPlanSections []string

	// Section updates
	if len(a.Updated) > 0 {
		updatedSectionNames := lo.Uniq(a.humanizeDatabaseTableNames(a.Updated))

		humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections,
			fmt.Sprintf(AnalyzedPlanSectionsHumanizedUpdated, strings.Join(updatedSectionNames, ", ")))
	}

	// Ready for clearance
	if len(a.ReadyForClearance) > 0 {
		updatedSectionNames := a.humanizeDatabaseTableNames(a.ReadyForClearance)

		if len(updatedSectionNames) == 1 {
			humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections,
				fmt.Sprintf(AnalyzedPlanSectionsHumanizedClearance, updatedSectionNames[0]))
		} else {
			humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections,
				fmt.Sprintf(AnalyzedPlanSectionsHumanizedClearances, strings.Join(updatedSectionNames, ", ")))
		}
	}

	// Ready for review
	if len(a.ReadyForReview) > 0 {
		updatedSectionNames := lo.Uniq(a.humanizeDatabaseTableNames(a.ReadyForReview))

		if len(updatedSectionNames) == 1 {
			humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections,
				fmt.Sprintf(AnalyzedPlanSectionsHumanizedReview, updatedSectionNames[0]))
		} else {
			humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections,
				fmt.Sprintf(AnalyzedPlanSectionsHumanizedReviews, strings.Join(updatedSectionNames, ", ")))
		}
	}

	// DataExchangeApproach marked complete
	if a.DataExchangeApproachMarkedComplete {
		humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections, AnalyzedPlanSectionsHumanizedDataExchangeComplete)
	}

	// IDDOCQuestionnaire marked complete
	if a.IDDOCQuestionnaireMarkedComplete {
		humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections, AnalyzedPlanSectionsHumanizedIDDOCQuestionnaireComplete)
	}

	// WaiverAssessmentSurvey marked complete
	if a.WaiverAssessmentSurveyMarkedComplete {
		humanizedAnalyzedPlanSections = append(humanizedAnalyzedPlanSections, AnalyzedPlanSectionsHumanizedWaiverAssessmentSurveyComplete)
	}

	return humanizedAnalyzedPlanSections
}

func (a AnalyzedPlanSections) humanizeDatabaseTableNames(x []TableName) []string {
	return lo.Map(x, func(name TableName, _ int) string {
		return a.getHumanizedTableName(name)
	})
}

func (a AnalyzedPlanSections) getHumanizedTableName(name TableName) string {
	//Future Enhancement: Utilize the shared mapping package instead of utilizing the constants package
	humanizedName, _ := constants.GetHumanizedTableName(string(name))
	//TODO: extract translation logic from the models package, so we can use mappings in the models package
	// humanizedName, _ :=mappings.TranslateTableName(name)
	return strings.Trim(humanizedName, " ")
}

// AnalyzedModelLeads represents an AnalyzedModelLeads in an AnalyzedAuditChange
type AnalyzedModelLeads struct {
	Added []AnalyzedModelLeadInfo `json:"added,omitempty"`
}

// AnalyzedModelLeadInfo Returns store Information about a ModelLead
type AnalyzedModelLeadInfo struct {
	ID         uuid.UUID `json:"id" db:"id"`
	CommonName string    `json:"commonName" db:"common_name"`
}

// String implements the stringer interface
func (a *AnalyzedModelLeadInfo) String() string {
	return a.CommonName
}

const (
	// AnalyzedModelLeadsHumanizedAdded is human readable
	// sentence template of AnalyzedModelLeads.Added
	AnalyzedModelLeadsHumanizedAdded = "%s has been added as a Model Lead"
)

// Humanize returns AnalyzedModelLeads in human readable sentences
func (a *AnalyzedModelLeads) Humanize() []string {
	var humanizedAnalyzedModelLeads []string

	if a == nil {
		return humanizedAnalyzedModelLeads //TODO, fetch from the database here or before?
	}

	if len(a.Added) > 0 {
		humanizedAnalyzedModelLeads = lo.Map(a.Added, func(name AnalyzedModelLeadInfo, index int) string {
			return fmt.Sprintf(AnalyzedModelLeadsHumanizedAdded, name.CommonName)
		})
	}

	return humanizedAnalyzedModelLeads
}

// AnalyzedPlanDiscussions represents an AnalyzedPlanDiscussions in an AnalyzedAuditChange
type AnalyzedPlanDiscussions struct {
	Activity bool `json:"activity,omitempty"`
}

const (
	// AnalyzedPlanDiscussionsHumanizedActivity is human readable
	// sentence template of AnalyzedPlanDiscussions.Activity
	AnalyzedPlanDiscussionsHumanizedActivity = "New activity in Discussions"
)

// Humanize returns AnalyzedPlanDiscussions in a human readable sentence
func (a *AnalyzedPlanDiscussions) Humanize() string {
	if a == nil {
		return ""
	}

	if a.Activity {
		return AnalyzedPlanDiscussionsHumanizedActivity
	}

	return ""
}

// AnalyzedPlanDataExchangeApproach represents an AnalyzedPlanDataExchangeApproach in an AnalyzedAuditChange
type AnalyzedPlanDataExchangeApproach struct {
	Activity bool `json:"activity,omitempty"`
}

const (
	// AnalyzedPlanDataExchangeApproachHumanizedActivity is human readable
	// sentence template of AnalyzedPlanDataExchangeApproach.Activity
	AnalyzedPlanDataExchangeApproachHumanizedActivity = "Updates to Data Exchange Approach"
)

// Humanize returns AnalyzedPlanDataExchangeApproach in a human readable sentence
func (a *AnalyzedPlanDataExchangeApproach) Humanize() string {
	if a == nil {
		return ""
	}

	if a.Activity {
		return AnalyzedPlanDataExchangeApproachHumanizedActivity
	}

	return ""
}

/*
#################
# Merge helpers #
#################
*/

// mergeUniq returns a new slice with the unique values of both slices, preserving order
func mergeUniq[T comparable](earlier []T, later []T) []T {
	return lo.Uniq(lo.Flatten([][]T{earlier, later}))
}

func (a *AnalyzedModelPlan) merge(later *AnalyzedModelPlan) *AnalyzedModelPlan {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	oldName := a.OldName
	if oldName == "" {
		oldName = later.OldName
	}

	return &AnalyzedModelPlan{
		OldName:       oldName,
		StatusChanges: mergeUniq(a.StatusChanges, later.StatusChanges),
	}
}

func (a *AnalyzedDocuments) merge(later *AnalyzedDocuments) *AnalyzedDocuments {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedDocuments{Count: a.Count + later.Count}
}

func (a *AnalyzedCrTdls) merge(later *AnalyzedCrTdls) *AnalyzedCrTdls {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedCrTdls{Activity: a.Activity || later.Activity}
}

func (a *AnalyzedPlanSections) merge(later *AnalyzedPlanSections) *AnalyzedPlanSections {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedPlanSections{
		Updated:                              mergeUniq(a.Updated, later.Updated),
		ReadyForReview:                       mergeUniq(a.ReadyForReview, later.ReadyForReview),
		ReadyForClearance:                    mergeUniq(a.ReadyForClearance, later.ReadyForClearance),
		DataExchangeApproachMarkedComplete:   a.DataExchangeApproachMarkedComplete || later.DataExchangeApproachMarkedComplete,
		IDDOCQuestionnaireMarkedComplete:     a.IDDOCQuestionnaireMarkedComplete || later.IDDOCQuestionnaireMarkedComplete,
		WaiverAssessmentSurveyMarkedComplete: a.WaiverAssessmentSurveyMarkedComplete || later.WaiverAssessmentSurveyMarkedComplete,
	}
}

func (a *AnalyzedModelLeads) merge(later *AnalyzedModelLeads) *AnalyzedModelLeads {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedModelLeads{
		Added: lo.UniqBy(lo.Flatten([][]AnalyzedModelLeadInfo{a.Added, later.Added}), func(lead AnalyzedModelLeadInfo) uuid.UUID {
			return lead.ID
		}),
	}
}

func (a *AnalyzedPlanDiscussions) merge(later *AnalyzedPlanDiscussions) *AnalyzedPlanDiscussions {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedPlanDiscussions{Activity: a.Activity || later.Activity}
}

func (a *AnalyzedPlanDataExchangeApproach) merge(later *AnalyzedPlanDataExchangeApproach) *AnalyzedPlanDataExchangeApproach {
	if a == nil {
		return later
	}
	if later == nil {
		return a
	}

	return &AnalyzedPlanDataExchangeApproach{Activity: a.Activity || later.Activity}
}
