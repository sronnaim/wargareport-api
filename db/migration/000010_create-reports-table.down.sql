BEGIN;
DROP TABLE reports;
DROP TYPE report_priority;
DROP FUNCTION next_report_id();
DROP TABLE reports_counters;
COMMIT;