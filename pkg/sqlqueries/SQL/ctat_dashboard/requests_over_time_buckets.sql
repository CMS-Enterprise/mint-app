-- NOTE) Keep the division, model, and contract type filters in sync across these queries.
-- - earliest_matching_submission.sql
-- - requests_over_time_buckets.sql
-- - request_status_funnel.sql
-- - current_backlog_size.sql
-- start_at is NULL for ALL_TIME.
WITH params AS (
    SELECT
        CAST(:granularity AS TEXT) AS granularity,
        -- PostgreSQL weeks start Monday. Shift one day before truncating to start them Sunday.
        CASE
            WHEN CAST(:granularity AS TEXT) = 'WEEK'
                THEN INTERVAL '1 day'
            ELSE INTERVAL '0 day'
        END AS week_shift
),

filtered_requests AS (
    SELECT request.created_dts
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
),

bounds AS (
    SELECT MIN(created_dts) AS first_submitted_dts
    FROM filtered_requests
),

periods AS (
    SELECT series.period_local
    FROM bounds
    CROSS JOIN params
    CROSS JOIN
        LATERAL GENERATE_SERIES(
            DATE_TRUNC(
                LOWER(params.granularity),
                (
                    COALESCE(CAST(:start_at AS TIMESTAMPTZ), bounds.first_submitted_dts)
                    AT TIME ZONE 'America/New_York'
                ) + params.week_shift
            ) - params.week_shift,
            DATE_TRUNC(
                LOWER(params.granularity),
                (NOW() AT TIME ZONE 'America/New_York') + params.week_shift
            ) - params.week_shift,
            CASE params.granularity
                WHEN 'DAY' THEN INTERVAL '1 day'
                WHEN 'WEEK' THEN INTERVAL '1 week'
                WHEN 'MONTH' THEN INTERVAL '1 month'
                WHEN 'YEAR' THEN INTERVAL '1 year'
            END
        ) AS series(period_local)
    WHERE bounds.first_submitted_dts IS NOT NULL
),

counts AS (
    SELECT
        DATE_TRUNC(
            LOWER(params.granularity),
            (created_dts AT TIME ZONE 'America/New_York') + params.week_shift
        ) - params.week_shift AS period_local,
        COUNT(*) AS request_count
    FROM filtered_requests
    CROSS JOIN params
    GROUP BY period_local
)

SELECT
    periods.period_local AT TIME ZONE 'America/New_York' AS period_start_date,
    CAST(COALESCE(counts.request_count, 0) AS INTEGER) AS count
FROM periods
LEFT JOIN counts ON counts.period_local = periods.period_local
ORDER BY periods.period_local;
