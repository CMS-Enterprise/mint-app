package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/userhelpers"

	"github.com/99designs/gqlgen/graphql"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/graph/resolvers"
	"github.com/cms-enterprise/mint-app/pkg/models"
)

// createModelPlan is a wrapper for resolvers.ModelPlanCreate
// It will panic if an error occurs, rather than bubbling the error up
func (s *Seeder) createModelPlan(
	modelName string,
	euaID string,
	id *uuid.UUID,
) *models.ModelPlan {

	princ := s.getTestPrincipalByUsername(euaID)
	plan, err := resolvers.ModelPlanCreate(
		s.Config.Context,
		s.Config.Logger,
		nil,
		email.AddressBook{},
		modelName,
		id,
		s.Config.Store,
		princ,
		userhelpers.GetUserInfoAccountInfoWrapperFunc(s.Config.OktaClient.FetchUserInfo),
	)
	if err != nil {
		panic(err)
	}
	return plan
}

// updateModelPlan is a wrapper for resolvers.ModelPlanUpdate
// It will panic if an error occurs, rather than bubbling the error up
// It will always update the model plan with the principal value of the Model Plan's "createdBy"
func (s *Seeder) updateModelPlan(mp *models.ModelPlan, changes map[string]interface{}) *models.ModelPlan {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)
	updated, err := resolvers.ModelPlanUpdate(s.Config.Context, s.Config.Logger, mp.ID, changes, princ, s.Config.Store, nil, email.AddressBook{})
	if err != nil {
		panic(err)
	}
	return updated
}

// updatePlanTimeline is a wrapper for resolvers.PlanTimelineGetByModelPlanID and resolvers.UpdatePlanTimeline
// It will panic if an error occurs, rather than bubbling the error up
// It will always update the Plan Timeline object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) updatePlanTimeline(
	ctx context.Context,
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	mp *models.ModelPlan,
	changes map[string]interface{},
) *models.PlanTimeline {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	timeline, err := resolvers.PlanTimelineGetByModelPlanIDLOADER(s.Config.Context, mp.ID)
	if err != nil {
		panic(err)
	}

	updated, err := resolvers.UpdatePlanTimeline(
		ctx,
		s.Config.Logger,
		timeline.ID,
		changes,
		princ,
		s.Config.Store,
		emailService,
		addressBook,
	)
	if err != nil {
		panic(err)
	}
	return updated
}

// createCustomTimelineDate is a wrapper for resolvers.CustomTimelineDateCreate
// It will panic if an error occurs, rather than bubbling the error up
// It will always add the custom timeline date with the principal value of the Model Plan's "createdBy"
func (s *Seeder) createCustomTimelineDate(
	mp *models.ModelPlan,
	input *model.CustomTimelineDateCreateInput,
) *models.CustomTimelineDate {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	customTimelineDate, err := resolvers.CustomTimelineDateCreate(
		s.Config.Context,
		s.Config.Logger,
		input,
		princ,
		s.Config.Store,
		s.Config.EmailService,
		s.Config.AddressBook,
	)
	if err != nil {
		panic(err)
	}
	return customTimelineDate
}

// updatePlanBasics is a wrapper for resolvers.PlanBasicsGetByModelPlanID and resolvers.UpdatePlanBasics
// It will panic if an error occurs, rather than bubbling the error up
// It will always update the Plan Basics object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) updatePlanBasics(
	ctx context.Context,
	mp *models.ModelPlan,
	changes map[string]interface{},
) *models.PlanBasics {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	basics, err := resolvers.PlanBasicsGetByModelPlanIDLOADER(s.Config.Context, mp.ID)
	if err != nil {
		panic(err)
	}

	updated, err := resolvers.UpdatePlanBasics(
		ctx,
		s.Config.Logger,
		basics.ID,
		changes,
		princ,
		s.Config.Store,
	)
	if err != nil {
		panic(err)
	}
	return updated
}

