import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetActiveWaivers($surveyQuestionField: String!) {
    commonWaiversBySurveyQuestionField(
      surveyQuestionField: $surveyQuestionField
    ) {
      id
      name
      surveyQuestionField
    }
  }
`);
