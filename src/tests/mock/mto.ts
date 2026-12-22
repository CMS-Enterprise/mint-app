import { MockedResponse } from '@apollo/client/testing';
import {
  GetCollaborationAreaQuery,
  GetMilestoneSuggestedAnswerDocument,
  GetModelToOperationsMatrixDocument,
  GetModelToOperationsMatrixQuery,
  GetModelToOperationsMatrixQueryVariables,
  GetMtoAllCommonMilestonesDocument,
  GetMtoAllCommonMilestonesQuery,
  GetMtoAllCommonMilestonesQueryVariables,
  GetMtoAllMilestonesDocument,
  GetMtoAllMilestonesQuery,
  GetMtoAllMilestonesQueryVariables,
  GetMtoAllSolutionsDocument,
  GetMtoAllSolutionsQuery,
  GetMtoAllSolutionsQueryVariables,
  GetMtoCategoriesDocument,
  GetMtoCategoriesQuery,
  GetMtoCategoriesQueryVariables,
  GetMtoCommonSolutionsDocument,
  GetMtoCommonSolutionsQuery,
  GetMtoCommonSolutionsQueryVariables,
  GetMtoMilestoneDocument,
  GetMtoMilestoneQuery,
  GetMtoMilestoneQueryVariables,
  GetMtoMilestonesDocument,
  GetMtoMilestonesQuery,
  GetMtoMilestonesQueryVariables,
  GetMtoMilestoneSummaryDocument,
  GetMtoMilestoneSummaryQuery,
  GetMtoMilestoneSummaryQueryVariables,
  GetMtoModelPlanTemplatesDocument,
  GetMtoModelPlanTemplatesQuery,
  GetMtoModelPlanTemplatesQueryVariables,
  GetMtoSolutionContactsDocument,
  GetMtoSolutionContactsQuery,
  GetMtoSolutionDocument,
  GetMtoSolutionQuery,
  GetMtoSolutionQueryVariables,
  GetMtoSolutionsAndMilestonesDocument,
  GetMtoSolutionsAndMilestonesQuery,
  GetMtoSolutionsAndMilestonesQueryVariables,
  GetMtoTemplatesDocument,
  GetMtoTemplatesQuery,
  GetMtoTemplatesQueryVariables,
  ModelStatus,
  MtoCommonSolutionCmsComponent,
  MtoCommonSolutionKey,
  MtoCommonSolutionOwnerType,
  MtoCommonSolutionSubject,
  MtoFacilitator,
  MtoMilestoneStatus,
  MtoRiskIndicator,
  MtoSolutionStatus,
  MtoSolutionType,
  MtoStatus,
  MtoTemplateKey,
  PlanTaskKey,
  PlanTaskState,
  PlanTaskStatus
} from 'gql/generated/graphql';

import { MtoTemplateType } from 'contexts/MTOModalContext';

export const modelID = 'ce3405a0-3399-4e3a-88d7-3cfc613d2905';

export type PlanTaskEntry =
  GetCollaborationAreaQuery['modelPlan']['tasks'][number];

const PLAN_TASK_KEYS_ORDER = [
  PlanTaskKey.MODEL_PLAN,
  PlanTaskKey.TWO_PAGER,
  PlanTaskKey.SIX_PAGER,
  PlanTaskKey.DATA_EXCHANGE,
  PlanTaskKey.WAIVER_ASSESSMENT_SURVEY,
  PlanTaskKey.DRAFT_ICIP,
  PlanTaskKey.MTO,
  PlanTaskKey.CR_AND_TDLS,
  PlanTaskKey.IDDOC_QUESTIONNAIRE,
  PlanTaskKey.PREPARE_FOR_CLEARANCE,
  PlanTaskKey.APPROVED_ICIP,
  PlanTaskKey.OA_PRESENTATION
] as const;