// updatePlanGeneralCharacteristics is a wrapper for the general characteristics get and update resolvers.
// It will panic if an error occurs, rather than bubbling the error up.
func (s *Seeder) updatePlanGeneralCharacteristics(mp *models.ModelPlan, changes map[string]interface{}) *models.PlanGeneralCharacteristics {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	generalCharacteristics, err := resolvers.PlanGeneralCharacteristicsGetByModelPlanIDLOADER(s.Config.Context, mp.ID)
	if err != nil {
		panic(err)
	}

	updated, err := resolvers.UpdatePlanGeneralCharacteristics(
		s.Config.Logger,
		generalCharacteristics.ID,
		changes,
		princ,
		s.Config.Store,
	)
	if err != nil {
		panic(err)
	}
	return updated
}

// updateDataExchangeApproach is a wrapper for resolvers.UpdatePlanDataExchangeApproach
// It will panic if an error occurs, rather than bubbling the error up
// It will always update the Data Exchange object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) updatePlanDataExchangeApproach(
	ctx context.Context,
	mp *models.ModelPlan,
	changes map[string]interface{},
) *models.PlanDataExchangeApproach {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	dea, err := resolvers.PlanDataExchangeApproachGetByModelPlanIDLoader(s.Config.Context, mp.ID)
	if err != nil {
		panic(err)
	}

	updated, err := resolvers.PlanDataExchangeApproachUpdate(
		ctx,
		s.Config.Logger,
		dea.ID,
		changes,
		princ,
		s.Config.Store,
		// Currently hard-coding email-related args to not send emails
		nil,
		email.AddressBook{},
	)
	if err != nil {
		panic(err)
	}
	return updated
}

// updateIDDOCQuestionnaire is a wrapper for resolvers.IDDOCQuestionnaireUpdate
// It will panic if an error occurs, rather than bubbling the error up
// It will always update the IDDOC questionnaire object with the principal value of the Model Plan's "createdBy"
// If the IDDOC questionnaire doesn't exist, it will create it first
func (s *Seeder) updateIDDOCQuestionnaire(
	ctx context.Context,
	mp *models.ModelPlan,
	changes map[string]interface{},
) *models.IDDOCQuestionnaire {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	// Get existing IDDOC questionnaire, should always exist due to database triggers
	iddoc, err := resolvers.IDDOCQuestionnaireGetByModelPlanIDLoader(s.Config.Context, mp.ID)
	if err != nil {
		panic(fmt.Sprintf("IDDOC questionnaire not found for model plan %s - database triggers may not be working: %v", mp.ID, err))
	}

	updated, err := resolvers.IDDOCQuestionnaireUpdate(
		ctx,
		s.Config.Logger,
		iddoc.ID,
		changes,
		princ,
		s.Config.Store,
		// Currently hard-coding email-related args to not send emails
		nil,
		email.AddressBook{},
	)
	if err != nil {
		panic(err)
	}
	return updated
}

// addPlanCollaborator is a wrapper for resolvers.CreatePlanCollaborator
// It will panic if an error occurs, rather than bubbling the error up
// It will always add the collaborator object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) addPlanCollaborator(
	emailService oddmail.EmailService,
	mp *models.ModelPlan,
	input *model.PlanCollaboratorCreateInput,
) *models.PlanCollaborator {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	collaborator, _, err := resolvers.PlanCollaboratorCreate(
		s.Config.Context,
		s.Config.Store,
		s.Config.Store,
		s.Config.Logger,
		emailService,
		s.Config.AddressBook,
		input,
		princ,
		true,
		userhelpers.GetUserInfoAccountInfoWrapperFunc(s.Config.OktaClient.FetchUserInfo),
		true,
	)
	if err != nil {
		panic(err)
	}
	return collaborator
}

// addCR is a wrapper for resolvers.PlanCRCreate
// It will panic if an error occurs, rather than bubbling the error up
// It will always add the CR/TDL object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) addCR(mp *models.ModelPlan, input *model.PlanCRCreateInput) *models.PlanCR {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	cr, err := resolvers.PlanCRCreate(s.Config.Logger, input, princ, s.Config.Store)
	if err != nil {
		panic(err)
	}
	return cr
}

// addTDL is a wrapper for resolvers.PlanTDLCreate
// It will panic if an error occurs, rather than bubbling the error up
// It will always add the CR/TDL object with the principal value of the Model Plan's "createdBy"
func (s *Seeder) addTDL(mp *models.ModelPlan, input *model.PlanTDLCreateInput) *models.PlanTDL {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	tdl, err := resolvers.PlanTDLCreate(s.Config.Logger, input, princ, s.Config.Store)
	if err != nil {
		panic(err)
	}
	return tdl
}

