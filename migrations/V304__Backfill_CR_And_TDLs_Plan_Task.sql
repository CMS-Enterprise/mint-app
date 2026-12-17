-- Backfill the CR_AND_TDLS task for model plans created before this task existed.
-- It is current only when Medicare Fee-for-Service is selected in key characteristics.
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
    'CR_AND_TDLS'::PLAN_TASK_KEY AS key,
    (
        CASE
            WHEN EXISTS (
                SELECT 1
                FROM plan_general_characteristics AS gc
                WHERE
                    gc.model_plan_id = mp.id
                    AND 'MEDICARE_FFS_MODEL'::KEY_CHARACTERISTIC = ANY(gc.key_characteristics)
            ) THEN 'TO_DO'
            ELSE 'NOT_NEEDED'
        END
    )::PLAN_TASK_STATE AS state,
    '00000001-0001-0001-0001-000000000001'::UUID AS created_by
FROM model_plan AS mp
WHERE NOT EXISTS (
    SELECT 1
    FROM plan_task AS pt
    WHERE
        pt.model_plan_id = mp.id
        AND pt.key = 'CR_AND_TDLS'::PLAN_TASK_KEY
);