const DEFAULT_COMPLETED_DTS_BY_KEY: Record<PlanTaskKey, string> = {
  [PlanTaskKey.MODEL_PLAN]: '2022-01-01T00:00:00Z',
  [PlanTaskKey.MTO]: '2022-01-02T00:00:00Z',
  [PlanTaskKey.CR_AND_TDLS]: '2022-01-02T00:01:00Z',
  [PlanTaskKey.IDDOC_QUESTIONNAIRE]: '2022-01-02T00:02:00Z',
  [PlanTaskKey.DATA_EXCHANGE]: '2022-01-03T00:00:00Z',
  [PlanTaskKey.WAIVER_ASSESSMENT_SURVEY]: '2022-01-04T00:00:00Z',
  [PlanTaskKey.TWO_PAGER]: '2022-01-05T00:00:00Z',
  [PlanTaskKey.BSG_MODEL]: '2022-01-06T00:00:00Z',
  [PlanTaskKey.REVIEW_RREG]: '2022-01-07T00:00:00Z',
  [PlanTaskKey.SIX_PAGER]: '2022-01-08T00:00:00Z',
  [PlanTaskKey.DRAFT_ICIP]: '2022-01-09T00:00:00Z',
  [PlanTaskKey.OA_PRESENTATION]: '2022-01-10T00:00:00Z',
  [PlanTaskKey.PREPARE_FOR_CLEARANCE]: '2022-01-11T00:00:00Z',
  [PlanTaskKey.APPROVED_ICIP]: '2022-01-08T00:00:00Z'
};

// SIX_PAGER and OA_PRESENTATION start UPCOMING in production (see models.PlanTask default seeding)
// and only move to TO_DO once activated, so default them to UPCOMING here too unless overridden.
const KEYS_DEFAULTING_TO_UPCOMING = new Set<PlanTaskKey>([
  PlanTaskKey.SIX_PAGER,
  PlanTaskKey.DRAFT_ICIP,
  PlanTaskKey.OA_PRESENTATION,
  PlanTaskKey.PREPARE_FOR_CLEARANCE,
  PlanTaskKey.APPROVED_ICIP
]);

export function makePlanTasks(
  overrides?: Partial<
    Record<
      PlanTaskKey,
      Partial<Pick<PlanTaskEntry, 'state' | 'status' | 'completedDts'>>
    >
  >
): PlanTaskEntry[] {
  return PLAN_TASK_KEYS_ORDER.map(key => {
    let defaultState = KEYS_DEFAULTING_TO_UPCOMING.has(key)
      ? PlanTaskState.UPCOMING
      : PlanTaskState.TO_DO;
    // Not needed until the model selects Medicare FFS or 4i/ACO-OS
    if (
      key === PlanTaskKey.CR_AND_TDLS ||
      key === PlanTaskKey.IDDOC_QUESTIONNAIRE
    ) {
      defaultState = PlanTaskState.NOT_NEEDED;
    }
    const defaultStatus = PlanTaskStatus.TO_DO;

    const resolvedState =
      overrides?.[key]?.state !== undefined
        ? overrides[key].state
        : defaultState;

    const resolvedStatus =
      overrides?.[key]?.status !== undefined
        ? overrides[key].status
        : defaultStatus;

    return {
      __typename: 'PlanTask' as const,
      id: `${key.toLowerCase()}-task-id`,
      key,
      state: resolvedState,
      status: resolvedStatus,
      documents: [],
      completedDts:
        overrides?.[key]?.completedDts ??
        (resolvedState === PlanTaskState.COMPLETE ||
        resolvedStatus === PlanTaskStatus.COMPLETE
          ? DEFAULT_COMPLETED_DTS_BY_KEY[key]
          : null),
      ...overrides?.[key]
    };
  });
}

export const planTasksAllToDo = makePlanTasks();
export const planTasksWithModelPlanComplete = makePlanTasks({
  [PlanTaskKey.MODEL_PLAN]: {
    state: PlanTaskState.COMPLETE,
    status: PlanTaskStatus.COMPLETE
  }
});
export const planTasksWithModelPlanInProgress = makePlanTasks({
  [PlanTaskKey.MODEL_PLAN]: {
    state: PlanTaskState.IN_PROGRESS,
    status: PlanTaskStatus.TO_DO
  }
});

export const pointsOfContact = [
  {
    __typename: 'PossibleOperationalSolutionContact',
    id: '1267967874323',
    mailboxTitle: '',
    mailboxAddress: '',
    name: 'John Mint',
    email: 'john.mint@oddball.io',
    isTeam: false,
    role: 'Project lead',
    isPrimary: true,
    receiveEmails: true
  }
];

