-- Development data for CTAT dashboard charts. Run after migrations and after
-- creating the BTAL, BTMN, JANE, and ADMI users. Existing model plans are
-- linked to some requests when available. Re-running this script does not
-- duplicate its requests or model links.
--
-- From the repository root: psql -v ON_ERROR_STOP=1 -f scripts/seed_ctat_dashboard_requests.sql

BEGIN;

DO $$
BEGIN
    IF (
        SELECT COUNT(*)
        FROM user_account
        WHERE username IN ('BTAL', 'BTMN', 'JANE', 'ADMI')
    ) != 4 THEN
        RAISE EXCEPTION 'CTAT dashboard seed requires BTAL, BTMN, JANE, and ADMI user accounts';
    END IF;
END;
$$;

CREATE TEMP TABLE ctat_dashboard_seed_rows ON COMMIT DROP AS
WITH seed_clock AS (
    SELECT NOW() AS seed_at
),

requesters AS (
    SELECT
        id,
        ROW_NUMBER() OVER (ORDER BY username) - 1 AS ordinal,
        COUNT(*) OVER () AS requester_count
    FROM user_account
    WHERE username IN ('BTAL', 'BTMN', 'JANE')
),

group_divisions (ordinal, cmmi_group, cmmi_division) AS (
    VALUES
    (0, 'BSG', 'BSG_DBOM'),
    (1, 'LDG', 'LDG_DAN'),
    (2, 'PCMG', 'PCMG_DPM'),
    (3, 'PPG', 'PPG_DDA'),
    (4, 'RREG', 'RREG_DHSR'),
    (5, 'SCMG', 'SCMG_DHPI'),
    (6, 'SPHG', 'SPHG_DMPM'),
    (7, 'BSG', 'OTHER'),
    (8, 'PPG', 'OTHER'),
    (9, 'OTHER', NULL)
)

SELECT
    MD5('mint-ctat-dashboard-sql-seed-v1:' || series.index)::UUID AS id,
    series.index,
    requester.id AS requester_id,
    admin.id AS admin_id,
    group_divisions.cmmi_group,
    group_divisions.cmmi_division,
    (ARRAY[
        'COST_PLUS_FIXED_FEE',
        'COST_REIMBURSEMENT',
        'FIRM_FIXED_PRICE',
        'INCENTIVE_CONTRACT',
        'TIME_AND_MATERIALS',
        'OTHER'
    ])[1 + ((series.index * 5 + series.index / 6) % 6)] AS contract_type,
    CASE
        WHEN series.index >= 496
            THEN
                (ARRAY['NEW', 'ASSIGNED', 'IN_PROGRESS', 'CLOSED'])[series.index - 495]
        WHEN (series.index * 7 + series.index / 10) % 10 < 4 THEN 'NEW'
        WHEN (series.index * 7 + series.index / 10) % 10 < 7 THEN 'ASSIGNED'
        WHEN (series.index * 7 + series.index / 10) % 10 < 9 THEN 'IN_PROGRESS'
        ELSE 'CLOSED'
    END AS status,
    seed_clock.seed_at,
    seed_clock.seed_at - INTERVAL '2 years'
    + (
        (seed_clock.seed_at - INTERVAL '1 minute')
        - (seed_clock.seed_at - INTERVAL '2 years')
    )
    * (series.index::DOUBLE PRECISION / 499) AS submitted_at
FROM GENERATE_SERIES(0, 499) AS series(index)
CROSS JOIN seed_clock
CROSS JOIN (SELECT id FROM user_account WHERE username = 'ADMI') AS admin
JOIN requesters AS requester
    ON requester.ordinal = series.index % requester.requester_count
JOIN group_divisions
    ON group_divisions.ordinal = (series.index * 3 + series.index / 10) % 10;

