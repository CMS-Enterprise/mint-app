package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/appconfig"
	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/graph/resolvers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
)

func main() {
	emailService := initializeOddMailService()
	addressBook := initializeAddressBook()

	// Running all test functions
	sendModelPlanCreatedEmailTest(emailService)

	// Discussion emails
	sendPlanDiscussionCreatedTestEmail(emailService, addressBook)
	sendPlanDiscussionTaggedUserTestEmail(emailService, addressBook)
	sendPlanDiscussionTaggedSolutionTestEmail(emailService, addressBook)

	// CTAT emails
	sendCTATSubmittedTestEmail(emailService, addressBook)
	sendCTATSubmittedAdminTestEmail(emailService, addressBook)
	sendCTATUpdateTestEmail(emailService, addressBook)
	sendCTATUpdateAdminTestEmail(emailService, addressBook)
	sendCTATDiscussionRequesterTestEmail(emailService, addressBook)
	sendCTATDiscussionAdminTestEmail(emailService, addressBook)

	//DiscussionReply email
	sendDiscussionReplyOriginatorTestEmail(emailService, addressBook)

	// Model plan emails
	sendModelPlanShareTest(emailService, addressBook)
	sendDateChangedEmailsTest(emailService, addressBook)
	sendCustomTimelineDateCreatedEmailTest(emailService, addressBook)
	sendPlanTaskNewAvailableTestEmail(emailService, addressBook)
	sendPlanTaskCompletedTestEmail(emailService, addressBook)
	sendCollaboratorAddedEmailTest(emailService, addressBook)
	sendDataExchangeApproachMarkedCompleteEmailNotificationTest(emailService, addressBook)
	sendTestIddocQuestionnaireMarkedCompleteEmail(emailService, addressBook)
	sendTestWaiverAssessmentSurveyMarkedCompleteEmail(emailService, addressBook)
	sendFeedbackEmail(emailService, addressBook)
	reportAProblemEmail(emailService, addressBook)

	// Solution emails

	sendMTOSolutionSelectedTestEmail(emailService, addressBook)

	// MTO Common Solution Contact emails for editable POC workflow
	sendMTOCommonSolutionPOCWelcomeTestEmail(emailService, addressBook)
	sendMTOCommonSolutionPOCRemovedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionPOCAddedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionPOCEditedTestEmail(emailService, addressBook)

	// MTO Common Solution Contractor emails for editable POC workflow
	sendMTOCommonSolutionContractorRemovedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionContractorAddedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionContractorEditedTestEmail(emailService, addressBook)

	// MTO Common Solution System Owner emails for editable POC workflow
	sendMTOCommonSolutionSystemOwnerAddedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionSystemOwnerEditedTestEmail(emailService, addressBook)
	sendMTOCommonSolutionSystemOwnerRemovedTestEmail(emailService, addressBook)

	// MTO Common Milestone library emails
	sendMTOCommonMilestoneCreatedTestEmail(emailService, addressBook)
	sendMTOCommonMilestoneUpdatedTestEmail(emailService, addressBook)
	sendMTOCommonMilestoneRemovedTestEmail(emailService, addressBook)

	// Model Plan Suggested Phase Emails
	sendModelPlanSuggestedPhaseEmailsTestWithPhaseInClearance(emailService, addressBook)
	sendModelPlanSuggestedPhaseEmailsTestWithPhaseIcipComplete(emailService, addressBook)

	// Daily Digest Email
	sendTestDailyDigestEmail(emailService, addressBook)           // daily digest email to user
	sendTestDailyDigestEmailAggregated(emailService, addressBook) // daily digest email to mint team
	sendTestWeeklyDigestEmail(emailService, addressBook)          // weekly digest email to user

	// MTO Milestone Assignment Email
	sendMTOMilestoneAssignedTestEmail(emailService, addressBook)

	// Model Plan Created Email showing if it was in the test environment
	testEnv, err := appconfig.NewEnvironment("test")
	if err != nil {
		panic("unable to create test environment")
	}
	appconfig.SetEnvironment(testEnv)
	sendModelPlanCreatedEmailTest(emailService)
}

func noErr(err error) {
	if err != nil {
		fmt.Println("Error!")
		fmt.Println(err)
		panic("Aborting")
	}
}

