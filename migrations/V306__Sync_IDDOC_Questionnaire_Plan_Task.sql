-- The IDDOC_QUESTIONNAIRE plan task is fully derived from the iddoc_questionnaire row. needed is
-- itself maintained by database triggers (see V254), so the task is synced the same way.

-- A completed questionnaire keeps its task COMPLETE, even if it is no longer needed. A needed task
-- is also COMPLETE once the model is cleared, including the statuses that follow CLEARED.
CREATE FUNCTION iddoc_questionnaire_plan_task_state(
    needed BOOLEAN,
    status IDDOC_QUESTIONNAIRE_STATUS,
    model_status MODEL_PLAN_STATUS
)
RETURNS PLAN_TASK_STATE AS $$
    SELECT (
        CASE
            WHEN status = 'COMPLETE' THEN 'COMPLETE'
            WHEN needed IS NOT TRUE THEN 'NOT_NEEDED'
            WHEN model_status IN ('CLEARED', 'ANNOUNCED', 'ACTIVE', 'ENDED') THEN 'COMPLETE'
            WHEN status = 'IN_PROGRESS' THEN 'IN_PROGRESS'
            ELSE 'TO_DO'
        END
    )::PLAN_TASK_STATE;
$$ LANGUAGE sql IMMUTABLE;

-- Changes are attributed to the MINT system account, as they are calculated rather than user set
CREATE FUNCTION sync_iddoc_questionnaire_plan_task()
RETURNS TRIGGER AS $$
DECLARE
    v_state PLAN_TASK_STATE;
    v_system_account CONSTANT UUID := '00000001-0001-0001-0001-000000000001';
BEGIN
    SELECT iddoc_questionnaire_plan_task_state(NEW.needed, NEW.status, mp.status)
    INTO v_state
    FROM model_plan AS mp
    WHERE mp.id = NEW.model_plan_id;

    UPDATE plan_task
    SET
        state = v_state,
        completed_by = CASE WHEN v_state = 'COMPLETE' THEN COALESCE(NEW.completed_by, v_system_account) END,
        completed_dts = CASE WHEN v_state = 'COMPLETE' THEN COALESCE(NEW.completed_dts, CURRENT_TIMESTAMP) END,
        modified_by = v_system_account,
        modified_dts = CURRENT_TIMESTAMP
    WHERE
        model_plan_id = NEW.model_plan_id
        AND key = 'IDDOC_QUESTIONNAIRE'
        AND state != v_state;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER sync_plan_task_on_iddoc_questionnaire_update
AFTER UPDATE OF needed, status
ON iddoc_questionnaire
FOR EACH ROW
EXECUTE FUNCTION sync_iddoc_questionnaire_plan_task();

-- Recalculate the task when the model status changes. The questionnaire row is updated to itself so
-- that the trigger above applies the same rule. PAUSED and CANCELED say nothing about clearance, so
-- they leave the task as it is.
CREATE FUNCTION sync_iddoc_plan_task_on_model_status()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE iddoc_questionnaire
    SET status = status
    WHERE model_plan_id = NEW.id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER sync_iddoc_plan_task_on_model_status_update
AFTER UPDATE OF status
ON model_plan
FOR EACH ROW
WHEN (OLD.status IS DISTINCT FROM NEW.status AND NEW.status NOT IN ('PAUSED', 'CANCELED'))
EXECUTE FUNCTION sync_iddoc_plan_task_on_model_status();

-- Backfill the task for existing model plans using the same state rule
INSERT INTO plan_task (
    id,
    model_plan_id,
    key,
    state,
    completed_by,
    completed_dts,
    created_by
)
SELECT
    gen_random_uuid() AS id,
    mp.id AS model_plan_id,
    'IDDOC_QUESTIONNAIRE'::PLAN_TASK_KEY AS key,
    iddoc_questionnaire_plan_task_state(q.needed, q.status, mp.status) AS state,
    CASE
        WHEN iddoc_questionnaire_plan_task_state(q.needed, q.status, mp.status) = 'COMPLETE'
            THEN coalesce(q.completed_by, '00000001-0001-0001-0001-000000000001'::UUID)
    END AS completed_by,
    CASE
        WHEN iddoc_questionnaire_plan_task_state(q.needed, q.status, mp.status) = 'COMPLETE'
            THEN coalesce(q.completed_dts, current_timestamp)
    END AS completed_dts,
    '00000001-0001-0001-0001-000000000001'::UUID AS created_by
FROM model_plan AS mp
LEFT JOIN iddoc_questionnaire AS q ON q.model_plan_id = mp.id
WHERE NOT EXISTS (
    SELECT 1
    FROM plan_task AS pt
    WHERE
        pt.model_plan_id = mp.id
        AND pt.key = 'IDDOC_QUESTIONNAIRE'::PLAN_TASK_KEY
);