INSERT INTO
ctat_request (
    id,
    requester,
    status,
    assigned_admin,
    admin_assigned_dts,
    completed_by,
    completed_dts,
    cmmi_group,
    cmmi_group_other,
    cmmi_division,
    cmmi_division_other,
    contract_type,
    contract_type_other,
    type_of_help_needed,
    describe_help_needed,
    request_urgency,
    date_assistance_needed_by,
    created_by,
    created_dts,
    modified_by,
    modified_dts
)
SELECT
    seed.id,
    seed.requester_id AS requester,
    seed.status::CTAT_STATUS AS status,
    CASE WHEN seed.status != 'NEW' THEN seed.admin_id END AS assigned_admin,
    CASE
        WHEN seed.status != 'NEW'
            THEN seed.submitted_at + (seed.seed_at - seed.submitted_at) / 3
    END AS admin_assigned_dts,
    CASE WHEN seed.status = 'CLOSED' THEN seed.admin_id END AS completed_by,
    CASE
        WHEN seed.status = 'CLOSED'
            THEN seed.submitted_at + (seed.seed_at - seed.submitted_at) * 2 / 3
    END AS completed_dts,
    seed.cmmi_group::CTAT_CMMI_GROUP_OPTION AS cmmi_group,
    CASE WHEN seed.cmmi_group = 'OTHER' THEN 'Cross-CMMI seed group' END AS cmmi_group_other,
    seed.cmmi_division::CTAT_CMMI_DIVISION_OPTION AS cmmi_division,
    CASE
        WHEN seed.cmmi_division = 'OTHER'
            THEN 'Other ' || seed.cmmi_group || ' seed division'
    END AS cmmi_division_other,
    seed.contract_type::CTAT_CONTRACT_TYPE AS contract_type,
    CASE WHEN seed.contract_type = 'OTHER' THEN 'Other seed contract type' END AS contract_type_other,
    ARRAY['GUIDANCE_ON_MARKET_RESEARCH']::CTAT_HELP_NEEDED_TYPE[] AS type_of_help_needed,
    'Dashboard SQL seed request ' || (seed.index + 1)
    || ' for reviewing CTAT submission trends.' AS describe_help_needed,
    'MEDIUM'::CTAT_REQUEST_URGENCY AS request_urgency,
    seed.submitted_at + (14 + seed.index % 21) * INTERVAL '1 day' AS date_assistance_needed_by,
    seed.requester_id AS created_by,
    seed.submitted_at AS created_dts,
    CASE WHEN seed.status != 'NEW' THEN seed.admin_id END AS modified_by,
    CASE
        WHEN seed.status = 'CLOSED'
            THEN seed.submitted_at + (seed.seed_at - seed.submitted_at) * 2 / 3
        WHEN seed.status != 'NEW'
            THEN seed.submitted_at + (seed.seed_at - seed.submitted_at) / 3
    END AS modified_dts
FROM ctat_dashboard_seed_rows AS seed
WHERE TRUE
ON CONFLICT (id) DO NOTHING;

WITH models AS (
    SELECT
        id,
        ROW_NUMBER() OVER (ORDER BY id) - 1 AS ordinal,
        COUNT(*) OVER () AS model_count
    FROM (
        SELECT id
        FROM model_plan
        WHERE NOT archived
        ORDER BY id
        LIMIT 5
    ) AS selected_models
),

links AS (
    SELECT seed.id AS request_id, seed.requester_id, model.id AS model_id
    FROM ctat_dashboard_seed_rows AS seed
    JOIN models AS model ON model.ordinal = seed.index % model.model_count
    WHERE seed.index % 4 != 0

    UNION ALL

    SELECT seed.id AS request_id, seed.requester_id, model.id AS model_id
    FROM ctat_dashboard_seed_rows AS seed
    JOIN models AS model ON model.ordinal = (seed.index + 1) % model.model_count
    WHERE seed.index % 7 = 0
)

INSERT INTO
ctat_request_model_plan_link (
    id,
    model_plan_id,
    ctat_request_id,
    created_by
)
SELECT
    GEN_RANDOM_UUID() AS id,
    links.model_id AS model_plan_id,
    links.request_id AS ctat_request_id,
    links.requester_id AS created_by
FROM links
WHERE TRUE
ON CONFLICT (ctat_request_id, model_plan_id) DO NOTHING;

SELECT
    COUNT(*) AS seeded_requests,
    MIN(request.created_dts) AS earliest_submission,
    MAX(request.created_dts) AS latest_submission
FROM ctat_request AS request
JOIN ctat_dashboard_seed_rows AS seed ON seed.id = request.id;

COMMIT;
