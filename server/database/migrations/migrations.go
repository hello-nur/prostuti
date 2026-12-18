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
	{Name: "2026_12_10_000001_add_phone_login_and_two_factor", Run: addPhoneLoginAndTwoFactor},
	{Name: "2026_12_10_000002_create_settings_and_audit_tables", Run: createSettingsAndAuditTables},
	{Name: "2026_12_10_000003_add_sources_and_parts_to_questions", Run: addSourcesAndPartsToQuestions},
	{Name: "2026_12_10_000004_create_bookmarks_and_tutor_tables", Run: createBookmarksAndTutorTables},
	{Name: "2026_12_11_000001_create_students_table", Run: createStudentsTable},
	{Name: "2026_12_16_000001_create_exams_notices_and_results", Run: createExamsNoticesAndResults},
	{Name: "2026_12_17_000001_add_bookmarked_to_ai_requests", Run: addBookmarkedToAiRequests},
	{Name: "2026_12_17_000002_create_ai_batches_table", Run: createAIBatchesTable},
	{Name: "2026_12_18_000001_create_error_events_and_deploys_tables", Run: createErrorEventsAndDeploysTables},
	{Name: "2026_12_18_000002_create_roles_and_permissions", Run: createRolesAndPermissions},
	{Name: "2026_12_19_000001_add_curriculum_to_subjects_and_chapters", Run: addCurriculumToSubjectsAndChapters},
	{Name: "2026_12_19_000002_create_help_and_support_tables", Run: createHelpAndSupportTables},
	{Name: "2026_12_19_000003_add_fair_play_to_exams", Run: addFairPlayToExams},
	{Name: "2026_12_19_000004_create_mock_templates_table", Run: createMockTemplatesTable},
	{Name: "2026_12_20_000001_add_reviewer_tools", Run: addReviewerTools},
	{Name: "2026_12_20_000002_create_concept_cards_table", Run: createConceptCardsTable},
	{Name: "2026_12_20_000003_create_daily_dose_tables", Run: createDailyDoseTables},
	{Name: "2026_12_20_000004_create_review_items_table", Run: createReviewItemsTable},
	{Name: "2026_12_20_000005_create_mastery_table", Run: createMasteryTable},
	{Name: "2026_12_20_000006_add_placement_to_tracks", Run: addPlacementToTracks},
}
