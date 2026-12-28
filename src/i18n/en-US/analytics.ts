import { ReportsType } from 'features/ReportsAndAnalytics/ReportsAndAnalyticsHome';

export const reports: Record<
  ReportsType,
  { heading: string; description: string; formatExcel: string }
> = {
  mtoMilestoneSummary: {
    heading: 'MTO milestone summary',
    description:
      'This report downloads an excel file of all model-to-operations matrix (MTO) milestones, separated by model. It contains a subset of data about each milestone.',
    formatExcel: 'Format: Excel'
  },
  allModels: {
    heading: 'All models',
    description:
      'This report downloads a csv of information about all models in MINT including Model Plan details and more.',
    formatExcel: 'Format: CSV'
  },
  basicModelInfo: {
    heading: 'Basic model information',
    description:
      'This report downloads a csv of basic model details, including: model name, Model Lead, CMMI group, and start and end dates.',
    formatExcel: 'Format: CSV'
  },
  ctat: {
    heading: 'Contract assistance requests',
    description:
      'This report downloads a csv of all tickets submitted to the Contract Technical Assistance Team (CTAT).',
    formatExcel: 'Format: CSV'
  },
  groupFilteredView: {
    heading: 'Group filtered view',
    description:
      'Download information about models, filtered to one of the available group filtered views.',
    formatExcel: 'Format: CSV'
  }
};

// Column header translations for Excel export
export const columnHeaderTranslations: Record<string, string> = {
  __typename: 'Report name',
  modelName: 'Model name',
  numberOfChanges: 'Number of changes',
  numberOfRecordChanges: 'Number of record changes',
  modelPlanID: 'Model plan ID',
  status: 'Status',
  numberOfModels: 'Number of models',
  numberOfFollowers: 'Number of followers',
  totalNumberOfModels: 'Total number of models',
  tableName: 'Section',
  section: 'Section',
  monthYear: 'Date'
};

export const typenameTranslations: Record<string, string> = {
  ModelChangesAnalytics: 'Changes per model',
  ModelChangesBySectionAnalytics: 'Changes per model by section',
  ModelChangesOtherDataAnalytics: 'Changes per model other data',
  ModelsByStatusAnalytics: 'Models by status',
  ModelFollowersAnalytics: 'Number of followers per model',
  ModelCountAnalytics: 'Total number of models',
  ModelCountAnalyticsOverTime: 'Number of models over time'
};

const analytics = {
  heading: 'Reports and analytics',
  description:
    'Download reports containing a variety of information about models in MINT or view the latest analytics about content in MINT.',
  contactMINTTeam:
    '<email>Contact the MINT Team</email> if you have any questions about the available reports.',
  downloadableReports: 'Downloadable reports',
  downloadableReportsDescription:
    'Download reports of the latest model information in MINT. Each report will be downloaded in a specific format and will include a subset of model information available in MINT.',
  reports,
  formatExcel: 'Format: Excel',
  formatCSV: 'Format: CSV',
  download: 'Download',
  loading: 'Loading',
  adminOnly: 'Admin only',
  downloadAll: 'Download all',
  downloadSection: 'Download section',
  configureDownload: {
    heading: 'Configure download list',
    description:
      'Select the model statuses or groups of models you would like to include in this download. MINT will include all models from the selected groups in your excel download.',
    basicFilterOptions: {
      status: { label: 'Model status' },
      other: {
        label: 'Other categories',
        options: {
          MY_MODELS: 'My models',
          MODELS_I_FOLLOW: 'Models I follow',
          AT_RISK_MILESTONES: 'Models with at risk milestones'
        }
      }
    },
    otherFilterOptions: {
      filteredView: {
        label: 'Select filtered view'
      },
      neededByDateRange: {
        label: 'Milestones needed within',
        options: {
          ALL_TIME: 'all time',
          NEXT_30_DAYS: 'Next 30 days',
          NEXT_60_DAYS: 'Next 60 days',
          NEXT_90_DAYS: 'Next 90 days'
        }
      }
    },
    selectOptionDefault: '- Select - '
  },
  selectDateRange: 'Select date range',
  dateRange: {
    heading: 'Configure report download',
    description:
      'Select the date range of CTAT tickets you would like to include in this download. MINT will include all tickets within the selected date range as a part of your download.',
    subHeading: 'Ticket submission date range'
  },
  dashboardsAndData: 'Dashboards and data visualizations',
  dashBoardsAndDataDescription:
    'View and download charts, graphs, and dashboards related to a variety of aspects of MINT capabilities and model data.',
  goToDashboard: 'Go to dashboard',
  mintAnalytics: 'MINT analytics',
  mintAnalyticsDescription: 'Charts and graphs of current statistics for MINT.',
  backToReportsAndAnalytics: 'Back to reports and analytics',
  mtoCategorySummary: 'MTO category summary',
  changesPerModel: 'Changes per model',
  changesPerModelBySection: 'Changes per model by section',
  changesPerModelOtherData: 'Changes per model other data',
  modelsByStatus: 'Models by status',
  numberOfFollowersPerModel: 'Number of followers per model',
  totalNumberOfModels: 'Total number of models',
  numberOfModelsOverTime: 'Number of models over time',
  numberOfChanges: 'Number of changes',
  numberOfModels: 'Number of models',
  numberOfFollowers: 'Number of followers',
  downloadAnalytics: 'Download analytics summary as XLSX',
  noAnalyticsData: 'No analytics data found',
  report: 'Report',
  downloadExcel: 'Download data (excel)',
  downloadPDF: 'Download chart (PDF)',
  downloadMultipleChartsPDF: 'Download all charts (PDF)',
  columnHeaderTranslations,
  errorGeneratingMultiChartPDF: 'Error generating multi-chart PDF',
  errorGeneratingPDF: 'Error generating PDF',
  appendTableToChart: 'Append table to chart export',
  ctatDashBoard: 'CTAT dashboard',
  ctatDashBoardDescription:
    'Analysis of the Contract Technical Assistance Team (CTAT) experience in MINT, including metrics related to statistics such as volume and throughput.'
};

export default analytics;
