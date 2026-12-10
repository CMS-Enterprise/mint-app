-- Backfill the REVIEW_RREG task for model plans created before this task existed. A plan whose
-- TWO_PAGER task is already COMPLETE starts REVIEW_RREG at TO_DO (already activated); all other plans
-- start at UPCOMING, matching the trigger in PlanTaskMarkComplete that activates REVIEW_RREG once
-- TWO_PAGER is marked complete.
INSERT INTO plan_task (
    id,
    model_plan_id,
    key,
    state,
    created_by
)
SELECT
    GEN_RANDOM_UUID() AS id,
    mp.id AS model_plan_id,
    'REVIEW_RREG'::PLAN_TASK_KEY AS key,
    (
        CASE
            WHEN EXISTS (
                SELECT 1
                FROM plan_task pt
                WHERE
                    pt.model_plan_id = mp.id
                    AND pt.key = 'TWO_PAGER'::PLAN_TASK_KEY
                    AND pt.state = 'COMPLETE'::PLAN_TASK_STATE
            ) THEN 'TO_DO'
            ELSE 'UPCOMING'
        END
    )::PLAN_TASK_STATE AS state,
    '00000001-0001-0001-0001-000000000001'::UUID AS created_by
FROM model_plan mp
WHERE NOT EXISTS (
    SELECT 1
    FROM plan_task pt
    WHERE
        pt.model_plan_id = mp.id
        AND pt.key = 'REVIEW_RREG'::PLAN_TASK_KEY
);