export const mtoMatrixMock: MockedResponse<
  GetModelToOperationsMatrixQuery,
  GetModelToOperationsMatrixQueryVariables
>[] = [
  {
    request: {
      query: GetModelToOperationsMatrixDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            status: MtoStatus.IN_PROGRESS,
            categories: [],
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            milestones: [
              {
                __typename: 'MTOMilestone',
                id: '123',
                mtoCommonMilestoneID: '123456',
                name: 'Milestone 1'
              }
            ],

            commonMilestones: [],
            recentEdit: null
          }
        }
      }
    }
  }
];

export const mtoMatrixMockFull: MockedResponse<
  GetModelToOperationsMatrixQuery,
  GetModelToOperationsMatrixQueryVariables
>[] = [
  {
    request: {
      query: GetModelToOperationsMatrixDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            status: MtoStatus.IN_PROGRESS,
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            categories: [
              {
                __typename: 'MTOCategory',
                id: '00000000-0000-0000-0000-000000000000',
                name: 'Uncategorized',
                isUncategorized: true as boolean,
                subCategories: [
                  {
                    __typename: 'MTOSubcategory',
                    id: '00000000-0000-0000-0000-000000000000',
                    name: 'Uncategorized',
                    isUncategorized: true,
                    milestones: [
                      {
                        __typename: 'MTOMilestone',
                        id: 'ca2f9f0d-1048-463e-a584-8ec0481122f9',
                        name: 'Acquire a learning contractor',
                        mtoCommonMilestoneID: '123456',
                        facilitatedBy: [
                          MtoFacilitator.MODEL_TEAM,
                          MtoFacilitator.MODEL_LEAD,
                          MtoFacilitator.LEARNING_CONTRACTOR,
                          MtoFacilitator.CONTRACTING_OFFICERS_REPRESENTATIVE,
                          MtoFacilitator.LEARNING_AND_DIFFUSION_GROUP
                        ],
                        facilitatedByOther: '',
                        // Removed needBy to match the expected type
                        status: MtoMilestoneStatus.NOT_STARTED,
                        riskIndicator: MtoRiskIndicator.ON_TRACK,
                        addedFromMilestoneLibrary: true,
                        needBy: '2022-05-12T15:01:39.190679Z',
                        isDraft: true,
                        solutions: [
                          {
                            __typename: 'MTOSolution',
                            id: 'a38fc2fa-30ab-45fe-b864-aff03348f56e',
                            name: 'Research, Measurement, Assessment, Design, and Analysis (RMADA)',
                            key: MtoCommonSolutionKey.RMADA as MtoCommonSolutionKey
                          }
                        ]
                      }
                    ]
                  }
                ]
              }
            ],
            milestones: [
              {
                __typename: 'MTOMilestone',
                id: 'ca2f9f0d-1048-463e-a584-8ec0481122f9',
                name: 'Acquire a learning contractor',
                mtoCommonMilestoneID: '123456'
              }
            ],

            commonMilestones: [],
            recentEdit: null
          }
        }
      }
    }
  }
];

export const allMilestoneMock: MockedResponse<
  GetMtoAllMilestonesQuery,
  GetMtoAllMilestonesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoAllMilestonesDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            info: {
              __typename: 'MTOInfo',
              id: '123'
            },
            __typename: 'ModelsToOperationMatrix',
            milestones: [
              {
                __typename: 'MTOMilestone',
                id: '123',
                mtoCommonMilestoneID: '123456',
                name: 'Milestone 1',
                status: MtoMilestoneStatus.NOT_STARTED,
                riskIndicator: MtoRiskIndicator.ON_TRACK,
                solutions: []
              }
            ],
            commonMilestones: []
          }
        }
      }
    }
  }
];

