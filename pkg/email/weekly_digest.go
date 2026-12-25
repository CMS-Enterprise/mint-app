package email

import (
	_ "embed"

	"github.com/cms-enterprise/mint-app/pkg/models"
)

// WeeklyDigestTemplateName is the template name definition for the corresponding email template
const WeeklyDigestTemplateName string = "weekly_digest"

//go:embed templates/weekly_digest_subject.html
var weeklyDigestSubjectTemplate string

//go:embed templates/weekly_digest_body.html
var weeklyDigestBodyTemplate string

// WeeklyDigestBodyContent defines the parameters necessary for the corresponding email body
type WeeklyDigestBodyContent struct {
	AnalyzedAudits []*models.AnalyzedAudit
	ClientAddress  string
	StartDate      string
	EndDate        string
}

// WeeklyDigestSubjectContent defines the parameters necessary for the corresponding email subject
type WeeklyDigestSubjectContent struct{}

// weeklyDigest is the struct that holds weekly digest email templates
var weeklyDigest = NewEmailTemplate[WeeklyDigestSubjectContent, WeeklyDigestBodyContent](
	WeeklyDigestTemplateName,
	weeklyDigestSubjectTemplate,
	weeklyDigestBodyTemplate,
)
