package sqlqueries

import _ "embed"

//go:embed SQL/model_plan/create.sql
var modelPlanCreateSQL string

//go:embed SQL/model_plan/update.sql
var modelPlanUpdateSQL string

//go:embed SQL/model_plan/get_by_id.sql
var modelPlanGetByIDSQL string

//go:embed SQL/model_plan/get_by_id_for_update.sql
var modelPlanGetByIDForUpdateSQL string

//go:embed SQL/model_plan/get_by_name.sql
var modelPlanGetByNameSQL string

//go:embed SQL/model_plan/collection_where_archived.sql
var modelPlanCollectionWhereArchivedSQL string

//go:embed SQL/model_plan/collection_by_collaborator.sql
var modelPlanCollectionByCollaboratorSQL string

//go:embed SQL/model_plan/collection_approaching_clearance.sql
var modelPlanCollectionApproachingClearanceSQL string

//go:embed SQL/model_plan/collection_where_newly_created.sql
var modelPlanCollectionWhereNewlyCreatedSQL string

//go:embed SQL/model_plan/get_by_id_LOADER.sql
var modelPlanGetByIDLoaderSQL string

//go:embed SQL/model_plan/get_by_ctat_request_id_LOADER.sql
var modelPlanGetByCTATRequestIDLoaderSQL string

//go:embed SQL/model_plan/get_by_common_waiver_id_LOADER.sql
var modelPlanGetByCommonWaiverIDLoaderSQL string

//go:embed SQL/model_plan/get_by_mto_common_solution_key.sql
var modelPlanGetByMTOCommonSolutionKeySQL string

//go:embed SQL/model_plan/get_by_component_group_key_LOADER.sql
var modelPlanGetByComponentGroupLoaderSQL string

//go:embed SQL/model_plan/collection_where_favorited_by_user_id.sql
var modelPlanCollectionWhereFavoritedByUserID string

//go:embed SQL/model_plan/get_task_list_status.sql
var modelPlanGetTaskListStatus string

//go:embed SQL/model_plan/get_by_status_group.sql
var modelPlanGetByStatusGroupSQL string

type modelPlanScripts struct {
	Create                           string
	Update                           string
	GetByID                          string
	GetByIDForUpdate                 string
	GetByName                        string
	CollectionWhereArchived          string
	CollectionByCollaborator         string
	CollectionApproachingClearance   string
	CollectionWhereNewlyCreated      string
	GetByIDLoader                    string
	GetByCTATRequestIDLoader         string
	GetByCommonWaiverIDLoader        string
	GetByMTOSolutionKeyLoader        string
	GetByComponentGroupLoader        string
	CollectionWhereFavoritedByUserID string
	GetTaskListStatus                string
	GetByStatusGroup                 string
}

// ModelPlan houses all the sql for getting data for model plan from the database
var ModelPlan = modelPlanScripts{
	Create:                           modelPlanCreateSQL,
	Update:                           modelPlanUpdateSQL,
	GetByID:                          modelPlanGetByIDSQL,
	GetByIDForUpdate:                 modelPlanGetByIDForUpdateSQL,
	GetByName:                        modelPlanGetByNameSQL,
	CollectionWhereArchived:          modelPlanCollectionWhereArchivedSQL,
	CollectionByCollaborator:         modelPlanCollectionByCollaboratorSQL,
	CollectionApproachingClearance:   modelPlanCollectionApproachingClearanceSQL,
	CollectionWhereNewlyCreated:      modelPlanCollectionWhereNewlyCreatedSQL,
	GetByIDLoader:                    modelPlanGetByIDLoaderSQL,
	GetByCTATRequestIDLoader:         modelPlanGetByCTATRequestIDLoaderSQL,
	GetByCommonWaiverIDLoader:        modelPlanGetByCommonWaiverIDLoaderSQL,
	GetByMTOSolutionKeyLoader:        modelPlanGetByMTOCommonSolutionKeySQL,
	GetByComponentGroupLoader:        modelPlanGetByComponentGroupLoaderSQL,
	CollectionWhereFavoritedByUserID: modelPlanCollectionWhereFavoritedByUserID,
	GetTaskListStatus:                modelPlanGetTaskListStatus,
	GetByStatusGroup:                 modelPlanGetByStatusGroupSQL,
}