export const commonMilestonesMock: MockedResponse<
  GetMtoMilestonesQuery,
  GetMtoMilestonesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoMilestonesDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            commonMilestones: [
              {
                __typename: 'MTOCommonMilestone',
                id: '123456',
                name: 'Test Milestone',
                isArchived: false,
                isAdded: false,
                suggested: {
                  __typename: 'MilestoneSuggestionReasons',
                  isSuggested: true,
                  count: 0,
                  reasons: []
                },
                categoryName: 'Test Category',
                subCategoryName: 'Test SubCategory',
                facilitatedByRole: [],
                facilitatedByOther: null,
                description: 'Description 1',
                commonSolutions: [
                  {
                    __typename: 'MTOCommonSolution',
                    key: MtoCommonSolutionKey.BCDA
                  }
                ]
              }
            ]
          }
        }
      }
    }
  }
];

export const commonSolutionsMock: MockedResponse<
  GetMtoCommonSolutionsQuery,
  GetMtoCommonSolutionsQueryVariables
>[] = [
  {
    request: {
      query: GetMtoCommonSolutionsDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            commonSolutions: [
              {
                __typename: 'MTOCommonSolution',
                name: 'common solution 1',
                isAdded: false,
                key: MtoCommonSolutionKey.ACO_OS,
                type: MtoSolutionType.CONTRACTOR,
                subjects: [
                  MtoCommonSolutionSubject.APPLICATIONS_AND_PARTICIPANT_INTERACTION_ACO_AND_KIDNEY_MODELS
                ]
              },
              {
                __typename: 'MTOCommonSolution',
                name: 'common solution 2',
                isAdded: false,
                key: MtoCommonSolutionKey.APPS,
                type: MtoSolutionType.CROSS_CUTTING_GROUP,
                subjects: [
                  MtoCommonSolutionSubject.APPLICATIONS_AND_PARTICIPANT_INTERACTION_ACO_AND_KIDNEY_MODELS
                ]
              }
            ]
          }
        }
      }
    }
  }
];

type CommonMilestoneType =
  GetMtoAllCommonMilestonesQuery['mtoCommonMilestones'][0];

export const commonMilestonesMockData: CommonMilestoneType[] = [
  {
    __typename: 'MTOCommonMilestone',
    id: '123456',
    name: 'Test Milestone',
    isArchived: false,
    isAdded: false,
    suggested: {
      __typename: 'MilestoneSuggestionReasons',
      isSuggested: true,
      count: 0,
      reasons: []
    },
    categoryName: 'Test Category',
    subCategoryName: 'Test SubCategory',
    facilitatedByRole: [MtoFacilitator.MODEL_TEAM],
    facilitatedByOther: '',
    description: 'Description 1',
    commonSolutions: [
      {
        __typename: 'MTOCommonSolution',
        key: MtoCommonSolutionKey.BCDA
      }
    ]
  }
];

export const commonMilestonesLibraryMock: MockedResponse<
  GetMtoAllCommonMilestonesQuery,
  GetMtoAllCommonMilestonesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoAllCommonMilestonesDocument
    },
    result: {
      data: {
        __typename: 'Query',
        mtoCommonMilestones: commonMilestonesMockData
      }
    }
  }
];

export const possibleSolutionsMock: MockedResponse<
  GetMtoSolutionContactsQuery,
  GetMtoSolutionContactsQuery
>[] = [
  {
    request: {
      query: GetMtoSolutionContactsDocument
    },
    result: {
      data: {
        __typename: 'Query',
        mtoCommonSolutions: [
          {
            __typename: 'MTOCommonSolution',
            key: MtoCommonSolutionKey.ACO_OS,
            systemOwners: [
              {
                __typename: 'MTOCommonSolutionSystemOwner',
                id: 'UUID',
                ownerType: MtoCommonSolutionOwnerType.SYSTEM_OWNER,
                cmsComponent:
                  MtoCommonSolutionCmsComponent.CENTER_FOR_MEDICARE_CM
              }
            ],
            contractors: [
              {
                __typename: 'MTOCommonSolutionContractor',
                id: 'UUID',
                contractorName: 'Best Contractor',
                contractTitle: 'MIS'
              }
            ],
            contactInformation: {
              __typename: 'MTOCommonSolutionContactInformation',
              pointsOfContact: [
                {
                  __typename: 'MTOCommonSolutionContact',
                  id: '123',
                  name: 'Test Last',
                  email: 'email@email.com',
                  mailboxTitle: 'Mint Team',
                  mailboxAddress: 'mint-team@email.com',
                  isTeam: true,
                  isPrimary: true,
                  role: null,
                  receiveEmails: true,
                  userAccount: {
                    __typename: 'UserAccount',
                    id: '123',
                    username: 'AWER'
                  }
                }
              ]
            }
          }
        ]
      }
    }
  }
];