func initializeOddMailService() oddmail.EmailService {
	emailServiceConfig := oddmail.GoSimpleMailServiceConfig{
		Enabled:       true,
		Host:          "localhost",
		Port:          1030,
		ClientAddress: "localhost:3005",
	}

	emailService, err := oddmail.NewGoSimpleMailService(emailServiceConfig)
	noErr(err)
	return emailService
}

func initializeAddressBook() email.AddressBook {
	return email.AddressBook{
		DefaultSender: "test@mint.dev.cms.gov",
		MINTTeamEmail: "test.team@mint.dev.cms.gov",
		CTATTeamEmail: "test.ctat.team@mint.dev.cms.gov",
		DevTeamEmail:  "test.dev.team@mint.dev.cms.gov",

		ModelPlanDateChangedRecipients: []string{
			"test.receiver.1@mint.dev.cms.gov",
			"test.receiver.2@mint.dev.cms.gov",
		},
	}
}

func sendPlanDiscussionCreatedTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	discussionUserRole := models.DiscussionRoleMintTeam
	tag1EUA := "SKZO"
	tag1Label := "Alexander Stark"
	tag1Type := models.TagTypeUserAccount
	tag1 := `<span data-type="mention" tag-type="` + string(tag1Type) + `" class="mention" data-id="` + tag1EUA + `" data-label="` + tag1Label + `">@` + tag1Label + `</span>`

	tag2ID := "HIGLAS"
	tag2Label := "Healthcare Integrated General Ledger Accounting System (HIGLAS)"
	tag2Type := models.TagTypeMTOCommonSolution
	tag2 := `<span data-type="mention" tag-type="` + string(tag2Type) + `" class="mention" data-id="` + tag2ID + `" data-label="` + tag2Label + `">@` + tag2Label + `</span>`

	tag3ID := "CONNECT"
	tag3Label := "Salesforce CONNECT"
	tag3Type := models.TagTypeMTOCommonSolution
	tag3 := `<span data-type="mention" tag-type="` + string(tag3Type) + `" class="mention" data-id="` + tag3ID + `" data-label="` + tag3Label + `">@` + tag3Label + `</span>`

	content := "Test Content for Plan Discussion, check out this tag  " + tag1 + "!  BTW, here is a list of solutions <ul><li>" + tag2 + "</li><li>" + tag3 + "</li></ul>"

	taggedContent, err := models.NewTaggedContentFromString(content)
	noErr(err)

	planDiscussion := models.NewPlanDiscussion(
		uuid.Nil,
		false,
		uuid.Nil,
		models.DiscussionTopicTypeOther,
		models.TaggedHTML(taggedContent),
		&discussionUserRole,
		models.StringPointer("Test User Role Description"),
	)

	err = sendPlanDiscussionCreatedEmail(
		emailService,
		addressBook,
		addressBook.MINTTeamEmail,
		planDiscussion,
		uuid.Nil,
	)
	noErr(err)
}

func sendPlanDiscussionCreatedEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
	receiverEmail string,
	planDiscussion *models.PlanDiscussion,
	modelPlanID uuid.UUID,
) error {
	if emailService == nil {
		return nil
	}
	createdByUserName := "Test User"
	modelName := "Test Model Plan Name"
	modelAbbreviation := "TMPN"

	modelPlan := models.ModelPlan{
		ModelName:    modelName,
		Abbreviation: &modelAbbreviation,
	}

	subjectContent := email.PlanDiscussionCreatedSubjectContent{
		UserName:          createdByUserName,
		ModelName:         modelName,
		ModelAbbreviation: modelAbbreviation,
	}
	bodyContent := email.NewPlanDiscussionCreatedBodyContent(
		emailService.GetConfig().GetClientAddress(),
		planDiscussion,
		&modelPlan,
		createdByUserName,
		planDiscussion.UserRole.Humanize(models.ValueOrEmpty(planDiscussion.UserRoleDescription)),
	)

	emailSubject, emailBody, err := email.PlanDiscussion.Created.GetContent(subjectContent, bodyContent)
	if err != nil {
		return err
	}

	err = emailService.Send(
		addressBook.DefaultSender,
		&receiverEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)

	if err != nil {
		return err
	}

	return nil
}

