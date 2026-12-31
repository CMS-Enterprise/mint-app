-- NOTE) Keep the division, model, and contract type filters in sync across these queries.
-- - earliest_matching_submission.sql
-- - requests_over_time_buckets.sql
-- - request_status_funnel.sql
-- - current_backlog_size.sql
SELECT MIN(request.created_dts) AS earliest_submitted_dts
FROM ctat_request AS request
WHERE (
    NOT :apply_division_filter -- this will be `false` if no filter was selected for this category, so this section will automatically pass
    OR CAST(request.cmmi_division AS TEXT) = ANY(CAST(:named_divisions AS TEXT[]))
    OR (
        request.cmmi_division = 'OTHER'
        AND CAST(request.cmmi_group AS TEXT) = ANY(CAST(:other_division_groups AS TEXT[]))
    )
    OR (:include_other_group AND request.cmmi_group = 'OTHER')
)
AND (
    NOT :apply_model_filter -- this will be `false` if no filter was selected for this category, so this section will automatically pass
    OR EXISTS (
        SELECT 1
        FROM ctat_request_model_plan_link AS link
        WHERE
            link.ctat_request_id = request.id
            AND link.model_plan_id = ANY(CAST(:model_ids AS UUID[]))
    )
)
AND (
    NOT :apply_contract_type_filter -- this will be `false` if no filter was selected for this category, so this section will automatically pass
    OR CAST(request.contract_type AS TEXT) = ANY(CAST(:contract_types AS TEXT[]))
);