export const allMTOSolutionsMock: MockedResponse<
  GetMtoAllSolutionsQuery,
  GetMtoAllSolutionsQueryVariables
>[] = [
  {
    request: {
      query: GetMtoAllSolutionsDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            commonSolutions: [
              {
                __typename: 'MTOCommonSolution',
                key: MtoCommonSolutionKey.BCDA,
                name: 'common solution 1'
              },
              {
                __typename: 'MTOCommonSolution',
                key: MtoCommonSolutionKey.BCDA,
                name: 'common solution 2'
              }
            ],
            solutions: [
              {
                __typename: 'MTOSolution',
                id: '1',
                name: 'Solution 1',
                key: MtoCommonSolutionKey.BCDA,
                status: MtoSolutionStatus.COMPLETED,
                riskIndicator: MtoRiskIndicator.AT_RISK
              }
            ]
          }
        }
      }
    }
  }
];

export const milestoneMock = (
  id: string
): MockedResponse<GetMtoMilestoneQuery, GetMtoMilestoneQueryVariables>[] => [
  {
    request: {
      query: GetMtoMilestoneDocument,
      variables: {
        id
      }
    },
    result: {
      data: {
        __typename: 'Query',
        mtoMilestone: {
          __typename: 'MTOMilestone',
          id: '123',
          name: 'Milestone 1',
          mtoCommonMilestoneID: '123456',
          description: 'Description 1',
          responsibleComponent: [],
          facilitatedBy: [],
          facilitatedByOther: '',
          assignedToPlanCollaborator: null,
          assignedTo: null,
          needBy: '2021-08-01',
          status: MtoMilestoneStatus.COMPLETED,
          riskIndicator: MtoRiskIndicator.AT_RISK,
          addedFromMilestoneLibrary: true,
          isDraft: false,
          categories: {
            __typename: 'MTOCategories',
            category: {
              __typename: 'MTOCategory',
              id: '1',
              name: 'Category 1'
            },
            subCategory: {
              __typename: 'MTOSubcategory',
              id: '2',
              name: 'SubCategory 1'
            }
          },
          commonMilestone: {
            __typename: 'MTOCommonMilestone',
            id: '123456',
            description: 'Description 1',
            commonSolutions: [
              {
                __typename: 'MTOCommonSolution',
                key: MtoCommonSolutionKey.BCDA
              }
            ]
          },
          solutions: [
            {
              __typename: 'MTOSolution',
              id: '1',
              name: 'Solution 1',
              key: MtoCommonSolutionKey.BCDA,
              status: MtoSolutionStatus.COMPLETED,
              riskIndicator: MtoRiskIndicator.AT_RISK,
              commonSolution: {
                __typename: 'MTOCommonSolution',
                name: 'common solution 1',
                key: MtoCommonSolutionKey.BCDA,
                isAdded: true
              }
            }
          ],
          notes: []
        }
      }
    }
  }
];

export const allMilestonesMock: MockedResponse<
  GetMtoAllMilestonesQuery,
  GetMtoAllMilestonesQueryVariables
> = {
  request: {
    query: GetMtoAllMilestonesDocument,
    variables: {
      id: modelID
    }
  },
  result: {
    data: {
      __typename: 'Query',
      modelPlan: {
        __typename: 'ModelPlan',
        id: modelID,
        mtoMatrix: {
          __typename: 'ModelsToOperationMatrix',
          info: {
            __typename: 'MTOInfo',
            id: '123'
          },
          commonMilestones: [],
          milestones: [
            {
              __typename: 'MTOMilestone',
              id: '123',
              mtoCommonMilestoneID: '123456',
              name: 'Milestone 1',
              status: MtoMilestoneStatus.COMPLETED,
              riskIndicator: MtoRiskIndicator.AT_RISK,
              solutions: []
            }
          ]
        }
      }
    }
  }
};

