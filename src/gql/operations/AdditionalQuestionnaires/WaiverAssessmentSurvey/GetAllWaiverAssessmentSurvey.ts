import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetAllWaiverAssessmentSurvey($id: UUID!) {
    modelPlan(id: $id) {
      id
      basics {
        id
        modelCategory
        additionalModelCategories
        cmsCenters
        cmmiGroups
      }
      generalCharacteristics {
        id
        isNewModel
        existingModel
        currentModelPlanID
        existingModelID
        resemblesExistingModel
        resemblesExistingModelWhyHow
        resemblesExistingModelHow
        resemblesExistingModelWhich {
          names
        }
        resemblesExistingModelOtherSpecify
        resemblesExistingModelOtherSelected
        resemblesExistingModelOtherOption
        participationInModelPrecondition
        participationInModelPreconditionWhich {
          names
        }
        participationInModelPreconditionOtherSpecify
        participationInModelPreconditionOtherSelected
        participationInModelPreconditionOtherOption
        participationInModelPreconditionWhyHow
        keyCharacteristics
        keyCharacteristicsOther
        collectPlanBids
        managePartCDEnrollment
        planContractUpdated
        geographiesTargeted
        geographiesTargetedTypes
        geographiesStatesAndTerritories
        geographiesRegionTypes
        geographiesTargetedTypesOther
        geographiesTargetedAppliedTo
        geographiesTargetedAppliedToOther
        waiversRequired
        waiversRequiredTypes
      }

      questionnaires {
        waiverAssessmentSurvey {
          id
          status
          isComplete
          completedByUserAccount {
            id
            commonName
          }
          completedDts
          modifiedDts
          createdDts

          # Page 3 - Medicare payment waivers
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

          isEmptyWaiversConfirmed
        }
      }

      waiverInfo {
        commonWaivers {
          id
          name
          waiverType
          isSuggested
          willUseWaiver
          usingReason
          notUsingReason
        }
      }
    }
  }
`);
