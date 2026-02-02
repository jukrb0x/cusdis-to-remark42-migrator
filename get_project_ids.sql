-- Cusdis Project Information Query
-- Run this to get your project IDs for the migration configuration

\echo 'Your Cusdis Projects:'
\echo '====================================================================================================='
\echo ''

SELECT
    id as "Project ID",
    title as "Project Title",
    "ownerId" as "Owner ID",
    created_at::date as "Created Date"
FROM projects
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

\echo ''
\echo '====================================================================================================='
\echo 'Comment Statistics by Project:'
\echo '====================================================================================================='
\echo ''

SELECT
    p.title as "Project",
    p.id as "Project ID",
    COUNT(DISTINCT pg.id) as "Pages",
    COUNT(c.id) as "Total Comments",
    COUNT(c.id) FILTER (WHERE c.approved = true) as "Approved Comments",
    COUNT(c.id) FILTER (WHERE c.approved = false) as "Pending Comments",
    MIN(c.created_at)::date as "First Comment",
    MAX(c.created_at)::date as "Latest Comment"
FROM projects p
LEFT JOIN pages pg ON p.id = pg."projectId"
LEFT JOIN comments c ON pg.id = c."pageId" AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.title
ORDER BY "Total Comments" DESC;

\echo ''
\echo '====================================================================================================='
\echo 'Sample Page URLs (first 10):'
\echo '====================================================================================================='
\echo ''

SELECT
    p.title as "Project",
    pg.url as "Page URL",
    pg.title as "Page Title",
    COUNT(c.id) as "Comments"
FROM projects p
JOIN pages pg ON p.id = pg."projectId"
LEFT JOIN comments c ON pg.id = c."pageId" AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.title, pg.id, pg.url, pg.title
ORDER BY "Comments" DESC
LIMIT 10;

\echo ''
\echo '====================================================================================================='
\echo 'Instructions:'
\echo '====================================================================================================='
\echo ''
\echo '1. Copy the "Project ID" from the first table'
\echo '2. Note the "Project" name to confirm it is the right project'
\echo '3. Check the "Page URL" format - these will be used in Remark42'
\echo '4. Update config.yaml with the Project ID in the url_mapping section'
\echo ''
\echo 'Example config.yaml entry:'
\echo ''
\echo '  url_mapping:'
\echo '    "YOUR-PROJECT-ID-HERE": "https://yourdomain.com"'
\echo ''
\echo '====================================================================================================='
