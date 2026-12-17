package models

import (
	"github.com/google/uuid"
)

// PlanTask represents a task associated with a model plan
type PlanTask struct {
	baseStruct
	modelPlanRelation
	completedByRelation

	Key   PlanTaskKey   `json:"key" db:"key"`
	State PlanTaskState `json:"state" db:"state"`
}

// PlanTaskWithPreviousState wraps a plan task with the state it had immediately before the write
// that produced this result (see storage.PlanTaskUpdateStateByKey), so callers can tell whether a
// transition actually occurred without a separate read.
type PlanTaskWithPreviousState struct {
	PlanTask
	PreviousState PlanTaskState `json:"previousState" db:"previous_state"`
}

// PlanTaskKey is an enum representing the type of task
type PlanTaskKey string

// These constants represent the possible values of a PlanTaskKey
const (
	PlanTaskKeyModelPlan              PlanTaskKey = "MODEL_PLAN"
	PlanTaskKeyTwoPager               PlanTaskKey = "TWO_PAGER"
	PlanTaskKeyBsgModel               PlanTaskKey = "BSG_MODEL"
	PlanTaskKeyReviewRreg             PlanTaskKey = "REVIEW_RREG"
	PlanTaskKeySixPager               PlanTaskKey = "SIX_PAGER"
	PlanTaskKeyDataExchange           PlanTaskKey = "DATA_EXCHANGE"
	PlanTaskKeyWaiverAssessmentSurvey PlanTaskKey = "WAIVER_ASSESSMENT_SURVEY"
	PlanTaskKeyDraftIcip              PlanTaskKey = "DRAFT_ICIP"
	PlanTaskKeyMto                    PlanTaskKey = "MTO"
	PlanTaskKeyCRAndTDLs              PlanTaskKey = "CR_AND_TDLS"
	PlanTaskKeyPrepareForClearance    PlanTaskKey = "PREPARE_FOR_CLEARANCE"
	PlanTaskKeyApprovedIcip           PlanTaskKey = "APPROVED_ICIP"
	PlanTaskKeyOaPresentation         PlanTaskKey = "OA_PRESENTATION"
	PlanTaskKeyIddocQuestionnaire     PlanTaskKey = "IDDOC_QUESTIONNAIRE"
)

// PrepareForClearanceTriggerDays is how many days before a model plan's internal clearance start
// date the PREPARE_FOR_CLEARANCE task becomes actionable. This is evaluated by a scheduled job
// (see pkg/worker/prepare_for_clearance_job.go) rather than at read time, since the transition
// depends purely on elapsed time (now vs. a plan's clearanceStarts) rather than a discrete user
// action - persisting it on a real write is what lets it show up in Change History.
const PrepareForClearanceTriggerDays = 20

// manuallyMarkablePlanTaskKeys are the PlanTaskKeys whose status is set directly by a user via
// PlanTaskMarkComplete (pkg/graph/resolvers/plan_task.go) and the markPlanTaskComplete mutation,
// rather than calculated from other model state. MODEL_PLAN, MTO, and DATA_EXCHANGE are
// recalculated automatically (see pkg/graph/resolvers/plan_task_status_updates.go) and must not be
// included here, or a manual mark could be silently overwritten the next time their calculated
// status runs.
//
// Adding a new task key generally means touching three places: this map (only if it's manually
// markable), DefaultPlanTasks below, and either a new calculated-status function in
// plan_task_status_updates.go or reuse of PlanTaskMarkComplete.
var manuallyMarkablePlanTaskKeys = map[PlanTaskKey]bool{
	PlanTaskKeyTwoPager:       true,
	PlanTaskKeyBsgModel:       true,
	PlanTaskKeyReviewRreg:     true,
	PlanTaskKeySixPager:       true,
	PlanTaskKeyDraftIcip:      true,
	PlanTaskKeyOaPresentation: true,
	PlanTaskKeyApprovedIcip:   true,
	PlanTaskKeyCRAndTDLs:      true,
}

// PlanTaskDefault pairs a PlanTaskKey with the PlanTaskState it should start at when a model plan
// is created.
type PlanTaskDefault struct {
	Key   PlanTaskKey
	State PlanTaskState
}

