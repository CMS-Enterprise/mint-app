// Package humanizedaudit translates audit delta slices to human readable changes
package translatedaudit

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/cms-enterprise/mint-app/mappings"
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/logging"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

// unTranslatedTables is a list of tables that should be skipped for translated audit, even if the raw data is being audited
var unTranslatedTables = []models.TableName{
	models.TNUserAccount,      // Not currently audited
	models.TNUserNotification, // Not currently audited
	models.TNUserNotificationPreferences,
	models.TNUserViewCustomization,
	models.TNMTOCommonSolutionContractor,
	models.TNMTOCommonSolutionContact,
	models.TNMTOCommonSolutionSystemOwner,

	// We don't translate MTO Template audit configuration tables
	models.TNMTOTemplate,
	models.TNMTOTemplateCategory,
	models.TNMTOTemplateMilestone,
	models.TNMTOTemplateMilestoneSolutionLink,
	models.TNMTOTemplateSolution,

	// We don't translate key contact audit configuration tables
	models.TNKeyContact,
	models.TNKeyContactCategory,

	// Suggested waivers are audited but not shown in translated change history
	models.TNSuggestedWaiver,

	// we don't translate CTAT tables
	models.TNCTATDiscussion,
	models.TNCTATRequest,
	models.TNCTATRequestDocument,
	models.TNCTATRequestModelPlanLink,

	// legacy Operational Need/Solution tables that are no longer being translated ( though audited for historical purposes)
	models.TNOperationalNeed,
	models.TNOperationalSolution,
	models.TNOperationalSolutionSubtask,
	models.TNPlanDocumentSolutionLink,
	models.TNPossibleNeedSolutionLink,
	models.TNPossibleOperationalNeed,
	models.TNPossibleOperationalSolution,
	models.TNPossibleOperationalSolutionContact,
}

// Returns true in the table name is in the list of provided Table Names
func tableListContains(tableName models.TableName, tableNameList []models.TableName) bool {
	for _, tableNameListItem := range tableNameList {
		if tableName == tableNameListItem {
			return true
		}
	}
	return false
}

// TranslateAudit translates a single audit to a translated audit and stores it in the translated audit table in the database.
func TranslateAudit[T any](
	ctx context.Context,
	store *storage.Store,
	logger logging.ChainableErrorOrWarnLogger[T],
	auditID int) (*models.TranslatedAuditWithTranslatedFields, error) {
	auditWithModelPlan, err := storage.AuditChangeWithModelPlanGetByID(store, logger, auditID)
	if err != nil {
		return nil, err
	}
	// Check if this is a table to skip, if so, return nil, nil to mark the job as done.
	if tableListContains(auditWithModelPlan.TableName, unTranslatedTables) {
		return nil, nil
	}

	logger.Info("translating audit")
	translatedAuditWithFields, err := genericAuditTranslation(ctx, store, auditWithModelPlan)
	if err != nil {
		// Use error or warn so notification only comes if retries fail
		logger.ErrorOrWarn("issue translating audit.", zap.Error(err))
		return nil, err
	}

	retTranslatedChanges, err := saveTranslatedAuditAndFields(store, translatedAuditWithFields)
	if err != nil {
		// Use error or warn so notification only comes if retries fail
		logger.ErrorOrWarn("issue saving translated audit.", zap.Error(err))
		return nil, err
	}

	return retTranslatedChanges, err
}

