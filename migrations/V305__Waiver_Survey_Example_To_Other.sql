-- The waiver assessment survey's "Yes" answers no longer have a free text example. Each *_example
-- column becomes a *_other column for the explanation when "Other" is chosen as the reason for a
-- "No" answer. Existing example text was for "Yes" answers, so it is cleared rather than carried over.

UPDATE waiver_assessment_survey
SET
    modifies_medicare_savings_programs_example = NULL,
    bundles_payments_example = NULL,
    offers_risk_sharing_arrangements_example = NULL,
    impacts_site_of_care_payments_example = NULL,
    modifies_care_team_scope_of_practice_example = NULL,
    modifies_care_delivery_with_claims_based_payments_example = NULL,
    modifies_quality_measurements_or_payments_via_waivers_example = NULL,
    impacts_medicaid_only_beneficiaries_example = NULL,
    impacts_home_community_based_service_payments_example = NULL,
    impacts_managed_care_waivers_example = NULL,
    offers_patient_incentives_safe_harbor_protection_example = NULL,
    offers_expenses_remuneration_safe_harbor_protection_example = NULL,
    modified_by = '00000001-0001-0001-0001-000000000001', -- MINT System Account
    modified_dts = CURRENT_TIMESTAMP
WHERE
    modifies_medicare_savings_programs_example IS NOT NULL
    OR bundles_payments_example IS NOT NULL
    OR offers_risk_sharing_arrangements_example IS NOT NULL
    OR impacts_site_of_care_payments_example IS NOT NULL
    OR modifies_care_team_scope_of_practice_example IS NOT NULL
    OR modifies_care_delivery_with_claims_based_payments_example IS NOT NULL
    OR modifies_quality_measurements_or_payments_via_waivers_example IS NOT NULL
    OR impacts_medicaid_only_beneficiaries_example IS NOT NULL
    OR impacts_home_community_based_service_payments_example IS NOT NULL
    OR impacts_managed_care_waivers_example IS NOT NULL
    OR offers_patient_incentives_safe_harbor_protection_example IS NOT NULL
    OR offers_expenses_remuneration_safe_harbor_protection_example IS NOT NULL;

ALTER TABLE waiver_assessment_survey RENAME COLUMN modifies_medicare_savings_programs_example TO modifies_medicare_savings_programs_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN bundles_payments_example TO bundles_payments_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN offers_risk_sharing_arrangements_example TO offers_risk_sharing_arrangements_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN impacts_site_of_care_payments_example TO impacts_site_of_care_payments_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN modifies_care_team_scope_of_practice_example TO modifies_care_team_scope_of_practice_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN modifies_care_delivery_with_claims_based_payments_example TO modifies_care_delivery_with_claims_based_payments_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN modifies_quality_measurements_or_payments_via_waivers_example TO modifies_quality_measurements_or_payments_via_waivers_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN impacts_medicaid_only_beneficiaries_example TO impacts_medicaid_only_beneficiaries_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN impacts_home_community_based_service_payments_example TO impacts_home_community_based_service_payments_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN impacts_managed_care_waivers_example TO impacts_managed_care_waivers_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN offers_patient_incentives_safe_harbor_protection_example TO offers_patient_incentives_safe_harbor_protection_other;
ALTER TABLE waiver_assessment_survey RENAME COLUMN offers_expenses_remuneration_safe_harbor_protection_example TO offers_expenses_remuneration_safe_harbor_protection_other;

ALTER TABLE waiver_assessment_survey
ALTER COLUMN modifies_medicare_savings_programs_other TYPE ZERO_STRING,
ALTER COLUMN bundles_payments_other TYPE ZERO_STRING,
ALTER COLUMN offers_risk_sharing_arrangements_other TYPE ZERO_STRING,
ALTER COLUMN impacts_site_of_care_payments_other TYPE ZERO_STRING,
ALTER COLUMN modifies_care_team_scope_of_practice_other TYPE ZERO_STRING,
ALTER COLUMN modifies_care_delivery_with_claims_based_payments_other TYPE ZERO_STRING,
ALTER COLUMN modifies_quality_measurements_or_payments_via_waivers_other TYPE ZERO_STRING,
ALTER COLUMN impacts_medicaid_only_beneficiaries_other TYPE ZERO_STRING,
ALTER COLUMN impacts_home_community_based_service_payments_other TYPE ZERO_STRING,
ALTER COLUMN impacts_managed_care_waivers_other TYPE ZERO_STRING,
ALTER COLUMN offers_patient_incentives_safe_harbor_protection_other TYPE ZERO_STRING,
ALTER COLUMN offers_expenses_remuneration_safe_harbor_protection_other TYPE ZERO_STRING;