func sendModelPlanCreatedEmailTest(
	emailService oddmail.EmailService,
) {
	subjectContent := email.ModelPlanCreatedSubjectContent{
		ModelName: "Test Model Plan",
	}
	bodyContent := email.ModelPlanCreatedBodyContent{
		ClientAddress: "localhost:3005",
		ModelName:     "Test Model Plan",
		ModelID:       "00",
		UserName:      "Test User",
		IsGeneralUser: true,
	}

	emailSubject, emailBody, err := email.ModelPlan.Created.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		"test@mint.cms.gov",
		new("test@mint.cms.gov"),
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendCTATSubmittedTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	typeOfHelpNeeded := strings.Join([]string{
		models.CTATHelpNeededTypeRequestForInformationRFI.Humanize(),
		fmt.Sprintf(
			"%s (%s)",
			models.CTATHelpNeededTypeOther.Humanize(),
			"Assistance drafting evaluation criteria for a new workstream",
		),
	}, ", ")

	subjectContent := email.CTATSubmittedSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATSubmittedBodyContent{
		ClientAddress:          emailService.GetConfig().GetClientAddress(),
		CTATTicketID:           "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
		TicketNumber:           "CTAT-021",
		RequesterName:          "Betty Alpha",
		RequesterEmail:         "betty.alpha@mint.dev.cms.gov",
		CMMIGroup:              fmt.Sprintf("%s (%s)", models.CTATCMMIGroupOptionOther.Humanize(), "Cross-CMMI Strategic Operations"),
		CMMIDivision:           fmt.Sprintf("%s (%s)", models.CTATCMMIDivisionOptionOther.Humanize(), "Division of Innovation Partnerships (PPG/DIP)"),
		RelatedMINTModels:      "Plan With CRs and TDLs 1, Test Model Plan",
		ContractActivityType:   fmt.Sprintf("%s (%s)", models.CTATContractActivityTypeOther.Humanize(), "Acquisition strategy support"),
		ContractName:           "BTAL CTAT Request Example Contract",
		ContractType:           fmt.Sprintf("%s (%s)", models.CTATContractTypeOther.Humanize(), "Blanket Purchase Agreement"),
		TypeOfHelpNeeded:       typeOfHelpNeeded,
		DescribeHelpNeeded:     "Bruno example request for CTAT assistance without supporting documents.",
		RequestUrgency:         models.CTATRequestUrgencyHigh.Humanize(),
		DateAssistanceNeededBy: "06/30/2026",
		UploadedFiles:          "ctat-request-upload.txt, ctat-background-notes.pdf",
	}

	emailSubject, emailBody, err := email.CTAT.Submitted.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&bodyContent.RequesterEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendCTATUpdateTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	typeOfHelpNeeded := strings.Join([]string{
		models.CTATHelpNeededTypeRequestForInformationRFI.Humanize(),
		fmt.Sprintf(
			"%s (%s)",
			models.CTATHelpNeededTypeOther.Humanize(),
			"Assistance drafting evaluation criteria for a new workstream",
		),
	}, ", ")

	subjectContent := email.CTATUpdateSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATUpdateBodyContent{
		Status:                    models.CTATStatusInProgress.Humanize(),
		StatusUpdated:             true,
		AssignedTeamMemberUpdated: true,
		AssignedTeamMemberName:    "Audrey Abrams",
		AssignedTeamMemberEmail:   "audrey.abrams@mint.dev.cms.gov",
		ProgressNotesUpdated:      true,
		ProgressNotes:             "We reviewed the request and scheduled follow-up office hours to walk through the next steps.",
		ResolutionUpdated:         false,
		Resolution:                "",
		ClientAddress:             emailService.GetConfig().GetClientAddress(),
		CTATTicketID:              "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
		TicketNumber:              "CTAT-021",
		RequesterName:             "Betty Alpha",
		RequesterEmail:            "betty.alpha@mint.dev.cms.gov",
		CMMIGroup:                 fmt.Sprintf("%s (%s)", models.CTATCMMIGroupOptionOther.Humanize(), "Cross-CMMI Strategic Operations"),
		CMMIDivision:              fmt.Sprintf("%s (%s)", models.CTATCMMIDivisionOptionOther.Humanize(), "Division of Innovation Partnerships (PPG/DIP)"),
		RelatedMINTModels:         "Plan With CRs and TDLs 1, Test Model Plan",
		ContractActivityType:      fmt.Sprintf("%s (%s)", models.CTATContractActivityTypeOther.Humanize(), "Acquisition strategy support"),
		ContractName:              "BTAL CTAT Request Example Contract",
		ContractType:              fmt.Sprintf("%s (%s)", models.CTATContractTypeOther.Humanize(), "Blanket Purchase Agreement"),
		TypeOfHelpNeeded:          typeOfHelpNeeded,
		DescribeHelpNeeded:        "Bruno example request for CTAT assistance without supporting documents.",
		RequestUrgency:            models.CTATRequestUrgencyHigh.Humanize(),
		DateAssistanceNeededBy:    "06/30/2026",
		UploadedFiles:             "ctat-request-upload.txt, ctat-background-notes.pdf",
	}

	emailSubject, emailBody, err := email.CTAT.Update.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&bodyContent.RequesterEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendCTATSubmittedAdminTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	typeOfHelpNeeded := strings.Join([]string{
		models.CTATHelpNeededTypeRequestForInformationRFI.Humanize(),
		fmt.Sprintf(
			"%s (%s)",
			models.CTATHelpNeededTypeOther.Humanize(),
			"Assistance drafting evaluation criteria for a new workstream",
		),
	}, ", ")

	subjectContent := email.CTATSubmittedAdminSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATSubmittedAdminBodyContent{
		ClientAddress:          emailService.GetConfig().GetClientAddress(),
		CTATTicketID:           "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
		TicketNumber:           "CTAT-021",
		RequesterName:          "Betty Alpha",
		RequesterEmail:         "betty.alpha@mint.dev.cms.gov",
		CMMIGroup:              fmt.Sprintf("%s (%s)", models.CTATCMMIGroupOptionOther.Humanize(), "Cross-CMMI Strategic Operations"),
		CMMIDivision:           fmt.Sprintf("%s (%s)", models.CTATCMMIDivisionOptionOther.Humanize(), "Division of Innovation Partnerships (PPG/DIP)"),
		RelatedMINTModels:      "Plan With CRs and TDLs 1, Test Model Plan",
		ContractActivityType:   fmt.Sprintf("%s (%s)", models.CTATContractActivityTypeOther.Humanize(), "Acquisition strategy support"),
		ContractName:           "BTAL CTAT Request Example Contract",
		ContractType:           fmt.Sprintf("%s (%s)", models.CTATContractTypeOther.Humanize(), "Blanket Purchase Agreement"),
		TypeOfHelpNeeded:       typeOfHelpNeeded,
		DescribeHelpNeeded:     "Bruno example request for CTAT assistance without supporting documents.",
		RequestUrgency:         models.CTATRequestUrgencyHigh.Humanize(),
		DateAssistanceNeededBy: "06/30/2026",
		UploadedFiles:          "ctat-request-upload.txt, ctat-background-notes.pdf",
	}

	emailSubject, emailBody, err := email.CTAT.SubmittedAdmin.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.CTATTeamEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendCTATUpdateAdminTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	typeOfHelpNeeded := strings.Join([]string{
		models.CTATHelpNeededTypeRequestForInformationRFI.Humanize(),
		fmt.Sprintf(
			"%s (%s)",
			models.CTATHelpNeededTypeOther.Humanize(),
			"Assistance drafting evaluation criteria for a new workstream",
		),
	}, ", ")

	subjectContent := email.CTATUpdateAdminSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATUpdateAdminBodyContent{
		CTATUpdateBodyContent: email.CTATUpdateBodyContent{
			Status:                    models.CTATStatusInProgress.Humanize(),
			StatusUpdated:             true,
			AssignedTeamMemberUpdated: true,
			AssignedTeamMemberName:    "Audrey Abrams",
			AssignedTeamMemberEmail:   "audrey.abrams@mint.dev.cms.gov",
			ProgressNotesUpdated:      true,
			ProgressNotes:             "We reviewed the request and scheduled follow-up office hours to walk through the next steps.",
			ResolutionUpdated:         false,
			Resolution:                "",
			ClientAddress:             emailService.GetConfig().GetClientAddress(),
			CTATTicketID:              "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
			TicketNumber:              "CTAT-021",
			RequesterName:             "Betty Alpha",
			RequesterEmail:            "betty.alpha@mint.dev.cms.gov",
			CMMIGroup:                 fmt.Sprintf("%s (%s)", models.CTATCMMIGroupOptionOther.Humanize(), "Cross-CMMI Strategic Operations"),
			CMMIDivision:              fmt.Sprintf("%s (%s)", models.CTATCMMIDivisionOptionOther.Humanize(), "Division of Innovation Partnerships (PPG/DIP)"),
			RelatedMINTModels:         "Plan With CRs and TDLs 1, Test Model Plan",
			ContractActivityType:      fmt.Sprintf("%s (%s)", models.CTATContractActivityTypeOther.Humanize(), "Acquisition strategy support"),
			ContractName:              "BTAL CTAT Request Example Contract",
			ContractType:              fmt.Sprintf("%s (%s)", models.CTATContractTypeOther.Humanize(), "Blanket Purchase Agreement"),
			TypeOfHelpNeeded:          typeOfHelpNeeded,
			DescribeHelpNeeded:        "Bruno example request for CTAT assistance without supporting documents.",
			RequestUrgency:            models.CTATRequestUrgencyHigh.Humanize(),
			DateAssistanceNeededBy:    "06/30/2026",
			UploadedFiles:             "ctat-request-upload.txt, ctat-background-notes.pdf",
		},
		AdminName: "CTAT Team",
	}

	emailSubject, emailBody, err := email.CTAT.UpdateAdmin.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.CTATTeamEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)

	if len(bodyContent.AssignedTeamMemberEmail) > 0 {
		err = emailService.Send(
			addressBook.DefaultSender,
			&bodyContent.AssignedTeamMemberEmail,
			nil,
			emailSubject,
			"text/html",
			emailBody,
		)
		noErr(err)
	}
}

func sendCTATDiscussionRequesterTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	subjectContent := email.CTATDiscussionRequesterSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATDiscussionRequesterBodyContent{
		ClientAddress:     emailService.GetConfig().GetClientAddress(),
		CTATTicketID:      "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
		TicketNumber:      "CTAT-021",
		PosterName:        "Audrey Abrams",
		PosterRole:        "CTAT Admin",
		DiscussionContent: "The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps.",
		DatePosted:        "10/30/2026 at 8:30am EDT",
	}

	emailSubject, emailBody, err := email.CTAT.DiscussionRequester.GetContent(subjectContent, bodyContent)
	noErr(err)

	requesterEmail := "betty.alpha@mint.dev.cms.gov"
	err = emailService.Send(
		addressBook.DefaultSender,
		&requesterEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendCTATDiscussionAdminTestEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	subjectContent := email.CTATDiscussionAdminSubjectContent{
		TicketNumber: "CTAT-021",
	}
	bodyContent := email.CTATDiscussionAdminBodyContent{
		ClientAddress:     emailService.GetConfig().GetClientAddress(),
		CTATTicketID:      "c7e0f03b-3c67-4940-9213-8b5d59e7cae4",
		TicketNumber:      "CTAT-021",
		PosterName:        "Betty Alpha",
		PosterRole:        "Requester",
		DiscussionContent: "The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps. The CTAT team is reviewing your request and will follow up here with next steps.",
		DatePosted:        "10/30/2026 at 8:30am EDT",
	}

	emailSubject, emailBody, err := email.CTAT.DiscussionAdmin.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.CTATTeamEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendModelPlanShareTest(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	// Mocked data
	modelPlanID := uuid.New()
	receiverEmails := []string{"test1@example.com", "test2@example.com"}
	optionalMessage := models.StringPointer("This is an optional message.")

	// Mocked model plan and related data
	modelPlan := models.NewModelPlan(
		modelPlanID,
		"Test Model Plan",
	)

	// Get client address
	clientAddress := emailService.GetConfig().GetClientAddress()

	username := "Bob Ross"

	// Mocking data for AdditionalModelCategories
	modelPlanCategoriesHumanized := []string{
		"Accountable Care",
		"Disease-Specific & Episodic",
		"Health Plan",
		"Prescription Drug",
	}

	humanizedViewFilter := models.StringPointer("Chronic Conditions Warehouse")
	lowercaseViewFilter := models.StringPointer("ccw")

	// Mocking data for modelLeads
	modelLeads := []string{"Lead 1", "Lead 2"}

	subjectContent := email.ModelPlanShareSubjectContent{
		UserName: username,
	}
	bodyContent := email.ModelPlanShareBodyContent{
		UserName:                 username,
		OptionalMessage:          optionalMessage,
		ModelName:                modelPlan.ModelName,
		ModelShortName:           modelPlan.Abbreviation,
		ModelCategories:          modelPlanCategoriesHumanized,
		ModelStatus:              models.ModelStatusHumanized[modelPlan.Status],
		ModelLastUpdated:         modelPlan.CreatedDts,
		ModelLeads:               modelLeads,
		ModelViewFilter:          lowercaseViewFilter,
		HumanizedModelViewFilter: humanizedViewFilter,
		ClientAddress:            clientAddress,
		ModelID:                  modelPlan.ID.String(),
	}

	emailSubject, emailBody, err := email.ModelPlan.Shared.GetContent(subjectContent, bodyContent)
	noErr(err)

	// Send email
	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(receiverEmails),
	)
	noErr(err)
}

