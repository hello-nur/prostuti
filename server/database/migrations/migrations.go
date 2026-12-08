package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_000001_add_profile_to_users_table", Run: addProfileToUsersTable},
	{Name: "2026_12_09_000002_create_catalog_tables", Run: createCatalogTables},
	{Name: "2026_12_09_000003_create_questions_tables", Run: createQuestionsTables},
	{Name: "2026_12_09_000004_create_attempts_tables", Run: createAttemptsTables},
	{Name: "2026_12_09_000005_create_reports_and_ai_tables", Run: createReportsAndAITables},
}
