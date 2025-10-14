-- =========================
-- DROP TABLES (reverse order)
-- =========================

DROP TABLE IF EXISTS payments CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS games CASCADE;
DROP TABLE IF EXISTS categories CASCADE;

-- =========================
-- DROP VIEWS
-- =========================
DROP VIEW IF EXISTS v_best_selling_games;
DROP VIEW IF EXISTS v_total_revenue;
DROP VIEW IF EXISTS v_orders_report;
DROP VIEW IF EXISTS v_payments_report;