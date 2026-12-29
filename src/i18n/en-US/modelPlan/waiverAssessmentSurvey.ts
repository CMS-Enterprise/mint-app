import { TranslationWaiverAssessmentSurvey } from 'types/translation';

import {
  CommonWaiverType,
  NotSelectedReason,
  TranslationDataType,
  TranslationFormType
} from '../../../gql/generated/graphql';

const notSelectedReasonOptions: Record<NotSelectedReason, string> = {
  OUT_OF_SCOPE: 'Outside scope of model (e.g. this is a Medicaid-only model)',
  OVERLAPS:
    'This type overlaps with another model test or incentive (e.g. payment or scope of practice)',
  NOT_TESTING:
    'The model will not be testing this payment type (e.g., this model will not be testing bundles)',
  NOT_ENGAGED:
    'The users of this waiver type are not a part of this model. (e.g. WISeR, CGT)',
  FEEDBACK_AGAINST_USE:
    'This model received feedback from participants against waiver use',
  OTHER: 'Other'
};

const waiverAssessmentSurvey: TranslationWaiverAssessmentSurvey = {
  modifiesMedicareSavingsPrograms: {
    gqlField: 'modifiesMedicareSavingsPrograms',
    goField: 'ModifiesMedicareSavingsPrograms',
    dbField: 'modifies_medicare_savings_programs',
    label: 'Does your model modify Medicare shared savings programs?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.01,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () => waiverAssessmentSurvey.modifiesMedicareSavingsProgramsWhyNot
      ]
    }
  },
  modifiesMedicareSavingsProgramsWhyNot: {
    gqlField: 'modifiesMedicareSavingsProgramsWhyNot',
    goField: 'ModifiesMedicareSavingsProgramsWhyNot',
    dbField: 'modifies_medicare_savings_programs_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'modifiesMedicareSavingsProgramsOther'
    },
    order: 3.012,
    parentRelation: () => waiverAssessmentSurvey.modifiesMedicareSavingsPrograms
  },
  modifiesMedicareSavingsProgramsOther: {
    gqlField: 'modifiesMedicareSavingsProgramsOther',
    goField: 'ModifiesMedicareSavingsProgramsOther',
    dbField: 'modifies_medicare_savings_programs_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.013,
    isOtherType: true,
    otherParentField: 'modifiesMedicareSavingsProgramsWhyNot'
  },
  bundlesPayments: {
    gqlField: 'bundlesPayments',
    goField: 'BundlesPayments',
    dbField: 'bundles_payments',
    label: 'Does your model bundle payments?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.02,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [() => waiverAssessmentSurvey.bundlesPaymentsWhyNot]
    }
  },
  bundlesPaymentsWhyNot: {
    gqlField: 'bundlesPaymentsWhyNot',
    goField: 'BundlesPaymentsWhyNot',
    dbField: 'bundles_payments_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'bundlesPaymentsOther'
    },
    order: 3.022,
    parentRelation: () => waiverAssessmentSurvey.bundlesPayments
  },
  bundlesPaymentsOther: {
    gqlField: 'bundlesPaymentsOther',
    goField: 'BundlesPaymentsOther',
    dbField: 'bundles_payments_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.023,
    isOtherType: true,
    otherParentField: 'bundlesPaymentsWhyNot'
  },
  offersRiskSharingArrangements: {
    gqlField: 'offersRiskSharingArrangements',
    goField: 'OffersRiskSharingArrangements',
    dbField: 'offers_risk_sharing_arrangements',
    label: 'Does your model offer risk sharing arrangements?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.03,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [() => waiverAssessmentSurvey.offersRiskSharingArrangementsWhyNot]
    }
  },
  offersRiskSharingArrangementsWhyNot: {
    gqlField: 'offersRiskSharingArrangementsWhyNot',
    goField: 'OffersRiskSharingArrangementsWhyNot',
    dbField: 'offers_risk_sharing_arrangements_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'offersRiskSharingArrangementsOther'
    },
    order: 3.032,
    parentRelation: () => waiverAssessmentSurvey.offersRiskSharingArrangements
  },
  offersRiskSharingArrangementsOther: {
    gqlField: 'offersRiskSharingArrangementsOther',
    goField: 'OffersRiskSharingArrangementsOther',
    dbField: 'offers_risk_sharing_arrangements_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.033,
    isOtherType: true,
    otherParentField: 'offersRiskSharingArrangementsWhyNot'
  },
  impactsSiteOfCarePayments: {
    gqlField: 'impactsSiteOfCarePayments',
    goField: 'ImpactsSiteOfCarePayments',
    dbField: 'impacts_site_of_care_payments',
    label: 'Will your model be impacting site of care payments?',
    sublabel: 'For example: telehealth, at home',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.04,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [() => waiverAssessmentSurvey.impactsSiteOfCarePaymentsWhyNot]
    }
  },
  impactsSiteOfCarePaymentsWhyNot: {
    gqlField: 'impactsSiteOfCarePaymentsWhyNot',
    goField: 'ImpactsSiteOfCarePaymentsWhyNot',
    dbField: 'impacts_site_of_care_payments_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'impactsSiteOfCarePaymentsOther'
    },
    order: 3.042,
    parentRelation: () => waiverAssessmentSurvey.impactsSiteOfCarePayments
  },
  impactsSiteOfCarePaymentsOther: {
    gqlField: 'impactsSiteOfCarePaymentsOther',
    goField: 'ImpactsSiteOfCarePaymentsOther',
    dbField: 'impacts_site_of_care_payments_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.043,
    isOtherType: true,
    otherParentField: 'impactsSiteOfCarePaymentsWhyNot'
  },
  modifiesCareTeamScopeOfPractice: {
    gqlField: 'modifiesCareTeamScopeOfPractice',
    goField: 'ModifiesCareTeamScopeOfPractice',
    dbField: 'modifies_care_team_scope_of_practice',
    label: 'Will your model be modifying the care teams’ scope of practice?',
    sublabel:
      'For example: Nurse Practitioner (NP)/Physician’s Assistant (PA) flexibility, Community Health Worker (CHW) inclusion, etc.',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.05,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () => waiverAssessmentSurvey.modifiesCareTeamScopeOfPracticeWhyNot
      ]
    }
  },
  modifiesCareTeamScopeOfPracticeWhyNot: {
    gqlField: 'modifiesCareTeamScopeOfPracticeWhyNot',
    goField: 'ModifiesCareTeamScopeOfPracticeWhyNot',
    dbField: 'modifies_care_team_scope_of_practice_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'modifiesCareTeamScopeOfPracticeOther'
    },
    order: 3.052,
    parentRelation: () => waiverAssessmentSurvey.modifiesCareTeamScopeOfPractice
  },
  modifiesCareTeamScopeOfPracticeOther: {
    gqlField: 'modifiesCareTeamScopeOfPracticeOther',
    goField: 'ModifiesCareTeamScopeOfPracticeOther',
    dbField: 'modifies_care_team_scope_of_practice_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.053,
    isOtherType: true,
    otherParentField: 'modifiesCareTeamScopeOfPracticeWhyNot'
  },
  modifiesCareDeliveryWithClaimsBasedPayments: {
    gqlField: 'modifiesCareDeliveryWithClaimsBasedPayments',
    goField: 'ModifiesCareDeliveryWithClaimsBasedPayments',
    dbField: 'modifies_care_delivery_with_claims_based_payments',
    label:
      'Will your model be modifying how care is delivered with claims-based payments?',
    sublabel: 'For example: diabetic shoes',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.06,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () =>
          waiverAssessmentSurvey.modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot
      ]
    }
  },
  modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot: {
    gqlField: 'modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot',
    goField: 'ModifiesCareDeliveryWithClaimsBasedPaymentsWhyNot',
    dbField: 'modifies_care_delivery_with_claims_based_payments_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'modifiesCareDeliveryWithClaimsBasedPaymentsOther'
    },
    order: 3.062,
    parentRelation: () =>
      waiverAssessmentSurvey.modifiesCareDeliveryWithClaimsBasedPayments
  },
  modifiesCareDeliveryWithClaimsBasedPaymentsOther: {
    gqlField: 'modifiesCareDeliveryWithClaimsBasedPaymentsOther',
    goField: 'ModifiesCareDeliveryWithClaimsBasedPaymentsOther',
    dbField: 'modifies_care_delivery_with_claims_based_payments_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.063,
    isOtherType: true,
    otherParentField: 'modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot'
  },
  modifiesQualityMeasurementsOrPaymentsViaWaivers: {
    gqlField: 'modifiesQualityMeasurementsOrPaymentsViaWaivers',
    goField: 'ModifiesQualityMeasurementsOrPaymentsViaWaivers',
    dbField: 'modifies_quality_measurements_or_payments_via_waivers',
    label:
      'Will your model be modifying quality measurements or payments via waivers?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.07,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () =>
          waiverAssessmentSurvey.modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot
      ]
    }
  },
  modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot: {
    gqlField: 'modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot',
    goField: 'ModifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot',
    dbField: 'modifies_quality_measurements_or_payments_via_waivers_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'modifiesQualityMeasurementsOrPaymentsViaWaiversOther'
    },
    order: 3.072,
    parentRelation: () =>
      waiverAssessmentSurvey.modifiesQualityMeasurementsOrPaymentsViaWaivers
  },
  modifiesQualityMeasurementsOrPaymentsViaWaiversOther: {
    gqlField: 'modifiesQualityMeasurementsOrPaymentsViaWaiversOther',
    goField: 'ModifiesQualityMeasurementsOrPaymentsViaWaiversOther',
    dbField: 'modifies_quality_measurements_or_payments_via_waivers_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.073,
    isOtherType: true,
    otherParentField: 'modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot'
  },
  impactsMedicaidOnlyBeneficiaries: {
    gqlField: 'impactsMedicaidOnlyBeneficiaries',
    goField: 'ImpactsMedicaidOnlyBeneficiaries',
    dbField: 'impacts_medicaid_only_beneficiaries',
    label: 'Does your model impact Medicaid-only beneficiaries?',
    sublabel: 'Not including duals.',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.08,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () => waiverAssessmentSurvey.impactsMedicaidOnlyBeneficiariesWhyNot
      ]
    }
  },
  impactsMedicaidOnlyBeneficiariesWhyNot: {
    gqlField: 'impactsMedicaidOnlyBeneficiariesWhyNot',
    goField: 'ImpactsMedicaidOnlyBeneficiariesWhyNot',
    dbField: 'impacts_medicaid_only_beneficiaries_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'impactsMedicaidOnlyBeneficiariesOther'
    },
    order: 3.082,
    parentRelation: () =>
      waiverAssessmentSurvey.impactsMedicaidOnlyBeneficiaries
  },
  impactsMedicaidOnlyBeneficiariesOther: {
    gqlField: 'impactsMedicaidOnlyBeneficiariesOther',
    goField: 'ImpactsMedicaidOnlyBeneficiariesOther',
    dbField: 'impacts_medicaid_only_beneficiaries_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.083,
    isOtherType: true,
    otherParentField: 'impactsMedicaidOnlyBeneficiariesWhyNot'
  },
  impactsHomeCommunityBasedServicePayments: {
    gqlField: 'impactsHomeCommunityBasedServicePayments',
    goField: 'ImpactsHomeCommunityBasedServicePayments',
    dbField: 'impacts_home_community_based_service_payments',
    label: 'Does your model impact home- and community-based service payments?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.09,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () =>
          waiverAssessmentSurvey.impactsHomeCommunityBasedServicePaymentsWhyNot
      ]
    }
  },
  impactsHomeCommunityBasedServicePaymentsWhyNot: {
    gqlField: 'impactsHomeCommunityBasedServicePaymentsWhyNot',
    goField: 'ImpactsHomeCommunityBasedServicePaymentsWhyNot',
    dbField: 'impacts_home_community_based_service_payments_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'impactsHomeCommunityBasedServicePaymentsOther'
    },
    order: 3.092,
    parentRelation: () =>
      waiverAssessmentSurvey.impactsHomeCommunityBasedServicePayments
  },
  impactsHomeCommunityBasedServicePaymentsOther: {
    gqlField: 'impactsHomeCommunityBasedServicePaymentsOther',
    goField: 'ImpactsHomeCommunityBasedServicePaymentsOther',
    dbField: 'impacts_home_community_based_service_payments_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.093,
    isOtherType: true,
    otherParentField: 'impactsHomeCommunityBasedServicePaymentsWhyNot'
  },
  impactsManagedCareWaivers: {
    gqlField: 'impactsManagedCareWaivers',
    goField: 'ImpactsManagedCareWaivers',
    dbField: 'impacts_managed_care_waivers',
    label: 'Does your model impact managed care waivers?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.1,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [() => waiverAssessmentSurvey.impactsManagedCareWaiversWhyNot]
    }
  },
  impactsManagedCareWaiversWhyNot: {
    gqlField: 'impactsManagedCareWaiversWhyNot',
    goField: 'ImpactsManagedCareWaiversWhyNot',
    dbField: 'impacts_managed_care_waivers_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'impactsManagedCareWaiversOther'
    },
    order: 3.102,
    parentRelation: () => waiverAssessmentSurvey.impactsManagedCareWaivers
  },
  impactsManagedCareWaiversOther: {
    gqlField: 'impactsManagedCareWaiversOther',
    goField: 'ImpactsManagedCareWaiversOther',
    dbField: 'impacts_managed_care_waivers_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.103,
    isOtherType: true,
    otherParentField: 'impactsManagedCareWaiversWhyNot'
  },
  offersPatientIncentivesSafeHarborProtection: {
    gqlField: 'offersPatientIncentivesSafeHarborProtection',
    goField: 'OffersPatientIncentivesSafeHarborProtection',
    dbField: 'offers_patient_incentives_safe_harbor_protection',
    label:
      'Will your model offer safe harbor protection of patient incentives (including reduced cost-sharing or additional services)?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.11,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () =>
          waiverAssessmentSurvey.offersPatientIncentivesSafeHarborProtectionWhyNot
      ]
    }
  },
  offersPatientIncentivesSafeHarborProtectionWhyNot: {
    gqlField: 'offersPatientIncentivesSafeHarborProtectionWhyNot',
    goField: 'OffersPatientIncentivesSafeHarborProtectionWhyNot',
    dbField: 'offers_patient_incentives_safe_harbor_protection_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'offersPatientIncentivesSafeHarborProtectionOther'
    },
    order: 3.112,
    parentRelation: () =>
      waiverAssessmentSurvey.offersPatientIncentivesSafeHarborProtection
  },
  offersPatientIncentivesSafeHarborProtectionOther: {
    gqlField: 'offersPatientIncentivesSafeHarborProtectionOther',
    goField: 'OffersPatientIncentivesSafeHarborProtectionOther',
    dbField: 'offers_patient_incentives_safe_harbor_protection_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.113,
    isOtherType: true,
    otherParentField: 'offersPatientIncentivesSafeHarborProtectionWhyNot'
  },
  offersExpensesRemunerationSafeHarborProtection: {
    gqlField: 'offersExpensesRemunerationSafeHarborProtection',
    goField: 'OffersExpensesRemunerationSafeHarborProtection',
    dbField: 'offers_expenses_remuneration_safe_harbor_protection',
    label:
      'Will your model offer safe harbor protection related to expenses or remuneration?',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.RADIO,
    order: 3.12,
    options: {
      true: 'Yes',
      false: 'No'
    },
    childRelation: {
      false: [
        () =>
          waiverAssessmentSurvey.offersExpensesRemunerationSafeHarborProtectionWhyNot
      ]
    }
  },
  offersExpensesRemunerationSafeHarborProtectionWhyNot: {
    gqlField: 'offersExpensesRemunerationSafeHarborProtectionWhyNot',
    goField: 'OffersExpensesRemunerationSafeHarborProtectionWhyNot',
    dbField: 'offers_expenses_remuneration_safe_harbor_protection_why_not',
    label: 'Please explain why not',
    sublabel:
      'If you choose "Other", you will be asked to provide an explanation.',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.SELECT,
    options: notSelectedReasonOptions,
    optionsRelatedInfo: {
      OTHER: 'offersExpensesRemunerationSafeHarborProtectionOther'
    },
    order: 3.122,
    parentRelation: () =>
      waiverAssessmentSurvey.offersExpensesRemunerationSafeHarborProtection
  },
  offersExpensesRemunerationSafeHarborProtectionOther: {
    gqlField: 'offersExpensesRemunerationSafeHarborProtectionOther',
    goField: 'OffersExpensesRemunerationSafeHarborProtectionOther',
    dbField: 'offers_expenses_remuneration_safe_harbor_protection_other',
    label: 'Please describe "Other"',
    exportLabel: 'Please describe "Other"',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 3.123,
    isOtherType: true,
    otherParentField: 'offersExpensesRemunerationSafeHarborProtectionWhyNot'
  },
  additionalMedicaidSpecificWaivers: {
    gqlField: 'additionalMedicaidSpecificWaivers',
    goField: 'AdditionalMedicaidSpecificWaivers',
    dbField: 'additional_medicaid_specific_waivers',
    label:
      'Are there any other Medicaid-specific waivers of interest that are not outlined here?',
    dataType: TranslationDataType.STRING,
    formType: TranslationFormType.TEXTAREA,
    order: 5.06
  },
  isEmptyWaiversConfirmed: {
    gqlField: 'isEmptyWaiversConfirmed',
    goField: 'IsEmptyWaiversConfirmed',
    dbField: 'is_empty_waivers_confirmed',
    label: 'Check this box to confirm your model does not require any waivers',
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.CHECKBOX,
    order: 4.1,
    options: {
      true: 'Check this box to confirm your model does not require any waivers',
      false: 'No'
    },
    hideFromReadonly: true
  },
  status: {
    gqlField: 'status',
    goField: 'Status',
    dbField: 'status',
    label: 'Questionnaire status',
    dataType: TranslationDataType.ENUM,
    formType: TranslationFormType.CHECKBOX,
    order: 8.01,
    options: {
      READY: 'Not started',
      IN_PROGRESS: 'In progress',
      COMPLETE: 'Complete'
    },
    hideFromReadonly: true
  },
  isComplete: {
    gqlField: 'isComplete',
    goField: 'IsComplete',
    dbField: 'is_complete', // Note: Computed from status field
    label: 'Questionnaire status',
    hideRelatedQuestionAlert: true,
    dataType: TranslationDataType.BOOLEAN,
    formType: TranslationFormType.CHECKBOX,
    order: 8.02,
    options: {
      true: 'This questionnaire (waiver assessment survey) is complete.',
      false: 'No'
    },
    hideFromReadonly: true
  }
};