export const solutionMock = (
  id: string = '1',
  addedFromSolutionLibrary: boolean = true
): MockedResponse<GetMtoSolutionQuery, GetMtoSolutionQueryVariables> => {
  return {
    request: {
      query: GetMtoSolutionDocument,
      variables: {
        id
      }
    },
    result: {
      data: {
        __typename: 'Query',
        mtoSolution: {
          __typename: 'MTOSolution',
          id,
          name: 'Solution 1',
          key: addedFromSolutionLibrary ? MtoCommonSolutionKey.BCDA : null,
          status: MtoSolutionStatus.COMPLETED,
          riskIndicator: MtoRiskIndicator.AT_RISK,
          addedFromSolutionLibrary,
          facilitatedBy: null,
          facilitatedByOther: '',
          type: MtoSolutionType.IT_SYSTEM,
          neededBy: '2121-08-01',
          pocName: 'Test Name',
          pocEmail: 'jon@oddball.io',
          milestones: [
            {
              __typename: 'MTOMilestone',
              id: '123',
              mtoCommonMilestoneID: '123456',
              name: 'Milestone 1',
              status: MtoMilestoneStatus.COMPLETED,
              riskIndicator: MtoRiskIndicator.AT_RISK,
              commonMilestone: {
                __typename: 'MTOCommonMilestone',
                id: '123456',
                name: 'Common Milestone 1',
                isAdded: true
              }
            }
          ]
        }
      }
    }
  };
};

export const categoryMock: MockedResponse<
  GetMtoCategoriesQuery,
  GetMtoCategoriesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoCategoriesDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          mtoMatrix: {
            info: {
              __typename: 'MTOInfo',
              id: '123'
            },
            __typename: 'ModelsToOperationMatrix',
            categories: [
              {
                __typename: 'MTOCategory',
                id: '123',
                name: 'Category 1',
                subCategories: [
                  {
                    __typename: 'MTOSubcategory',
                    id: '123',
                    name: 'SubCategory 1'
                  }
                ]
              },
              {
                __typename: 'MTOCategory',
                id: '456',
                name: 'Category 2',
                subCategories: [
                  {
                    __typename: 'MTOSubcategory',
                    id: '123',
                    name: 'SubCategory 2'
                  }
                ]
              }
            ]
          }
        }
      }
    }
  }
];

export const suggestedMilestonesMock = [
  {
    request: {
      query: GetMilestoneSuggestedAnswerDocument,
      skip: false,
      variables: {
        id: modelID,
        generalCharacteristics: false,
        participantsAndProviders: false,
        beneficiaries: false,
        opsEvalAndLearning: true,
        payments: false,
        managePartCDEnrollment: false,
        collectPlanBids: false,
        planContractUpdated: false,
        agreementTypes: false,
        recruitmentMethod: false,
        selectionMethod: false,
        communicationMethod: false,
        providerOverlap: false,
        participantsIds: false,
        beneficiaryOverlap: false,
        helpdeskUse: false,
        iddocSupport: false,
        benchmarkForPerformance: false,
        appealPerformance: false,
        appealFeedback: false,
        appealPayments: false,
        appealOther: false,
        evaluationApproaches: true,
        dataNeededForMonitoring: false,
        dataToSendParticicipants: false,
        modelLearningSystems: false,
        developNewQualityMeasures: false,
        payType: false,
        shouldAnyProvidersExcludedFFSSystems: false,
        nonClaimsPayments: false,
        willRecoverPayments: false
      }
    },
    result: {
      data: {
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          opsEvalAndLearning: {
            __typename: 'PlanOpsEvalAndLearning',
            evaluationApproaches: ['CONTROL_INTERVENTION', 'COMPARISON_MATCH']
          }
        }
      }
    }
  }
];