// DefaultPlanTasks are the tasks seeded for every new model plan (see ModelPlanCreate in
// pkg/graph/resolvers/model_plan.go). SIX_PAGER starts UPCOMING and is activated to TO_DO by
// PlanTaskMarkComplete once TWO_PAGER is marked complete (see PlanTaskKey.ActivationTargets).
// DRAFT_ICIP starts UPCOMING and is activated once SIX_PAGER is marked complete.
// OA_PRESENTATION starts UPCOMING and is activated once SIX_PAGER is marked complete.
// CR_AND_TDLS starts NOT_NEEDED until the model selects Medicare FFS.
// IDDOC_QUESTIONNAIRE starts NOT_NEEDED and is synced from the 4i and ACO-OS questionnaire by a
// database trigger (see V308__Sync_IDDOC_Questionnaire_Plan_Task.sql).
// PREPARE_FOR_CLEARANCE starts UPCOMING and is activated by the clearance-date job.
// APPROVED_ICIP starts UPCOMING and moves to TO_DO once clearance starts (see
// ApprovedIcipStateForModelStatus).
var DefaultPlanTasks = []PlanTaskDefault{
	{PlanTaskKeyModelPlan, PlanTaskStateToDo},
	{PlanTaskKeyTwoPager, PlanTaskStateToDo},
	{PlanTaskKeyBsgModel, PlanTaskStateUpcoming},
	{PlanTaskKeyReviewRreg, PlanTaskStateUpcoming},
	{PlanTaskKeySixPager, PlanTaskStateUpcoming},
	{PlanTaskKeyDataExchange, PlanTaskStateToDo},
	{PlanTaskKeyWaiverAssessmentSurvey, PlanTaskStateToDo},
	{PlanTaskKeyDraftIcip, PlanTaskStateUpcoming},
	{PlanTaskKeyMto, PlanTaskStateToDo},
	{PlanTaskKeyCRAndTDLs, PlanTaskStateNotNeeded},
	{PlanTaskKeyIddocQuestionnaire, PlanTaskStateNotNeeded},
	{PlanTaskKeyPrepareForClearance, PlanTaskStateUpcoming},
	{PlanTaskKeyApprovedIcip, PlanTaskStateUpcoming},
	{PlanTaskKeyOaPresentation, PlanTaskStateUpcoming},
}

// IsManuallyMarkable reports whether a PlanTaskKey's status is set directly by a user
// (e.g. via a "mark complete" action) rather than calculated from other model state.
func (k PlanTaskKey) IsManuallyMarkable() bool {
	return manuallyMarkablePlanTaskKeys[k]
}

// planTaskActivationTriggers maps a manually-markable PlanTaskKey to the PlanTaskKey it activates
// (moves from UPCOMING to TO_DO) the moment the triggering key is marked complete. Activation is a
// one-way transition: the target task is never moved back to UPCOMING, even if the triggering task
// is later marked incomplete again (see PlanTaskMarkComplete in pkg/graph/resolvers/plan_task.go).
var planTaskActivationTriggers = map[PlanTaskKey][]PlanTaskKey{
	PlanTaskKeyTwoPager: {PlanTaskKeyBsgModel, PlanTaskKeyReviewRreg, PlanTaskKeySixPager},
	PlanTaskKeySixPager: {PlanTaskKeyDraftIcip, PlanTaskKeyOaPresentation},
}

// ActivationTargets returns the PlanTaskKeys that should activate (move from UPCOMING to TO_DO) when k
// is marked complete, if any are configured.
func (k PlanTaskKey) ActivationTargets() ([]PlanTaskKey, bool) {
	targets, ok := planTaskActivationTriggers[k]
	return targets, ok
}

// planTaskCharacteristicTriggers maps a selectable`KeyCharacteristic` to a `PlanTaskKey`
// for example, when `KeyCharacteristicMedicareFfsModel` is selected on a Model, the task `PlanTaskKeyCRAndTDLs`
// is enabled (i.e., remove `NOT_NEEDED` as the state and set back to `TO_DO`, `IN_PROGRESS`, or `COMPLETE`)
//
// `KeyCharacteristicMedicareFfsModel` is the only instance of this kind of trigger as of the writing of this feature (12/2026)
var planTaskCharacteristicTriggers = map[KeyCharacteristic][]PlanTaskKey{
	KeyCharacteristicMedicareFfsModel: {PlanTaskKeyCRAndTDLs},
}

// PlanTaskKeysForCharacteristics returns the tasks required by the selected key characteristics.
func PlanTaskKeysForCharacteristics(characteristics []string) map[PlanTaskKey]bool {
	required := make(map[PlanTaskKey]bool)
	for _, characteristic := range characteristics {
		for _, taskKey := range planTaskCharacteristicTriggers[KeyCharacteristic(characteristic)] {
			required[taskKey] = true
		}
	}
	return required
}

// ActivationTrigger returns what activates this given PlanTaskKey
func (k PlanTaskKey) ActivationTrigger() PlanTaskKey {
	for trigger, targets := range planTaskActivationTriggers {
		for _, target := range targets {
			if target == k {
				return trigger
			}
		}
	}
	return ""
}