func sendDateChangedEmailsTest(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	t1, _ := time.Parse(time.RFC3339, "2024-01-01T00:00:00Z")
	unchangedBasicSingleDate, _ := time.Parse(time.RFC3339, "2024-03-01T00:00:00Z")
	unchangedBasicRangeStart, _ := time.Parse(time.RFC3339, "2024-04-01T00:00:00Z")
	unchangedBasicRangeEnd, _ := time.Parse(time.RFC3339, "2024-04-30T00:00:00Z")
	oldCustomSingleDate, _ := time.Parse(time.RFC3339, "2026-09-01T00:00:00Z")
	newCustomSingleDate, _ := time.Parse(time.RFC3339, "2026-10-01T00:00:00Z")
	oldCustomRangeStart, _ := time.Parse(time.RFC3339, "2026-01-01T00:00:00Z")
	oldCustomRangeEnd, _ := time.Parse(time.RFC3339, "2026-06-30T00:00:00Z")
	newCustomRangeStart, _ := time.Parse(time.RFC3339, "2026-02-01T00:00:00Z")
	newCustomRangeEnd, _ := time.Parse(time.RFC3339, "2026-07-31T00:00:00Z")
	unchangedCustomSingleDate, _ := time.Parse(time.RFC3339, "2026-11-01T00:00:00Z")
	unchangedCustomRangeStart, _ := time.Parse(time.RFC3339, "2026-12-01T00:00:00Z")
	unchangedCustomRangeEnd, _ := time.Parse(time.RFC3339, "2026-12-31T00:00:00Z")
	customSingleDateDescription := "A custom single date for this model plan timeline."
	customDateRangeDescription := "A custom date range for this model plan timeline."
	unchangedCustomSingleDateDescription := "A custom single date with no date change."
	unchangedCustomDateRangeDescription := "A custom date range with no date change."
	dateChangeSlice := []email.DateChange{
		{
			Field:     "Complete ICIP",
			IsChanged: true,
			NewDate:   &t1,
		},
		{
			Field:         "Clearance",
			IsRange:       true,
			IsChanged:     true,
			NewRangeStart: &t1,
			NewRangeEnd:   &t1,
		},
		{
			Field:   "Announce model",
			OldDate: &unchangedBasicSingleDate,
		},
		{
			Field:         "Application period",
			IsRange:       true,
			IsChanged:     true,
			NewRangeStart: &t1,
			NewRangeEnd:   &t1,
		},
		{
			Field:         "Performance period",
			IsRange:       true,
			OldRangeStart: &unchangedBasicRangeStart,
			OldRangeEnd:   &unchangedBasicRangeEnd,
		},
		{
			Field:     "Model wrap-up end date",
			IsChanged: true,
			NewDate:   &t1,
		},
	}
	customTimelineDateChangeSlice := []email.CustomTimelineDateChange{
		{
			IsChanged:    true,
			Title:        "Custom single date title",
			Description:  &customSingleDateDescription,
			IsRange:      false,
			OldStartDate: &oldCustomSingleDate,
			NewStartDate: &newCustomSingleDate,
		},
		{
			IsChanged:    true,
			Title:        "Custom date range title",
			Description:  &customDateRangeDescription,
			IsRange:      true,
			OldStartDate: &oldCustomRangeStart,
			OldEndDate:   &oldCustomRangeEnd,
			NewStartDate: &newCustomRangeStart,
			NewEndDate:   &newCustomRangeEnd,
		},
		{
			Title:        "Unchanged custom single date title",
			Description:  &unchangedCustomSingleDateDescription,
			IsRange:      false,
			OldStartDate: &unchangedCustomSingleDate,
		},
		{
			Title:        "Unchanged custom date range title",
			Description:  &unchangedCustomDateRangeDescription,
			IsRange:      true,
			OldStartDate: &unchangedCustomRangeStart,
			OldEndDate:   &unchangedCustomRangeEnd,
		},
	}

	subjectContent := email.ModelPlanDateChangedSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.ModelPlanDateChangedBodyContent{
		ClientAddress:             emailService.GetConfig().GetClientAddress(),
		ModelName:                 modelPlan.ModelName,
		ModelID:                   modelPlan.GetModelPlanID().String(),
		DateChanges:               dateChangeSlice,
		CustomTimelineDateChanges: customTimelineDateChangeSlice,
	}

	emailSubject, emailBody, err := email.ModelPlan.DateChanged.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(addressBook.ModelPlanDateChangedRecipients),
	)
	noErr(err)
}