// planDocumentCreate is a wrapper for resolvers.PlanDocumentCreate
// It will panic if an error occurs, rather than bubbling the error up
// It will always add the document with the principal value of the Model Plan's "createdBy"
func (s *Seeder) planDocumentCreate(mp *models.ModelPlan, fileName string, filePath string, contentType string, docType models.DocumentType, restricted bool, otherTypeDescription *string, optionalNotes *string, scanned bool, virusFound bool) *models.PlanDocument {
	princ := s.getTestPrincipalByUUID(mp.CreatedBy)

	path, err := filepath.Abs(filePath)
	if err != nil {
		panic(err)
	}
	file, err := os.Open(path) // #nosec
	if err != nil {
		panic(err)
	}
	fileStats, err := file.Stat()
	if err != nil {
		panic(err)
	}

	input := model.PlanDocumentInput{
		ModelPlanID: mp.ID,
		FileData: graphql.Upload{
			File:        file,
			Filename:    fileName,
			Size:        fileStats.Size(),
			ContentType: contentType,
		},
		DocumentType:         docType,
		Restricted:           restricted,
		OtherTypeDescription: otherTypeDescription,
		OptionalNotes:        optionalNotes,
	}
	document, err := resolvers.PlanDocumentCreate(s.Config.Logger, &input, princ, s.Config.Store, s.Config.S3Client)
	if err != nil {
		panic(err)
	}

	if scanned {
		scanStatus := "CLEAN"
		if virusFound {
			scanStatus = "INFECTED"
		}
		err := s.Config.S3Client.SetTagValueForKey(context.TODO(), document.FileKey, "av-status", scanStatus)
		if err != nil {
			panic(err)
		}
	}

	return document
}

func (s *Seeder) getTestPrincipalByUsername(userName string) *authentication.ApplicationPrincipal {

	userAccount, _ := userhelpers.GetOrCreateUserAccount(s.Config.Context, s.Config.Store, s.Config.Store, userName, true, false, userhelpers.GetUserInfoAccountInfoWrapperFunc(s.Config.OktaClient.FetchUserInfo))

	princ := &authentication.ApplicationPrincipal{
		Username:          userName,
		JobCodeUSER:       true,
		JobCodeASSESSMENT: false,
		JobCodeMAC:        false,
		UserAccount:       userAccount,
	}
	return princ

}

func (s *Seeder) getTestPrincipalByUUID(userID uuid.UUID) *authentication.ApplicationPrincipal {

	userAccount, _ := userhelpers.UserAccountGetByIDLOADER(s.Config.Context, userID)
	princ := &authentication.ApplicationPrincipal{
		Username:          *userAccount.Username,
		JobCodeUSER:       true,
		JobCodeASSESSMENT: false,
		JobCodeMAC:        false,
		UserAccount:       userAccount,
	}
	return princ

}

// existingModelLinkCreate is a wrapper for resolvers.ExistingModelLinkCreate
// It will panic if an error occurs, rather than bubbling the error up
func (s *Seeder) existingModelLinkCreate(
	mp *models.ModelPlan,
	fieldName models.ExisitingModelLinkFieldType,
	existingModelIDs []int,
	currentModelPlanIDs []uuid.UUID,
) *models.ExistingModelLinks {

	principal := s.getTestPrincipalByUUID(mp.CreatedBy)
	links, err := resolvers.ExistingModelLinksUpdate(
		s.Config.Logger,
		s.Config.Store,
		principal,
		mp.ID,
		fieldName,
		existingModelIDs,
		currentModelPlanIDs,
	)

	if err != nil {
		panic(err)
	}
	return links
}

// updateUserView is a wrapper that allows to set default user views for a user
func (s *Seeder) updateUserView(principal authentication.Principal, changes map[string]interface{}) *models.UserViewCustomization {

	view, err := resolvers.UserViewCustomizationUpdate(
		s.Config.Logger,
		s.Config.Store,
		principal,
		changes,
	)

	if err != nil {
		panic(err)
	}
	return view

}