// planTaskKeyDisplayNames are short human-readable names for a PlanTaskKey, used in notifications
// and change history. Keys without an entry fall back to their raw string value.
var planTaskKeyDisplayNames = map[PlanTaskKey]string{
	PlanTaskKeyModelPlan:              "Model Plan",
	PlanTaskKeyTwoPager:               "Prepare for your 2-page review meeting with CMMI Front Office",
	PlanTaskKeyBsgModel:               "BSG model kick off meeting",
	PlanTaskKeyReviewRreg:             "Review your model with RREG",
	PlanTaskKeySixPager:               "Prepare for your 6-page review meeting with CMMI Front Office",
	PlanTaskKeyDataExchange:           "Data exchange approach",
	PlanTaskKeyWaiverAssessmentSurvey: "Complete your waiver assessment survey",
	PlanTaskKeyDraftIcip:              "Start your ICIP",
	PlanTaskKeyMto:                    "Model-to-operations matrix (MTO)",
	PlanTaskKeyCRAndTDLs:              "Add your Original Medicare CRs and TDLs",
	PlanTaskKeyPrepareForClearance:    "Prepare for clearance",
	PlanTaskKeyOaPresentation:         "Office of the Administrator (OA) presentation",
	PlanTaskKeyApprovedIcip:           "Add approved ICIP",
	PlanTaskKeyIddocQuestionnaire:     "4i and ACO-OS questionnaire",
}

// DisplayName returns a short human-readable name for this task key.
func (k PlanTaskKey) DisplayName() string {
	if name, ok := planTaskKeyDisplayNames[k]; ok {
		return name
	}
	return string(k)
}

// planTaskKeyChangeHistoryNames are the task names shown in change history. These match the Tasks
// list UI's card heading (src/i18n/en-US/modelPlan/tasks.ts) rather than the shorter DisplayName()
// used in notifications. Only keys whose heading is constant across statuses are listed here; keys
// without an entry fall back to DisplayName().
var planTaskKeyChangeHistoryNames = map[PlanTaskKey]string{
	PlanTaskKeyTwoPager:       "Prepare for your 2-page review meeting with CMMI Front Office",
	PlanTaskKeySixPager:       "Prepare for your 6-page review meeting with CMMI Front Office",
	PlanTaskKeyOaPresentation: "Prepare for your presentation to the Office of the Administrator",
	PlanTaskKeyApprovedIcip:   "Add approved ICIP",
}

// ChangeHistoryDisplayName returns the task name shown in change history.
func (k PlanTaskKey) ChangeHistoryDisplayName() string {
	if name, ok := planTaskKeyChangeHistoryNames[k]; ok {
		return name
	}
	return k.DisplayName()
}

// ApprovedIcipStateForModelStatus returns the state of the APPROVED_ICIP task for a model status:
// TO_DO from INTERNAL_CMMI_CLEARANCE through ENDED, UPCOMING before that. The second return value
// is false for statuses that say nothing about clearance progress (PAUSED, CANCELED, or unknown),
// in which case the task's current state should be left alone.
func ApprovedIcipStateForModelStatus(status ModelStatus) (PlanTaskState, bool) {
	index := GetModelStatusChronologicalIndex(status)
	switch {
	case index < 0, status == ModelStatusPaused, status == ModelStatusCanceled:
		return "", false
	case index >= GetModelStatusChronologicalIndex(ModelStatusInternalCmmiClearance):
		return PlanTaskStateToDo, true
	default:
		return PlanTaskStateUpcoming, true
	}
}

// PlanTaskState is an enum representing the lifecycle state of a task, stored in the database.
type PlanTaskState string

// These constants represent the possible values of a PlanTaskState
const (
	PlanTaskStateNotNeeded  PlanTaskState = "NOT_NEEDED"
	PlanTaskStateUpcoming   PlanTaskState = "UPCOMING"
	PlanTaskStateToDo       PlanTaskState = "TO_DO"
	PlanTaskStateInProgress PlanTaskState = "IN_PROGRESS"
	PlanTaskStateComplete   PlanTaskState = "COMPLETE"
)

// NewPlanTask returns a new PlanTask for a given model plan and key
func NewPlanTask(
	principal uuid.UUID,
	modelPlanID uuid.UUID,
	key PlanTaskKey,
	state PlanTaskState,
) *PlanTask {
	return &PlanTask{
		Key:               key,
		State:             state,
		modelPlanRelation: NewModelPlanRelation(modelPlanID),
		baseStruct:        NewBaseStruct(principal),
	}
}
