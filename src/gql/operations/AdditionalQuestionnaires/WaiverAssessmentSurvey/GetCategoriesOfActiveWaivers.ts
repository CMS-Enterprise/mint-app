import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetCategoriesOfActiveWaivers($id: UUID!) {
    modelPlan(id: $id) {
      id
      questionnaires {
        waiverAssessmentSurvey {
          id

          modifiesMedicareSavingsPrograms
          modifiesMedicareSavingsProgramsOther
          modifiesMedicareSavingsProgramsWhyNot

          bundlesPayments
          bundlesPaymentsOther
          bundlesPaymentsWhyNot

          offersRiskSharingArrangements
          offersRiskSharingArrangementsOther
          offersRiskSharingArrangementsWhyNot

          impactsSiteOfCarePayments
          impactsSiteOfCarePaymentsOther
          impactsSiteOfCarePaymentsWhyNot

          modifiesCareTeamScopeOfPractice
          modifiesCareTeamScopeOfPracticeOther
          modifiesCareTeamScopeOfPracticeWhyNot

          modifiesCareDeliveryWithClaimsBasedPayments
          modifiesCareDeliveryWithClaimsBasedPaymentsOther
          modifiesCareDeliveryWithClaimsBasedPaymentsWhyNot

          modifiesQualityMeasurementsOrPaymentsViaWaivers
          modifiesQualityMeasurementsOrPaymentsViaWaiversOther
          modifiesQualityMeasurementsOrPaymentsViaWaiversWhyNot

          impactsMedicaidOnlyBeneficiaries
          impactsMedicaidOnlyBeneficiariesOther
          impactsMedicaidOnlyBeneficiariesWhyNot

          impactsHomeCommunityBasedServicePayments
          impactsHomeCommunityBasedServicePaymentsOther
          impactsHomeCommunityBasedServicePaymentsWhyNot

          impactsManagedCareWaivers
          impactsManagedCareWaiversOther
          impactsManagedCareWaiversWhyNot

          offersPatientIncentivesSafeHarborProtection
          offersPatientIncentivesSafeHarborProtectionOther
          offersPatientIncentivesSafeHarborProtectionWhyNot

          offersExpensesRemunerationSafeHarborProtection
          offersExpensesRemunerationSafeHarborProtectionOther
          offersExpensesRemunerationSafeHarborProtectionWhyNot
        }
      }
      waiverInfo {
        commonWaivers {
          id
        }
      }
    }
  }
`);