func sendCustomTimelineDateCreatedEmailTest(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	subjectContent := email.CustomTimelineDateCreatedSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.CustomTimelineDateCreatedBodyContent{
		ClientAddress:                 emailService.GetConfig().GetClientAddress(),
		ModelName:                     modelPlan.ModelName,
		ModelID:                       modelPlan.GetModelPlanID().String(),
		UserName:                      "Test User",
		CustomTimelineDateTitle:       "Custom timeline date",
		CustomTimelineDateDescription: "A custom date for this model plan timeline.",
		CustomTimelineDate:            "09/01/2026",
	}

	emailSubject, emailBody, err := email.ModelPlan.CustomTimelineDateCreated.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(addressBook.ModelPlanDateChangedRecipients),
	)
	noErr(err)
}

func sendCollaboratorAddedEmailTest(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	receiverEmail := "test@example.com"
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	emailSubject, emailBody, err := email.Collaborator.Added.GetContent(email.AddedAsCollaboratorSubjectContent{
		ModelName: modelPlan.ModelName,
	}, email.AddedAsCollaboratorBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		ModelName:     modelPlan.ModelName,
		ModelID:       modelPlan.GetModelPlanID().String(),
	})
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&receiverEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}

func sendDataExchangeApproachMarkedCompleteEmailNotificationTest(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {

	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Retcon Plan",
	)

	err := resolvers.SendDataExchangeApproachMarkedCompleteEmailNotification(
		emailService,
		addressBook,
		modelPlan,
		"marty.mcfly@delorean.88",
		"Doc Brown",
		true,
	)

	noErr(err)
}

func sendFeedbackEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	princ := authentication.ApplicationPrincipal{
		UserAccount: &authentication.UserAccount{
			CommonName: "Test Feedback reporter",
			Email:      "testReporterEmail@fake.com",
		},
	}

	satisfaction := model.SatisfactionLevelVerySatisfied
	easeOfUse := model.EaseOfUseAgree
	input := model.SendFeedbackEmailInput{
		IsAnonymousSubmission: false,
		AllowContact:          models.BoolPointer(true),
		CmsRole:               models.StringPointer("Inspector General"),
		MintUsedFor:           []model.MintUses{model.MintUsesOther, model.MintUsesEditModel},
		MintUsedForOther:      nil,
		SystemEasyToUse:       &easeOfUse,
		SystemEasyToUseOther:  models.StringPointer("I agree"),
		HowSatisfied:          &satisfaction,
		HowCanWeImprove:       models.StringPointer("Please send me a pizza after every model I submit"),
	}

	_, err := resolvers.SendFeedbackEmail(emailService, addressBook, &princ, input)
	noErr(err)
}

func reportAProblemEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	princ := authentication.ApplicationPrincipal{
		UserAccount: &authentication.UserAccount{
			CommonName: "Test Feedback reporter",
			Email:      "testReporterEmail@fake.com",
		},
	}
	section := model.ReportAProblemSectionOther
	severity := model.ReportAProblemSeverityOther
	input := model.ReportAProblemInput{
		IsAnonymousSubmission: false,
		AllowContact:          models.BoolPointer(true),
		Section:               &section,
		SectionOther:          models.StringPointer("The Landing page"),
		WhatDoing:             models.StringPointer("I was trying to log in"),
		WhatWentWrong:         models.StringPointer("I wasn't able to log in"),
		Severity:              &severity,
		SeverityOther:         models.StringPointer(" I couldn't log in for a week "),
	}

	_, err := resolvers.ReportAProblem(emailService, addressBook, &princ, input)
	noErr(err)
}

