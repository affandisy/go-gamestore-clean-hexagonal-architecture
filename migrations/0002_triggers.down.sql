-- =========================
-- DROP TRIGGERS AND FUNCTIONS
-- =========================

DO $$
BEGIN
    -- Drop triggers safely if they exist
    IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'categories_report_trg') THEN
        DROP TRIGGER categories_report_trg ON categories;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'games_report_trg') THEN
        DROP TRIGGER games_report_trg ON games;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'customers_report_trg') THEN
        DROP TRIGGER customers_report_trg ON customers;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'orders_report_trg') THEN
        DROP TRIGGER orders_report_trg ON orders;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'payments_report_trg') THEN
        DROP TRIGGER payments_report_trg ON payments;
    END IF;
END $$;

-- Drop trigger functions if they exist
DROP FUNCTION IF EXISTS trg_categories_report() CASCADE;
DROP FUNCTION IF EXISTS trg_games_report() CASCADE;
DROP FUNCTION IF EXISTS trg_customers_report() CASCADE;
DROP FUNCTION IF EXISTS trg_orders_report() CASCADE;
DROP FUNCTION IF EXISTS trg_payments_report() CASCADE;
DROP FUNCTION IF EXISTS upsert_counter() CASCADE;