func genericAuditTranslation(ctx context.Context, store *storage.Store, audit *models.AuditChangeWithModelPlanID) (*models.TranslatedAuditWithTranslatedFields, error) {
	trans, err := mappings.GetTranslation(audit.TableName)
	if err != nil {
		return nil, fmt.Errorf("unable to get translation for %s , err : %w", audit.TableName, err)
	}
	translationMap, err := trans.ToMap()
	if err != nil {
		return nil, fmt.Errorf("unable to convert translation for %s to a map, err : %w", trans.TableName(), err)
	}

	operation, isValidOperation := GetDatabaseOperation(audit.Action)
	if !isValidOperation {

		return nil, fmt.Errorf("issue converting operation to valid DB operation for audit  (%d) for plan %s, while attempting humanization. Provided value was %s ", audit.ID, audit.ModelPlanID, audit.Action)
	}
	translatedAudit := models.TranslatedAuditWithTranslatedFields{
		TranslatedFields: []*models.TranslatedAuditField{},
	}

	change := models.NewTranslatedAuditChange(
		constants.GetSystemAccountUUID(),
		audit.ModifiedBy,
		audit.ModelPlanID,
		audit.ModifiedDts,
		audit.TableID,
		audit.ID,
		audit.PrimaryKey,
		operation,
	)
	change.TableName = audit.TableName
	translatedAudit.TranslatedAudit = change

	waiverName, err := getWaiverNameForAudit(store, audit)
	if err != nil {
		return nil, fmt.Errorf("unable to resolve waiver name for audit %d: %w", audit.ID, err)
	}

	for fieldName, field := range audit.Fields {
		transField, wasTranslated, tErr := translateField(ctx, store, fieldName, field, &audit.AuditChange, operation, translationMap)

		if tErr != nil {
			return nil, fmt.Errorf("issue translating field (%s) for plan %s . Err: %w ", fieldName, audit.ModelPlanID, err)
		}
		if !wasTranslated {
			//If this doesn't have a translation, don't append this to the translated field list (and don't save it)
			continue
		}
		if waiverName != "" && (isWaiverSelectionField(audit.TableName, fieldName) ||
			(!hasWaiverSelectionField(audit.Fields) && isWaiverReasonField(audit.TableName, fieldName))) {
			transField.FieldNameTranslated = waiverFieldLabel(transField.FieldNameTranslated, waiverName)
		}
		if audit.TableName == models.TNWaiverAssessmentSurvey {
			transField.FieldNameTranslated = waiverSurveyReasonLabel(
				translationMap, translationMap[fieldName], audit.Fields, transField.FieldNameTranslated,
			)
		}
		translatedAudit.TranslatedFields = append(translatedAudit.TranslatedFields, transField)

	}

	_, err = SetTranslatedAuditTableSpecificMetaData(ctx, store, &translatedAudit, &audit.AuditChange, operation)
	if err != nil {
		return nil, fmt.Errorf("unable to translate table specific audit data. err %w", err)
	}

	return &translatedAudit, nil
}

// setEmptyStringsToNil checks if a value is an empty string, and if so, t
func setEmptyStringsToNil(value interface{}) interface{} {
	if value == "" {
		return nil
	}
	return value
}

func isWaiverSelectionField(tableName models.TableName, fieldName string) bool {
	return tableName == models.TNWaiver && fieldName == "will_use_waiver"
}

func isWaiverReasonField(tableName models.TableName, fieldName string) bool {
	return tableName == models.TNWaiver && (fieldName == "using_reason" || fieldName == "not_using_reason")
}

func waiverFieldLabel(fieldLabel string, waiverName string) string {
	return fmt.Sprintf("%s (Waiver: %s)", fieldLabel, waiverName)
}

// waiverSurveyReasonLabel adds the parent question when only a page 3 reason
// changes. When the Yes/No answer changes too, its own history field supplies
// that context and the reason keeps its usual label. An "Other" explanation
// belongs to its question's reason field, so it is labeled the same way unless
// that reason changed too.
func waiverSurveyReasonLabel(
	translationMap map[string]models.ITranslationField,
	translation models.ITranslationField,
	changedFields models.AuditFields,
	reasonLabel string,
) string {
	if other, ok := translation.(models.TranslationField); ok && other.IsOtherType && other.OtherParentField != nil {
		if _, changed := changedFields[*other.OtherParentField]; changed {
			return reasonLabel
		}
		reason, ok := translationMap[*other.OtherParentField]
		if !ok {
			return reasonLabel
		}
		translation = reason
	}

	parent, hasParent := translation.GetParent()
	if !hasParent {
		return reasonLabel
	}

	var parentField, parentLabel string
	switch question := parent.(type) {
	case models.TranslationField:
		parentField, parentLabel = question.DBField, question.GetLabel()
	case models.TranslationFieldWithOptionsAndChildren:
		parentField, parentLabel = question.DBField, question.GetLabel()
	default:
		return reasonLabel
	}
	if parentField == "" {
		return reasonLabel
	}
	if _, changed := changedFields[parentField]; changed {
		return reasonLabel
	}
	return fmt.Sprintf("%s (%s)", reasonLabel, parentLabel)
}

