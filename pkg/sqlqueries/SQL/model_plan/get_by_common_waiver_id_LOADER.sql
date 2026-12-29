WITH queried_ids AS (
    SELECT UNNEST(CAST(:common_waiver_ids AS UUID[])) AS common_waiver_id
)

SELECT
    waiver.common_waiver_id,
    plan.id,
    plan.model_name,
    plan.abbreviation,
    plan.archived,
    plan.status,
    plan.previous_suggested_phase,
    plan.created_by,
    plan.created_dts,
    plan.modified_by,
    plan.modified_dts
FROM queried_ids AS queried
INNER JOIN waiver
    ON waiver.common_waiver_id = queried.common_waiver_id
INNER JOIN model_plan AS plan
    ON plan.id = waiver.model_plan_id
WHERE
    waiver.will_use_waiver = TRUE
    AND plan.archived = FALSE
ORDER BY LOWER(plan.model_name) ASC, plan.id ASC;
