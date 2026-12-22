import {
  PlanTaskKey,
  PlanTaskState,
  PlanTaskStatus
} from 'gql/generated/graphql';

const tasks = {
  breadcrumb: 'Tasks',
  heading: 'Current tasks',
  status: {
    [PlanTaskStatus.TO_DO]: 'To do',
    [PlanTaskStatus.COMPLETE]: 'Complete'
  },
  seeAll: 'See all ({{count}})',
  seeAllTasks: 'See all tasks',
  tabs: {
    current: 'Current tasks ({{count}})',
    upcoming: 'Upcoming tasks ({{count}})',
    completed: 'Completed tasks ({{count}})',
    ariaLabel: 'Switch between current, upcoming, and completed tasks'
  },
  emptyState: {
    current: {
      heading: 'Nothing to do here!',
      copy: "You've completed all of the current tasks.",
      viewCompletedTasks: ' <link1>Click here</link1> to view completed tasks.'
    },
    upcoming: {
      heading: 'Nothing to do here!',
      copy: 'You’ve completed all of the upcoming tasks.'
    },
    completed: {
      heading: 'There are no completed tasks yet.',
      copy: 'Once you complete a task, it will appear here.'
    }
  },
  markComplete: 'Mark this task complete',
  markTodo: 'Mark this task to do',
  // Defaults used by TaskCard for the mark complete / mark to-do toasts.
  // A new task does NOT need its own `success` or `error` copy: as long as each state has a
  // `heading`, the toast reads "<heading> is now complete/to-do." Only add `success`/`error` to a
  // task state when the toast text should differ from its heading.
  markCompleteSuccess: '<bold>{{heading}}</bold> is now complete.',
  markTodoSuccess: '<bold>{{heading}}</bold> is now to-do.',
  markCompleteError:
    'We encountered an error moving your task to complete. Please try again. If the problem persists, try again later.',
  markTodoError:
    'We encountered an error marking your task to-do. Please try again. If the problem persists, try again later.',
  [PlanTaskKey.MODEL_PLAN]: {
    copy: 'The Model Plan will help components across CMS evaluate your model’s operational requirements and IT needs. It contains questions about payments, providers, general characteristics, and more. The Model Plan is flexible, so you may leave questions blank, add new information, and change information as you iterate on your model or learn of new dependencies.',
    primaryPath: '/models/{{modelID}}/collaboration-area/model-plan',
    secondaryPath: '/help-and-knowledge/sample-model-plan',
    secondaryAction: 'View sample Model Plan',
    [PlanTaskState.TO_DO]: {
      heading: 'Start your Model Plan',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Iterate on your Model Plan',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Iterate on your Model Plan',
      primaryAction: 'Go to Model Plan'
    }
  },
  [PlanTaskKey.TWO_PAGER]: {
    copy: 'If you haven’t already begun, now is time to start drafting your 2-page concept paper. View the help article to understand what to include in your concept paper, access example 2-pagers, discover what other considerations to make at this stage of the model design process, and what to expect for your review meeting with CMMI FO. After your 2-pager is approved by FO, upload your 2-pager to MINT and notify the cross-cutting teams by sending an email to <email>CMMINewModelDesign@cms.hhs.gov</email> and attaching a copy of your 2-pager or a link to the document in MINT.',
    email: 'CMMINewModelDesign@cms.hhs.gov',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/documents/add-document?planTaskID={{planTaskID}}',
    secondaryPath:
      '/help-and-knowledge/about-2-page-concept-papers-and-review-meetings',
    secondaryAction: 'View help article',
    [PlanTaskState.TO_DO]: {
      heading:
        'Prepare for your 2-page review meeting with CMMI Front Office (FO)',
      primaryAction: 'Upload 2-pager',
      success:
        '<bold>Prepare for your 2-page review meeting with CMMI Front Office</bold> is now complete.'
    },
    [PlanTaskState.COMPLETE]: {
      heading:
        'Prepare for your 2-page review meeting with CMMI Front Office (FO)',
      primaryAction: 'Upload 2-pager',
      success:
        '<bold>Prepare for your 2-page review meeting with CMMI Front Office</bold> is now to-do.'
    }
  },
  [PlanTaskKey.BSG_MODEL]: {
    copy: 'The Business Services Group (BSG) model kick off meeting occurs while the model team develops the ICIP before clearance. After you’ve added your model to MINT, someone from the MINT Team (formerly the Model Intake Team) within BSG will contact you to schedule the meeting. BSG works with models to assign an IT Lead, help teams identify the initial operational requirements for new models, complete IT and implementation cost estimates to support ICIP development, and plan sessions with IT and operational teams.',
    primaryPath: 'MINTTeam@cms.hhs.gov',
    secondaryPath:
      'https://cmsgovonline.sharepoint.com/sites/cms-sharepoint-CMMI-Home/SitePages/CMMI-Process-Manuals.aspx',
    secondaryAction: 'View CMMI planning resources on SharePoint',
    [PlanTaskState.UPCOMING]: {
      heading: 'BSG model kick off meeting',
      primaryAction: 'Email the MINT Team'
    },
    [PlanTaskState.TO_DO]: {
      heading: 'BSG model kick off meeting',
      primaryAction: 'Email the MINT Team'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'BSG model kick off meeting',
      primaryAction: 'Email the MINT Team'
    }
  },
  [PlanTaskKey.REVIEW_RREG]: {
    copy: 'Though you have likely already been working with a Research and Rapid Cycle Evaluation Group (RREG) team member, your team will need to have a more formal review process with RREG and group leadership to discuss your evaluation strategy and obtain sign-off before submitting your 6-pager to the CMMI Front Office (FO). Be prepared to discuss how your model demonstrates clear model logic, your model’s measurable outcomes and evaluation strategy, model evaluation cost estimates, and how you will achieve a well-defined model population, among other topics related to your model’s evaluation.',
    primaryPath: 'RREG_FO@cms.hhs.gov',
    secondaryPath:
      'https://cmsgovonline.sharepoint.com/sites/cms-sharepoint-CMMI-Home/SitePages/CMMI-Process-Manuals.aspx',
    secondaryAction: 'View CMMI planning resources on SharePoint',
    [PlanTaskState.UPCOMING]: {
      heading: 'Review your model with RREG',
      primaryAction: 'Email RREG'
    },
    [PlanTaskState.TO_DO]: {
      heading: 'Review your model with RREG',
      primaryAction: 'Email RREG'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Review your model with RREG',
      primaryAction: 'Email RREG'
    }
  },
  [PlanTaskKey.SIX_PAGER]: {
    copy: 'After completing your 2-page concept review meeting and receiving a green light from CMMI FO, it’s time to start your 6-pager concept paper. View the help article to understand what to include in your concept paper, access example 6-pagers, discover what other considerations to make for additional resources, and what to expect for your review meeting with CMMI FO. Please remember that 6-pager submission to FO requires sign off from QV/RREG/LDG leadership prior to submission. Team leads can utilize the email group <email>CMMINewModelDesign@cms.hhs.gov</email> to ensure all cross-cutting teams are engaged early in the process. When you finish your 6-pager, please upload it to MINT.',
    email: 'CMMINewModelDesign@cms.hhs.gov',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/documents/add-document?planTaskID={{planTaskID}}',
    secondaryPath:
      '/help-and-knowledge/about-6-page-concept-papers-and-review-meetings',
    secondaryAction: 'View help article',
    [PlanTaskState.UPCOMING]: {
      heading:
        'Prepare for your 6-page review meeting with CMMI Front Office (FO)',
      primaryAction: 'Upload 6-pager',
      success:
        '<bold>Prepare for your 6-page review meeting with CMMI Front Office</bold> is now complete.'
    },
    [PlanTaskState.TO_DO]: {
      heading:
        'Prepare for your 6-page review meeting with CMMI Front Office (FO)',
      primaryAction: 'Upload 6-pager',
      success:
        '<bold>Prepare for your 6-page review meeting with CMMI Front Office</bold> is now complete.'
    },
    [PlanTaskState.COMPLETE]: {
      heading:
        'Prepare for your 6-page review meeting with CMMI Front Office (FO)',
      primaryAction: 'Upload 6-pager',
      success:
        '<bold>Prepare for your 6-page review meeting with CMMI Front Office</bold> is now to-do.'
    }
  },
  [PlanTaskKey.DRAFT_ICIP]: {
    copy: 'After your 6-pager has been approved, it’s time to start your Innovation Center Investment Proposal (ICIP) to iron out all the details. Your ICIP will include the purpose of the model, its alignment with CMMI strategy, participation, quality strategy, payment methodology, financial impact, and more. ICIPs should be at most 50 pages, with an appendix of at most 20 pages. As you iterate, please add your updated drafts.',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/documents/add-document?planTaskID={{planTaskID}}',
    secondaryPath:
      'https://cmsgovonline.sharepoint.com/sites/CMS-SharePoint-CMMI-Classic/ICIPs/ICIPTemplate/Forms/AllItems.aspx',
    secondaryAction: 'View ICIP template on SharePoint',
    [PlanTaskState.UPCOMING]: {
      heading: 'Start your ICIP',
      primaryAction: 'Upload draft ICIP'
    },
    [PlanTaskState.TO_DO]: {
      heading: 'Start your ICIP',
      primaryAction: 'Upload draft ICIP'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Start your ICIP',
      primaryAction: 'Upload draft ICIP'
    }
  },
  [PlanTaskKey.DATA_EXCHANGE]: {
    copy: 'Work with your IT Lead to determine how your model will exchange data so that CMMI and BSG can help with new policy or technology opportunities. Some models may have more complex needs or could be avenues to explore broader HHS policy initiatives around data exchange, so detailed completion of the data exchange approach will also help the MINT Team understand how best to help you.',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/additional-questionnaires/data-exchange-approach/about-completing-data-exchange',
    secondaryPath: '/help-and-knowledge/evaluating-data-exchange-approach',
    secondaryAction: 'View help article',
    [PlanTaskState.TO_DO]: {
      heading: 'Start your data exchange approach',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Finalize your data exchange approach',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Finalize your data exchange approach',
      primaryAction: 'Go to approach'
    }
  },
  [PlanTaskKey.WAIVER_ASSESSMENT_SURVEY]: {
    copy: 'CMMI Leadership assumes that new models will use program and payment waivers unless justified otherwise. This mandatory survey helps determine which models will use which waivers, which specific waivers are most appropriate for each model, ensures proper justification for waiver selections, and identifies instances where standard CMS authorities may be insufficient without additional waiver flexibility. ',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/additional-questionnaires/waiver-assessment-survey/about',
    secondaryPath: '/help-and-knowledge/waiver-library',
    secondaryAction: 'View waiver library',
    [PlanTaskState.TO_DO]: {
      heading: 'Complete your waiver assessment survey',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Complete your waiver assessment survey',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Complete your waiver assessment survey',
      primaryAction: 'Go to survey'
    }
  },
  [PlanTaskKey.OA_PRESENTATION]: {
    copy: 'Sometime after your 6-pager review meeting and the completion of your ICIP, when your model is seeking approval to go into clearance, your team should meet with OA to discuss the model concept and to get verbal approval to enter materials into clearance. Prior to the meeting, your team should put together a presentation detailing the most important points about your model.',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/documents/add-document?planTaskID={{planTaskID}}',
    [PlanTaskState.UPCOMING]: {
      heading:
        'Prepare for your presentation to the Office of the Administrator (OA)',
      primaryAction: 'Upload OA presentation'
    },
    [PlanTaskState.TO_DO]: {
      heading:
        'Prepare for your presentation to the Office of the Administrator (OA)',
      primaryAction: 'Upload OA presentation'
    },
    [PlanTaskState.COMPLETE]: {
      heading:
        'Prepare for your presentation to the Office of the Administrator (OA)',
      primaryAction: 'Upload OA presentation'
    }
  },
  [PlanTaskKey.MTO]: {
    copy: 'Work with your IT Lead to document model milestones or functions required for your model and choose the solutions and IT systems your model will utilize. Track your progress towards implementation, browse milestone and solution libraries, see points of contact for available solutions, and monitor deadlines. Keeping this information up-to-date will also help the MINT Team understand how best to help you.',
    primaryPath: '/models/{{modelID}}/collaboration-area/model-to-operations',
    secondaryPath: '/help-and-knowledge/creating-mto-matrix',
    secondaryAction: 'View help article',
    [PlanTaskState.TO_DO]: {
      heading: 'Start your model-to-operations matrix (MTO)',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Keep your model-to-operations matrix (MTO) up-to-date',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Keep your model-to-operations matrix (MTO) up-to-date',
      primaryAction: 'Go to MTO'
    }
  },
  [PlanTaskKey.CR_AND_TDLS]: {
    copy: 'If your model changes the Original Medicare payment systems, you will initiate those changes via Change Requests (CRs) and Technical Direction Letters (TDLs) submitted in ECHIMP. When you are asked about your model or demonstration in ECHIMP, select your model from the dropdown, and MINT will automatically pull CR and TDL numbers from ECHIMP. This enables MINT and ECHIMP users to easily share information and navigate between systems.',
    secondaryPath: '/models/{{modelID}}/collaboration-area/cr-and-tdl',
    secondaryAction: 'View added CRs or TDLs in MINT',
    crsLabel: 'CRs:',
    tdlsLabel: 'TDLs:',
    noneAdded: 'None added',
    [PlanTaskState.TO_DO]: {
      heading: 'Add your Original Medicare CRs and TDLs',
      primaryAction: 'Add CRs or TDLs in ECHIMP'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Add your Original Medicare CRs and TDLs',
      primaryAction: 'Add CRs or TDLs in ECHIMP'
    }
  },
  [PlanTaskKey.IDDOC_QUESTIONNAIRE]: {
    copy: 'Your responses in your Model Plan and/or model-to-operations (MTO) matrix indicate that you plan to use either the 4innovation (4i) or Accountable Care Organization - Operational System (ACO-OS) system. In order to better support your onboarding to 4i or ACO-OS, your team will need to fill out a questionnaire of additional, more-detailed information about how you plan to implement and operationalize your model.',
    primaryPath:
      '/models/{{modelID}}/collaboration-area/additional-questionnaires/iddoc-questionnaire/operations',
    secondaryPath: '/models/{{modelID}}/collaboration-area/model-to-operations',
    secondaryAction: 'Go to MTO',
    [PlanTaskState.TO_DO]: {
      heading: 'Start your questionnaire for 4i or ACO-OS',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Finalize your questionnaire for 4i or ACO-OS',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Finalize your questionnaire for 4i or ACO-OS',
      primaryAction: 'Go to questionnaire'
    }
  },
  [PlanTaskKey.PREPARE_FOR_CLEARANCE]: {
    copy: 'Once you have iterated on your Model Plan, review each section and confirm your answers are ready for clearance and match the information included in your ICIP. As a part of this step you should also add any refined cost estimates and check your uploaded documents.',
    primaryPath: '/models/{{modelID}}/collaboration-area/prepare-for-clearance',
    secondaryPath:
      'https://share.cms.gov/center/CMMI/Clearances/SitePages/Home.aspx',
    secondaryAction: 'View clearance info on SharePoint',
    upcomingAlert:
      'This step will become available 20 days prior to beginning internal clearance.',
    [PlanTaskState.UPCOMING]: {
      heading: 'Prepare for clearance'
    },
    [PlanTaskState.TO_DO]: {
      heading: 'Prepare for clearance',
      primaryAction: 'Start'
    },
    [PlanTaskState.IN_PROGRESS]: {
      heading: 'Prepare for clearance',
      primaryAction: 'Continue'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Prepare for clearance',
      primaryAction: 'Continue'
    }
  },
  [PlanTaskKey.APPROVED_ICIP]: {
    copy: "After clearing your model, please add your approved ICIP. When adding your full ICIP with cost estimate details, we suggest uploading it first to the ICIP repository on SharePoint and then adding a link to that SharePoint file within MINT. You can add a link in your model's document section by toggling to 'link to a document' on the add a document screen. This will ensure that the ICIP is stored in one place and that the right people can see it (those with access to the ICIP repository). You may also choose to use MINT to upload a version with cost information removed, so that MINT users can access the rest of the ICIP. If any changes are made during clearance, ensure your Model Plan and any associated documents including your uploaded and linked ICIPs reflect these changes.",
    primaryPath:
      '/models/{{modelID}}/collaboration-area/documents/add-document?planTaskID={{planTaskID}}',
    secondaryPath:
      'https://cmsgovonline.sharepoint.com/sites/CMS-SharePoint-CMMI-Classic/ICIPs/SitePages/Home.aspx',
    secondaryAction: 'Upload to ICIP repository on SharePoint',
    [PlanTaskState.UPCOMING]: {
      heading: 'Add approved ICIP',
      primaryAction: 'Add ICIP'
    },
    [PlanTaskState.TO_DO]: {
      heading: 'Add approved ICIP',
      primaryAction: 'Add ICIP'
    },
    [PlanTaskState.COMPLETE]: {
      heading: 'Add approved ICIP',
      primaryAction: 'Add ICIP'
    }
  }
};

export default tasks;