// translateField translates a given audit field. It returns the translated audit field, as well as a bool to signify if it was translated or not
func translateField(
	ctx context.Context,
	store *storage.Store,
	fieldName string,
	field models.AuditField,
	audit *models.AuditChange,
	operation models.DatabaseOperation,
	translationMap map[string]models.ITranslationField) (*models.TranslatedAuditField, bool, error) {

	//Check if any value is "", if so, update to nil instead.
	old := setEmptyStringsToNil(field.Old)
	new := setEmptyStringsToNil(field.New)
	changeType := getChangeType(old, new)
	if changeType == models.AFCUnchanged {
		// If a field is actually unchanged (null to empty array or v versa), don't write an entry.
		// This should not happen, except in rare cases when an empty array is passed to update from a null value. Or a value was changed from null to empty string or vice versa
		return nil, false, nil
	}

	var conditionals *pq.StringArray

	translationInterface := translationMap[fieldName]
	if translationInterface == nil {
		// Only save and translate fields that have a translation, if it doesn't exist, skip
		return nil, false, nil
	}

	translatedLabel := translationInterface.GetLabel()
	referencesLabel := translationInterface.GetReferencesLabel(translationMap)

	formType := translationInterface.GetFormType()
	dataType := translationInterface.GetDataType()

	questionType := translationInterface.GetQuestionType()

	if dataType == models.TDTBoolean { // clean t or f to true or false
		old = sanitizeAuditBoolValue(old)
		new = sanitizeAuditBoolValue(new)

	}

	oldStr, oldIsString := old.(string)
	if oldIsString {
		oldSlice, oldIsSlice := isArray(oldStr)
		if oldIsSlice {
			old = oldSlice
		} else {
			old = oldStr
		}
	}
	newStr, newIsString := new.(string)
	if newIsString {
		newSlice, newIsSlice := isArray(newStr)
		if newIsSlice {
			new = newSlice
		} else {
			new = newStr
		}
	}

	options, hasOptions := translationInterface.GetOptions()
	tableReference, hasTableReference := translationInterface.GetTableReference()
	var translatedOld, translatedNew interface{}
	if hasOptions {
		translatedOld = translateValue(old, options)
		translatedNew = translateValue(new, options)
	} else if hasTableReference {
		translatedOldFK, err := translateForeignKey(ctx, store, old, tableReference)
		if err != nil {
			return nil, false, err
		}
		translatedOld = translatedOldFK
		translatedNewFK, err := translateForeignKey(ctx, store, new, tableReference)
		if err != nil {
			return nil, false, err
		}
		translatedNew = translatedNewFK

	} else {
		translatedOld = old
		translatedNew = new
	}

	children, hasChildren := translationInterface.GetChildren()
	if hasChildren && shouldTrackNotApplicableQuestions(audit.TableName) {
		conditionals = checkChildConditionals(old, new, children)
	}

	translatedField := models.NewTranslatedAuditField(constants.GetSystemAccountUUID(),
		fieldName,
		translatedLabel,
		translationInterface.GetFieldOrder(),
		old,
		translatedOld,
		new,
		translatedNew,
		dataType,
		formType,
	)
	translatedField.ChangeType = changeType
	translatedField.NotApplicableQuestions = conditionals
	translatedField.QuestionType = questionType
	translatedField.ReferenceLabel = referencesLabel

	return &translatedField, true, nil

}

// getChangeType interprets the change that happened on a field to characterize it as an AuditFieldChangeType
func getChangeType(old interface{}, new interface{}) models.AuditFieldChangeType {
	if new == nil || new == "{}" {
		if old == nil || old == "{}" {
			//This is left because is is possible from the interface types, though in practice this shouldn't occur unless data is being submitted incorrectly
			return models.AFCUnchanged
		}
		return models.AFCRemoved
	}
	if old == nil || old == "{}" {
		return models.AFCAnswered
	}
	return models.AFCUpdated
}

