package models

import "github.com/google/uuid"

// WaiverAssessmentSurveyStatus represents the work completion status of a waiver assessment survey
type WaiverAssessmentSurveyStatus string

// These constants represent the different values of WaiverAssessmentSurveyStatus
const (
	WaiverAssessmentSurveyStatusReady      WaiverAssessmentSurveyStatus = "READY"
	WaiverAssessmentSurveyStatusInProgress WaiverAssessmentSurveyStatus = "IN_PROGRESS"
	WaiverAssessmentSurveyStatusComplete   WaiverAssessmentSurveyStatus = "COMPLETE"
)

type NotSelectedReason string

const (
	NotSelectedReasonOutOfScope         NotSelectedReason = "OUT_OF_SCOPE"
	NotSelectedReasonOverlaps           NotSelectedReason = "OVERLAPS"
	NotSelectedReasonNotTesting         NotSelectedReason = "NOT_TESTING"
	NotSelectedReasonNotEngaged         NotSelectedReason = "NOT_ENGAGED"
	NotSelectedReasonFeedbackAgainstUse NotSelectedReason = "FEEDBACK_AGAINST_USE"
	NotSelectedReasonOther              NotSelectedReason = "OTHER"
)

// WaiverAssessmentSurvey represents the waiver assessment questionnaire for a model plan
type WaiverAssessmentSurvey struct {
	baseStruct
	modelPlanRelation
	completedByRelation

	// Page 3 - Medicare payment waivers
	ModifiesMedicareSavingsPrograms                       *bool              `json:"modifiesMedicareSavingsPrograms" db:"modifies_medicare_savings_programs"`
	ModifiesMedicareSavingsProgramsOther                  *string            `json:"modifiesMedicareSavingsProgramsOther" db:"modifies_medicare_savings_programs_other"`
	ModifiesMedicareSavingsProgramsWhyNot                 *NotSelectedReason `json:"modifiesMedicareSavingsProgramsWhyNot" db:"modifies_medicare_savings_programs_why_not"`
	BundlesPayments                                       *bool              `json:"bundlesPayments" db:"bundles_payments"`
	BundlesPaymentsOther                                  *string            `json:"bundlesPaymentsOther" db:"bundles_payments_other"`
	BundlesPaymentsWhyNot                                 *NotSelectedReason `json:"bundlesPaymentsWhyNot" db:"bundles_payments_why_not"`
	OffersRiskSharingArrangements                         *bool              `json:"offersRiskSharingArrangements" db:"offers_risk_sharing_arrangements"`
	OffersRiskSharingArrangementsOther                    *string            `json:"offersRiskSharingArrangementsOther" db:"offers_risk_sharing_arrangements_other"`
	OffersRiskSharingArrangementsWhyNot                   *NotSelectedReason `json:"offersRiskSharingArrangementsWhyNot" db:"offers_risk_sharing_arrangements_why_not"`
	ImpactsSiteOfCarePayments                             *bool              `json:"impactsSiteOfCarePayments" db:"impacts_site_of_care_payments"`
	ImpactsSiteOfCarePaymentsOther                        *string            `json:"impactsSiteOfCarePaymentsOther" db:"impacts_site_of_care_payments_other"`
	ImpactsSiteOfCarePaymentsWhyNot                       *NotSelectedReason `json:"impactsSiteOfCarePaymentsWhyNot" db:"impacts_site_of_care_payments_why_not"`
	ModifiesCareTeamScopeOfPractice                       *bool              `json:"modifiesCareTeamScopeOfPractice" db:"modifies_care_team_scope_of_practice"`
	ModifiesCareTeamScopeOfPracticeOther                  *string            `json:"modifiesCareTeamScopeOfPracticeOther" db:"modifies_care_team_scope_of_practice_other"`
	ModifiesCareTeamScopeOfPracticeWhyNot                 *NotSelectedReason `json:"modifiesCareTeamScopeOfPracticeWhyNot" db:"modifies_care_team_scope_of_practice_why_not"`
	ModifiesCareDeliveryWithClaimsBasedPayments           *bool              `json:"modifiesCareDeliveryWithClaimsBasedPayments" db:"modifies_care_delivery_with_claims_based_payments"`
	ModifiesCareDeliveryWithClaimsBasedPaymentsOther      *string            `json:"modifiesCareDeliveryWithClaimsBasedPaymentsOther" db:"modifies_care_delivery_with_claims_based_payments_other"`
	ModifiesCareDeliveryWithClaimsBasedPaymentsWhyNot     *NotSelectedReason `json:"modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot" db:"modifies_care_delivery_with_claims_based_payments_why_not"`
	ModifiesQualityMeasurementsOrPaymentsViaWaivers       *bool              `json:"modifiesQualityMeasurementsOrPaymentsViaWaivers" db:"modifies_quality_measurements_or_payments_via_waivers"`
	ModifiesQualityMeasurementsOrPaymentsViaWaiversOther  *string            `json:"modifiesQualityMeasurementsOrPaymentsViaWaiversOther" db:"modifies_quality_measurements_or_payments_via_waivers_other"`
	ModifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot *NotSelectedReason `json:"modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot" db:"modifies_quality_measurements_or_payments_via_waivers_why_not"`
	ImpactsMedicaidOnlyBeneficiaries                      *bool              `json:"impactsMedicaidOnlyBeneficiaries" db:"impacts_medicaid_only_beneficiaries"`
	ImpactsMedicaidOnlyBeneficiariesOther                 *string            `json:"impactsMedicaidOnlyBeneficiariesOther" db:"impacts_medicaid_only_beneficiaries_other"`
	ImpactsMedicaidOnlyBeneficiariesWhyNot                *NotSelectedReason `json:"impactsMedicaidOnlyBeneficiariesWhyNot" db:"impacts_medicaid_only_beneficiaries_why_not"`
	ImpactsHomeCommunityBasedServicePayments              *bool              `json:"impactsHomeCommunityBasedServicePayments" db:"impacts_home_community_based_service_payments"`
	ImpactsHomeCommunityBasedServicePaymentsOther         *string            `json:"impactsHomeCommunityBasedServicePaymentsOther" db:"impacts_home_community_based_service_payments_other"`
	ImpactsHomeCommunityBasedServicePaymentsWhyNot        *NotSelectedReason `json:"impactsHomeCommunityBasedServicePaymentsWhyNot" db:"impacts_home_community_based_service_payments_why_not"`
	ImpactsManagedCareWaivers                             *bool              `json:"impactsManagedCareWaivers" db:"impacts_managed_care_waivers"`
	ImpactsManagedCareWaiversOther                        *string            `json:"impactsManagedCareWaiversOther" db:"impacts_managed_care_waivers_other"`
	ImpactsManagedCareWaiversWhyNot                       *NotSelectedReason `json:"impactsManagedCareWaiversWhyNot" db:"impacts_managed_care_waivers_why_not"`
	OffersPatientIncentivesSafeHarborProtection           *bool              `json:"offersPatientIncentivesSafeHarborProtection" db:"offers_patient_incentives_safe_harbor_protection"`
	OffersPatientIncentivesSafeHarborProtectionOther      *string            `json:"offersPatientIncentivesSafeHarborProtectionOther" db:"offers_patient_incentives_safe_harbor_protection_other"`
	OffersPatientIncentivesSafeHarborProtectionWhyNot     *NotSelectedReason `json:"offersPatientIncentivesSafeHarborProtectionWhyNot" db:"offers_patient_incentives_safe_harbor_protection_why_not"`
	OffersExpensesRemunerationSafeHarborProtection        *bool              `json:"offersExpensesRemunerationSafeHarborProtection" db:"offers_expenses_remuneration_safe_harbor_protection"`
	OffersExpensesRemunerationSafeHarborProtectionOther   *string            `json:"offersExpensesRemunerationSafeHarborProtectionOther" db:"offers_expenses_remuneration_safe_harbor_protection_other"`
	OffersExpensesRemunerationSafeHarborProtectionWhyNot  *NotSelectedReason `json:"offersExpensesRemunerationSafeHarborProtectionWhyNot" db:"offers_expenses_remuneration_safe_harbor_protection_why_not"`
	AdditionalMedicaidSpecificWaivers                     *string            `json:"additionalMedicaidSpecificWaivers" db:"additional_medicaid_specific_waivers"`

	// Page 6 - Waiver selection and confirmation
	IsEmptyWaiversConfirmed *bool `json:"isEmptyWaiversConfirmed" db:"is_empty_waivers_confirmed"`

	Status WaiverAssessmentSurveyStatus `json:"status" db:"status"`
}

// IsComplete returns whether the waiver assessment survey has been marked as complete
func (w *WaiverAssessmentSurvey) IsComplete() bool {
	return w.Status == WaiverAssessmentSurveyStatusComplete
}

// NewWaiverAssessmentSurvey returns a new WaiverAssessmentSurvey object
func NewWaiverAssessmentSurvey(createdBy uuid.UUID, modelPlanID uuid.UUID) *WaiverAssessmentSurvey {
	return &WaiverAssessmentSurvey{
		baseStruct:        NewBaseStruct(createdBy),
		modelPlanRelation: NewModelPlanRelation(modelPlanID),
		Status:            WaiverAssessmentSurveyStatusReady,
	}
}