export const solutionAndMilestoneMock: MockedResponse<
  GetMtoSolutionsAndMilestonesQuery,
  GetMtoSolutionsAndMilestonesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoSolutionsAndMilestonesDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            status: MtoStatus.READY_FOR_REVIEW,
            recentEdit: {
              __typename: 'TranslatedAudit',
              id: '1',
              date: '2022-05-12T15:01:39.190679Z'
            },
            solutions: [
              {
                __typename: 'MTOSolution',
                id: '1',
                key: MtoCommonSolutionKey.ACO_OS,
                name: 'Solution 1',
                riskIndicator: MtoRiskIndicator.AT_RISK,
                type: MtoSolutionType.IT_SYSTEM,
                status: MtoSolutionStatus.IN_PROGRESS,
                addedFromSolutionLibrary: true,
                facilitatedBy: [],
                facilitatedByOther: '',
                neededBy: '',
                milestones: [
                  {
                    __typename: 'MTOMilestone',
                    id: '1',
                    name: 'Milestone 1'
                  }
                ]
              }
            ],
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            milestonesWithNoLinkedSolutions: [
              {
                __typename: 'MTOMilestone',
                id: '1',
                name: 'Milestone 1'
              }
            ]
          }
        }
      }
    }
  }
];

export const mtoModelPlanTemplateMockData: MtoTemplateType[] = [
  {
    __typename: 'MTOTemplate',
    id: '1',
    name: 'Standard categories',
    description: 'These are the standard categories for MTOs.',
    key: MtoTemplateKey.STANDARD_CATEGORIES,
    categoryCount: 24,
    milestoneCount: 0,
    solutionCount: 0,
    primaryCategoryCount: 9,
    isAdded: false,
    solutions: [
      {
        __typename: 'MTOTemplateSolution',
        id: '1',
        name: 'Solution 1',
        templateID: '1',
        milestones: [
          {
            __typename: 'MTOTemplateMilestone',
            id: '1',
            name: 'Milestone 1'
          }
        ]
      }
    ],
    categories: [
      {
        __typename: 'MTOTemplateCategory',
        id: '12',
        name: 'Category 1',
        templateID: '1',
        order: 1,
        subCategories: [
          {
            __typename: 'MTOTemplateSubCategory',
            id: '123',
            name: 'SubCategory 1',
            templateID: '1',
            order: 1,
            milestones: [
              {
                __typename: 'MTOTemplateMilestone',
                id: '1234',
                templateID: '1',
                name: 'Milestone 1',
                solutions: [
                  {
                    __typename: 'MTOTemplateSolution',
                    id: '12345',
                    templateID: '1',
                    name: 'Solution 1'
                  }
                ]
              }
            ]
          }
        ]
      }
    ]
  },
  {
    __typename: 'MTOTemplate',
    id: '2',
    name: 'ACO and kidney models',
    description: 'These are the ACO and Kidney models for MTOs.',
    key: MtoTemplateKey.ACO_AND_KIDNEY_MODELS,
    categoryCount: 13,
    milestoneCount: 12,
    solutionCount: 10,
    primaryCategoryCount: 4,
    isAdded: true,
    categories: [],
    solutions: []
  },
  {
    __typename: 'MTOTemplate',
    id: '3',
    name: 'Episode primary care and non-ACO models',
    description:
      'These are the Episode Primary Care and Non-ACO models for MTOs.',
    key: MtoTemplateKey.EPISODE_PRIMARY_CARE_AND_NON_ACO_MODELS,
    categoryCount: 13,
    milestoneCount: 13,
    solutionCount: 11,
    primaryCategoryCount: 4,
    isAdded: true,
    categories: [],
    solutions: []
  },
  {
    __typename: 'MTOTemplate',
    id: '4',
    name: 'Medicare advantage and drug models',
    description: 'These are the Medicare Advantage and Drug models for MTOs.',
    key: MtoTemplateKey.MEDICARE_ADVANTAGE_AND_DRUG_MODELS,
    categoryCount: 3,
    milestoneCount: 3,
    solutionCount: 0,
    primaryCategoryCount: 1,
    isAdded: true,
    categories: [],
    solutions: []
  },
  {
    __typename: 'MTOTemplate',
    id: '5',
    name: 'State and local models',
    description: 'These are the State and Local models for MTOs.',
    key: MtoTemplateKey.STATE_AND_LOCAL_MODELS,
    categoryCount: 14,
    milestoneCount: 0,
    solutionCount: 0,
    primaryCategoryCount: 0,
    isAdded: true,
    categories: [],
    solutions: []
  }
];

