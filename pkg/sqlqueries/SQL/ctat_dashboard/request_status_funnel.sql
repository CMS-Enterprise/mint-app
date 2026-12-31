-- NOTE) Keep the division, model, and contract type filters in sync across these queries.
-- - earliest_matching_submission.sql
-- - requests_over_time_buckets.sql
-- - request_status_funnel.sql
-- - current_backlog_size.sql
-- start_at is NULL for ALL_TIME.
WITH filtered_requests AS (
    SELECT
        request.status,
        request.created_dts
    FROM ctat_request AS request
    WHERE (
        NOT :apply_division_filter
        OR CAST(request.cmmi_division AS TEXT) = ANY(CAST(:named_divisions AS TEXT[]))
        OR (
            request.cmmi_division = 'OTHER'
            AND CAST(request.cmmi_group AS TEXT) = ANY(CAST(:other_division_groups AS TEXT[]))
        )
        OR (:include_other_group AND request.cmmi_group = 'OTHER')
    )
    AND (
        NOT :apply_model_filter
        OR EXISTS (
            SELECT 1
            FROM ctat_request_model_plan_link AS link
            WHERE
                link.ctat_request_id = request.id
                AND link.model_plan_id = ANY(CAST(:model_ids AS UUID[]))
        )
    )
    AND (
        NOT :apply_contract_type_filter
        OR CAST(request.contract_type AS TEXT) = ANY(CAST(:contract_types AS TEXT[]))
    )
    AND (
        CAST(:start_at AS TIMESTAMPTZ) IS NULL
        OR request.created_dts >= CAST(:start_at AS TIMESTAMPTZ)
    )
    AND request.created_dts < NOW()
)

SELECT
    COALESCE(CAST(:start_at AS TIMESTAMPTZ), MIN(created_dts)) AS period_start_date,
    NOW() AS period_end_date,
    CAST(COUNT(*) AS INTEGER) AS new_count,
    CAST(COUNT(*) FILTER (WHERE status IN ('ASSIGNED', 'IN_PROGRESS', 'CLOSED')) AS INTEGER) AS assigned_count,
    CAST(COUNT(*) FILTER (WHERE status IN ('IN_PROGRESS', 'CLOSED')) AS INTEGER) AS in_progress_count,
    CAST(COUNT(*) FILTER (WHERE status = 'CLOSED') AS INTEGER) AS closed_count
FROM filtered_requests;