func sendModelPlanSuggestedPhaseEmailsTestWithPhaseInClearance(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	subjectContent := email.ModelPlanSuggestedPhaseSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.ModelPlanSuggestedPhaseBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		Phase:         string(models.ModelPhaseInClearance),
		SuggestedStatusesRaw: []string{
			string(models.ModelStatusInternalCmmiClearance),
			string(models.ModelStatusCmsClearance),
			string(models.ModelStatusHhsClearance),
			string(models.ModelStatusOmbAsrfClearance),
		},
		SuggestedStatusesHumanized: []string{
			models.ModelStatusInternalCmmiClearance.Humanize(),
			models.ModelStatusCmsClearance.Humanize(),
			models.ModelStatusHhsClearance.Humanize(),
			models.ModelStatusOmbAsrfClearance.Humanize(),
		},
		CurrentStatusHumanized: modelPlan.Status.Humanize(),
		ModelPlanID:            modelPlan.GetModelPlanID().String(),
		ModelPlanName:          modelPlan.ModelName,
	}

	emailSubject, emailBody, err := email.ModelPlan.SuggestedPhase.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(addressBook.ModelPlanDateChangedRecipients),
	)
	noErr(err)
}

func sendModelPlanSuggestedPhaseEmailsTestWithPhaseIcipComplete(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	subjectContent := email.ModelPlanSuggestedPhaseSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.ModelPlanSuggestedPhaseBodyContent{
		ClientAddress: emailService.GetConfig().GetClientAddress(),
		Phase:         string(models.ModelPhaseIcipComplete),
		SuggestedStatusesRaw: []string{
			string(models.ModelStatusIcipComplete),
		},
		SuggestedStatusesHumanized: []string{
			models.ModelStatusIcipComplete.Humanize(),
		},
		CurrentStatusHumanized: modelPlan.Status.Humanize(),
		ModelPlanID:            modelPlan.GetModelPlanID().String(),
		ModelPlanName:          modelPlan.ModelName,
	}

	emailSubject, emailBody, err := email.ModelPlan.SuggestedPhase.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		nil,
		nil,
		emailSubject,
		"text/html",
		emailBody,
		oddmail.WithBCC(addressBook.ModelPlanDateChangedRecipients),
	)
	noErr(err)
}

func sendTestIddocQuestionnaireMarkedCompleteEmail(
	emailService oddmail.EmailService,
	addressBook email.AddressBook,
) {
	modelPlan := models.NewModelPlan(
		uuid.Nil,
		"Test Model Plan",
	)

	subjectContent := email.IDDOCQuestionnaireCompletedSubjectContent{
		ModelName: modelPlan.ModelName,
	}
	bodyContent := email.IDDOCQuestionnaireCompletedBodyContent{
		ClientAddress:                   emailService.GetConfig().GetClientAddress(),
		ModelName:                       modelPlan.ModelName,
		ModelID:                         modelPlan.GetModelPlanID().String(),
		MarkedCompletedByUserCommonName: "Test User",
		ShowFooter:                      true,
	}

	emailSubject, emailBody, err := email.IDDOCQuestionnaire.Completed.GetContent(subjectContent, bodyContent)
	noErr(err)

	err = emailService.Send(
		addressBook.DefaultSender,
		&addressBook.MINTTeamEmail,
		nil,
		emailSubject,
		"text/html",
		emailBody,
	)
	noErr(err)
}