export const mtoModelPlanTemplateMock: MockedResponse<
  GetMtoModelPlanTemplatesQuery,
  GetMtoModelPlanTemplatesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoModelPlanTemplatesDocument,
      variables: {
        id: modelID
      }
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlan: {
          __typename: 'ModelPlan',
          id: modelID,
          mtoMatrix: {
            __typename: 'ModelsToOperationMatrix',
            info: {
              __typename: 'MTOInfo',
              id: 'info-id-123'
            },
            templates: mtoModelPlanTemplateMockData
          }
        }
      }
    }
  }
];

export const mtoTemplateMock: MockedResponse<
  GetMtoTemplatesQuery,
  GetMtoTemplatesQueryVariables
>[] = [
  {
    request: {
      query: GetMtoTemplatesDocument,
      variables: {
        keys: [
          MtoTemplateKey.STANDARD_CATEGORIES,
          MtoTemplateKey.ACO_AND_KIDNEY_MODELS,
          MtoTemplateKey.EPISODE_PRIMARY_CARE_AND_NON_ACO_MODELS
        ]
      }
    },
    result: {
      data: {
        __typename: 'Query',
        mtoTemplates: mtoModelPlanTemplateMockData.slice(0, 3)
      }
    }
  }
];

export const mtoMilestoneSummaryMock: MockedResponse<
  GetMtoMilestoneSummaryQuery,
  GetMtoMilestoneSummaryQueryVariables
>[] = [
  {
    request: {
      query: GetMtoMilestoneSummaryDocument
    },
    result: {
      data: {
        __typename: 'Query',
        modelPlanCollection: [
          {
            __typename: 'ModelPlan',
            id: '123',
            modelName: 'Test Model 1',
            status: ModelStatus.PLAN_DRAFT,
            isCollaborator: true,
            isFavorite: true,
            mtoMatrix: {
              __typename: 'ModelsToOperationMatrix',
              info: {
                __typename: 'MTOInfo',
                id: '123'
              },
              milestones: [
                {
                  __typename: 'MTOMilestone',
                  id: '123',
                  mtoCommonMilestoneID: '123456',
                  name: 'Test Milestone 1',
                  description: 'Test Milestone 1 description',
                  needBy: '2022-05-12T15:01:39.190679Z',
                  responsibleComponent: [],
                  facilitatedBy: [MtoFacilitator.MODEL_TEAM],
                  facilitatedByOther: 'Test Facilitated By Other',
                  assignedToPlanCollaborator: {
                    __typename: 'PlanCollaborator',
                    id: 'collab-123',
                    userAccount: {
                      __typename: 'UserAccount',
                      id: 'user-123',
                      commonName: 'John Doe',
                      email: 'john.doe@example.com'
                    }
                  },
                  status: MtoMilestoneStatus.NOT_STARTED,
                  riskIndicator: MtoRiskIndicator.ON_TRACK,
                  notes: []
                }
              ]
            }
          },
          {
            __typename: 'ModelPlan',
            id: '456',
            modelName: 'Test Model 2',
            status: ModelStatus.PLAN_DRAFT,
            isCollaborator: true,
            isFavorite: true,
            mtoMatrix: {
              __typename: 'ModelsToOperationMatrix',
              info: {
                __typename: 'MTOInfo',
                id: '456'
              },
              milestones: [
                {
                  __typename: 'MTOMilestone',
                  id: '456',
                  mtoCommonMilestoneID: '123456',
                  name: 'Test Milestone 2',
                  description: 'Test Milestone 2 description',
                  needBy: '2022-05-12T15:01:39.190679Z',
                  responsibleComponent: [],
                  facilitatedBy: [MtoFacilitator.MODEL_TEAM],
                  facilitatedByOther: 'Test Facilitated By Other',
                  assignedToPlanCollaborator: null,
                  status: MtoMilestoneStatus.NOT_STARTED,
                  riskIndicator: MtoRiskIndicator.ON_TRACK,
                  notes: []
                }
              ]
            }
          }
        ]
      }
    }
  }
];

const allMocks = [
  ...suggestedMilestonesMock,
  ...commonMilestonesMock,
  ...milestoneMock(modelID),
  ...categoryMock,
  ...solutionAndMilestoneMock
];

export default allMocks;
