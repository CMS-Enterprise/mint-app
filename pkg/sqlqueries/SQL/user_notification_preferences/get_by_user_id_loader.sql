WITH QUERIED_IDS AS (
    /*Translate the input to a table */
    SELECT user_id
    FROM
        JSON_TO_RECORDSET(:paramTableJSON)
        AS x("user_id" UUID) --noqa
)

SELECT
    UNP.id,
    UNP.user_id,
    UNP.daily_digest_complete,
    UNP.weekly_digest_complete,
    UNP.added_as_collaborator,
    UNP.tagged_in_discussion,
    UNP.tagged_in_discussion_reply,
    UNP.new_discussion_reply,
    UNP.new_discussion_added,
    UNP.new_discussion_added_notification_type,
    UNP.model_plan_shared,
    UNP.new_model_plan,
    UNP.new_task_added,
    UNP.task_completed,
    UNP.dates_changed,
    UNP.dates_changed_notification_type,
    UNP.data_exchange_approach_marked_complete,
    UNP.data_exchange_approach_marked_complete_notification_type,
    UNP.iddoc_questionnaire_complete,
    UNP.iddoc_questionnaire_completed_notification_type,
    UNP.incorrect_model_status,
    UNP.mto_ready_for_review,
    UNP.model_follower_update,
    UNP.mto_ready_for_review_notification_type,
    UNP.waiver_assessment_survey_marked_complete,
    UNP.waiver_assessment_survey_marked_complete_notification_type,
    UNP.created_by,
    UNP.created_dts,
    UNP.modified_by,
    UNP.modified_dts
FROM user_notification_preferences AS UNP
INNER JOIN QUERIED_IDS AS qIDs  ON UNP.user_id = qIDs.user_id;