const waiverTypes: Record<
  CommonWaiverType,
  { heading: string; description: string; shortName: string }
> = {
  [CommonWaiverType.FRAUD_ABUSE]: {
    heading: 'Fraud and abuse waivers, safe harbors, and exceptions',
    description:
      'The following questions will help us rule out waivers that may not be applicable to your model, reducing the total number of questions you need to answer to complete this survey. Specifically, your answers in this section may help rule out any groups of fraud and abuse waivers, safe harbors, and exceptions. More often than not, if you are not using one waiver in a grouping, that group of waivers doesn’t apply to your model.',
    shortName: 'Fraud and abuse waiver'
  },
  [CommonWaiverType.MEDICARE_PAYMENT]: {
    heading: 'Medicare payment waiver',
    description:
      'The following questions will help us rule out waivers that may not be applicable to your model, reducing the total number of questions you need to answer to complete this survey. Specifically, your answers in this section may help rule out any groups of Medicare payment waivers. More often than not, if you are not using one waiver in a grouping, that group of waivers doesn’t apply to your model.',
    shortName: 'Medicare payment waiver'
  },
  [CommonWaiverType.MEDICAID_PAYMENT]: {
    heading: 'Medicaid waiver',
    description:
      'The following questions will help us rule out waivers that may not be applicable to your model, reducing the total number of questions you need to answer to complete this survey. Specifically, your answers in this section may help rule out any groups of Medicaid payment waivers. More often than not, if you are not using one waiver in a grouping, that group of waivers doesn’t apply to your model.',
    shortName: 'Medicaid waiver'
  },
  [CommonWaiverType.PROGRAM_MEDICARE_BE]: {
    heading: 'Medicare program waiver',
    description:
      'The following questions will help us rule out waivers that may not be applicable to your model, reducing the total number of questions you need to answer to complete this survey. Specifically, your answers in this section may help rule out any groups of Program waivers (Medicare BEs). More often than not, if you are not using one waiver in a grouping, that group of waivers doesn’t apply to your model.',
    shortName: 'Medicare program waiver'
  },
  [CommonWaiverType.UNKNOWN]: {
    heading: 'Unknown waiver type',
    description: 'The following waivers do not have a known waiver type.',
    shortName: 'Unknown waiver type'
  }
};