func translateStrSlice(strSlice []string, options map[string]interface{}) pq.StringArray {
	transArray := pq.StringArray{}
	for _, str := range strSlice {
		translated := translateValueSingle(str, options)
		transArray = append(transArray, translated)
	}

	return transArray

}

// translateValue takes a given value and maps it to a human readable value.
// It checks in the value is an array, and if so it translates each value to a human readable form
func translateValue(value interface{}, options map[string]interface{}) interface{} {

	if value == nil {
		return nil
	}

	str, isString := value.(string)

	strSlice, isSlice := value.(pq.StringArray)

	if isSlice {
		transArray := translateStrSlice(strSlice, options)
		return transArray
	}

	if isString {
		return translateValueSingle(str, options)
	}

	return value

}

// translateValueSingle translates a single audit value to a human readable string value
func translateValueSingle(value string, options map[string]interface{}) string {
	translated, ok := options[value]
	if ok {
		return fmt.Sprint(translated) // Translations are always string representations
	}
	return value

}

// isArray checks if a String begins with { and ends with }. If so, it is an array
// Arrays get parsed and returned as a pq.StringArray
func isArray(str string) (pq.StringArray, bool) {
	// Define a regular expression to match the array format
	arrayRegex := regexp.MustCompile(`^\{.*\}$`)

	// Check if the string matches the array format
	isArray := arrayRegex.MatchString(str)
	if !isArray {
		return nil, false
	}

	return extractArrayValues(str), true

}

// extractArrayValues extracts array values from a string representation, and returns a pq.StringArray
func extractArrayValues(str string) pq.StringArray {
	// Define a regular expression to match the array format
	arrayRegex := regexp.MustCompile(`\{(.+?)\}`)

	// Find submatches (values within curly braces)
	matches := arrayRegex.FindStringSubmatch(str)
	if len(matches) < 2 {
		// No matches found or no values inside curly braces
		return nil
	}

	// Split the matched values by comma to get individual values
	values := strings.Split(matches[1], ",")
	for i, value := range values {
		// Trim whitespace from each value
		values[i] = strings.TrimSpace(value)
	}

	return values
}

// saveTranslatedAuditAndFields is a helper method to save a change with it's related fields at the same time
func saveTranslatedAuditAndFields(tp sqlutils.TransactionPreparer, translatedAudit *models.TranslatedAuditWithTranslatedFields) (*models.TranslatedAuditWithTranslatedFields, error) {
	retTranslated, err := sqlutils.WithTransaction[models.TranslatedAuditWithTranslatedFields](tp, func(tx *sqlx.Tx) (*models.TranslatedAuditWithTranslatedFields, error) {

		change, err := storage.TranslatedAuditCreate(tx, &translatedAudit.TranslatedAudit)
		if err != nil {
			return nil, err
		}
		if change == nil {
			return nil, fmt.Errorf("translated change not created as expected.Err: %w", err)
		}
		retTranslated := models.TranslatedAuditWithTranslatedFields{
			TranslatedAudit: *change,
		}

		for _, translatedAuditField := range translatedAudit.TranslatedFields {
			// Note, this could be moved to the store methods inner loop. This is left here to keep the logic atomic.
			translatedAuditField.TranslatedAuditID = retTranslated.ID
		}

		retTranslatedFields, err := storage.TranslatedAuditFieldCreateCollection(tx, translatedAudit.TranslatedFields)
		if err != nil {
			return nil, fmt.Errorf("translated change fields not created as expected. Err: %w", err)
		}

		retTranslated.TranslatedFields = retTranslatedFields
		return &retTranslated, nil

	})
	if err != nil {
		return nil, err
	}
	return retTranslated, nil
}

// sanitizeAuditBoolValue sanitizes raw audit data and does some preliminary translation data, ex translating a t or f character to true or false
func sanitizeAuditBoolValue(value interface{}) interface{} {
	if value == "t" {
		return "true"
	}
	if value == "f" {
		return "false"
	}
	return value

}