const waiverAssessmentSurveyMisc = {
  heading: 'Waiver assessment survey',
  bannerText:
    'Your waiver assessment survey can only be accessed by one person at a time. If you are not actively editing or reviewing this section, please exit out of it so others can access it.',
  description:
    'The mandatory Program and Payment Waiver Assessment Survey helps CMMI to determine which models will use which waivers. CMMI Leadership assumes that program and payment waivers will be utilized in all new models unless specifically justified otherwise. This policy shift reflects our commitment to maximizing flexibility and innovation potential while maintaining appropriate oversight and beneficiary protections. Model Leads within the Center for Medicare and Medicaid Innovation (CMMI) play a critical role in developing innovative healthcare delivery and payment models that advance the triple aim of better care, healthier populations, and lower costs.',
  needHelpDiscussion: 'Need help with your waiver assessment survey?',
  aboutWaiverAssessmentSurvey: {
    heading: 'About completing the waiver assessment survey',
    description:
      'This survey will help determine which specific waivers are most appropriate for your model, ensure proper justification for waiver selections, and identify any instances where standard CMS authorities may be sufficient without additional waiver flexibility.',
    whyDoINeedToCompleteThisSurvey: 'Why do I need to complete this survey?',
    yourResponsesWill: 'Your responses will:',
    whyDoINeedToCompleteThisSurveyItems: [
      'Inform stakeholder engagement strategies',
      'Support operational planning and implementation timelines',
      'Ensure compliance with statutory and regulatory requirements'
    ],
    whosInvolved: 'Who’s involved',
    whosInvolvedDescription:
      'Model Leads (with the assistance of other model team members as necessary), will work to complete this survey and help determine which waivers are needed for this model. This will help the Front Office, group leadership, and other MINT users understand which waivers you are utilizing and understands the reasons why you are not using other available waivers. If you have any questions, please email the MINT Team.',
    modelTeam: 'Model team',
    modelTeamDescription:
      'Other model team members responsible for waiver activities should work with the Model Lead to complete the questions in this survey.',
    modelLead: 'Model Lead',
    email: 'Email the MINT Team',
    whatHappenNext: 'What happens next',
    whatHappenNextDescription:
      'Your model will be automatically added to a list outlining all of the waivers used across all CMMI models. The CMMI Front Office (FO), group leadership, and other users will have access to which waivers you are utilizing, as well as your answers where you are not using waivers. '
  },
  modelPlanQuestions: {
    heading: 'Model Plan questions',
    description:
      'The following questions are included in your Model Plan and will help verify which waivers may be required for your model. Please check any answers entered and update any that are not accurate.',
    infoAlert:
      'Any answers updated as a part of this survey will also be updated in the Model Plan.',
    updateAnswers: 'Update answers (show questions)',
    hideQuestions: 'Hide questions'
  },
  waiverInfoPanel: {
    heading: 'Waiver information',
    participationAgreementLanguage: 'Link to Participation Agreement Language',
    cmmiWaiverPointOfContact: 'CMMI waiver point of contact',
    noPointOfContactListed: 'No point of contact listed',
    waiverType: 'Waiver type',
    waiverTypeLabels: {
      FRAUD_ABUSE: 'Fraud and abuse',
      MEDICARE_PAYMENT: 'Payment',
      PROGRAM_MEDICARE_BE: 'Program',
      MEDICAID_PAYMENT: 'Medicaid',
      UNKNOWN: 'Unknown'
    },
    waiverFocus: 'Waiver focus',
    whatIsWaived: 'What is waived?',
    hasStandardizationEffort: 'Is there a waiver standardization effort?',
    hasClaimsDataOrRREGAnalysis: 'Is claims data or RREG analysis available?',
    isUsedInActiveModels: 'Is this waiver used in active models?',
    willUseWaiverLabel: 'Do you plan to use this waiver with your model?',
    willUseWaiverHelpText:
      'Your answer to this question may reveal additional questions to be answered.',
    willUseWaiver_true: 'You said your model will use this waiver',
    willUseWaiver_false: 'You said your model will not use this waiver',
    changeResponse: 'Change response',
    removeWaiver: 'Remove waiver',
    usingReason: 'Please explain why your model intends to use this waiver',
    notUsingReason: 'Please explain why your model is not using this waiver.'
  },
  categoriesOfActiveWaivers: {
    heading: 'Categories of active waivers',
    description:
      'The following questions will help us rule out waivers that may not be applicable to your model, reducing the total number of questions you need to answer to complete this survey. The waivers you select using these questions are all currently used in active models.',
    whichWaiversApply: 'Which active waivers does this question apply to?',
    activeWaiversModal: {
      heading: 'Active waivers in this category',
      questionLabel:
        '<bold>Waiver category question:</bold> {{surveyQuestion}}',
      description:
        'If you answer “No” to the above question, MINT will rule out the following waivers. You may override MINT’s suggestions and select these waivers if they are still applicable to your model.',
      noActiveWaivers:
        'There are not currently any waivers associated with this waiver category question.'
    }
  },
  availableWaivers: {
    heading: 'Available waivers',
    description:
      'There are {{count}} total available waivers that are currently used in active models. Based on your answers to the above questions, MINT will rule out any waivers that are likely not needed for your model. You will be asked to confirm waiver selections on the next page. Adjusting your answers to the questions above may change the list of suggested waivers.'
  },
  ...waiverTypes,
  waiverSelectionAndConfirmation: {
    heading: 'Waiver selection and confirmation',
    description:
      'Confirm which waivers your model will use, and justify any you plan not to use. You may also review waivers that have been ruled out by previous questions and you may select them for your model to use.',
    suggestedWaivers: {
      heading: 'Suggested waivers',
      description:
        'The waivers below are all currently used in active models, and are therefore more likely to be used in new models.',
      emptyAlert:
        'Your answers on the previous page have ruled out all available active waivers. Confirm that your model does not require waivers, review and update your answers, or select from the list of ruled out waivers below.'
    },
    learnMoreAboutThisWaiver: 'Learn more about this waiver',
    iPlanToUseThisWaiver: 'I plan to use this waiver for my model',
    otherWaivers: {
      heading: 'Other waivers',
      description:
        'The waivers below were filtered out based on your answers earlier in this form. If you see any that you know your model will use, please select the button labeled “I plan to use this waiver for my model”. To see more details about each waiver, including a description and other information, please select the button labeled “Learn more about this waiver”.',
      name: 'Waiver name',
      action: 'Actions',
      emptyAlert:
        'There are no other waivers that were filtered out based on your answers in this form.'
    }
  },
  confirmAndSubmit: {
    heading: 'Confirm your waiver selections',
    description:
      'Check through your waiver selections, and if everything looks accurate, mark this survey as complete.',
    summaryBox: {
      title: 'Want to review all past CMMI waivers?',
      text: 'Visit <link1>Waivers List in SharePoint</link1> to learn more',
      link: 'https://cmsgovonline.sharepoint.com/sites/CMS-SharePoint-CMMI-Classic/PP/DAPMI/Lists/Existing%20Models/Waiver%20and%20Background%20Language.aspx'
    },
    saveAndExit: 'Save and exit questionnaire',
    questionnaireStatus: 'Questionnaire status',
    questionnaireComplete:
      'This questionnaire (waiver assessment survey) is complete.',
    questionnaireStatusAlert:
      'You must complete all questions in this form before you can mark it as complete.',
    editSection: 'Edit this section'
  },
  selectedWaivers: {
    heading: 'Selected waivers ({{waiverCount}})',
    emptyAlert: 'This model has not yet selected any waivers.',
    readonlyColumns: {
      waiverName: 'Waiver name',
      reason: 'Reason',
      actions: 'Actions',
      viewDetails: 'Learn more about this waiver'
    },
    notSuggestedInfo:
      'This waiver was not originally suggested for this model. <button>View the reason for including it.</button>'
  },
  waiverUsageReasonModal: {
    heading: 'Waiver usage reason',
    waiverTitle: '<bold>Waiver title:</bold> {{waiverTitle}}',
    usageReason: '<bold>Usage reason:</bold> {{usageReason}}',
    alertText:
      'MINT suggests waivers based on answers to questions in the waiver assessment survey. Model teams who elect to use waivers not suggested by MINT are asked to confirm why they plan to use that waiver.'
  },
  declinedWaivers: {
    heading: 'Declined waivers ({{waiverCount}})',
    emptyAlert: 'This model has not yet declined any waivers.'
  },
  modelNotRequireWaivers: 'This model will not require any waivers.',
  waiverType: {
    FRAUD_ABUSE: 'Fraud and abuse waivers, safe harbors, and exceptions',
    MEDICARE_PAYMENT: 'Medicare payment waivers',
    PROGRAM_MEDICARE_BE: 'Program waivers - Medicare BEs',
    MEDICAID_PAYMENT: 'Medicaid payment waivers',
    UNKNOWN: 'Unknown waiver type'
  }
};

export { waiverAssessmentSurvey, waiverAssessmentSurveyMisc };
