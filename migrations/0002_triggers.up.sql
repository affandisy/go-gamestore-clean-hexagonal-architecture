-- TRIGGER HELPERS: UPSERT counter harian
CREATE OR REPLACE FUNCTION upsert_counter(table_name TEXT, op TEXT, qty NUMERIC)
RETURNS VOID LANGUAGE plpgsql AS $$
DECLARE
    target_table TEXT := format('report_%s_daily', table_name);
    col TEXT;
BEGIN
    IF op = 'created' THEN
        col := 'created_count';
    ELSIF op = 'updated' THEN
        col := 'updated_count';
    ELSIF op = 'deleted' THEN
        col := 'deleted_count';
    ELSE
        RAISE EXCEPTION 'unknown op %', op;
    END IF;

    EXECUTE format($f$
        INSERT INTO %I (day, %I)
        VALUES (CURRENT_DATE, $1)
        ON CONFLICT (day) DO UPDATE
        SET %2$I = %1$I.%2$I + EXCLUDED.%2$I;
    $f$, target_table, col) USING qty;
END;
$$;

-- TRIGGER USERS
CREATE OR REPLACE FUNCTION trg_users_report() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN 
    IF TG_OP = 'INSERT' THEN PERFORM upsert_counter('users', 'created', 1);
    ELSIF TG_OP = 'UPDATE' THEN PERFORM upsert_counter('users', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN PERFORM upsert_counter('users', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'users_report_trg' AND tgrelid = 'users'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER users_report_trg ON users';
    END IF;
END $$;
CREATE TRIGGER users_report_trg AFTER INSERT OR UPDATE OR DELETE ON users
FOR EACH ROW EXECUTE FUNCTION trg_users_report();

-- TRIGGERS CATEGORIES
CREATE OR REPLACE FUNCTION trg_categories_report() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN PERFORM upsert_counter('categories', 'created', 1);
    ELSIF TG_OP = 'UPDATE' THEN PERFORM upsert_counter('categories', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN PERFORM upsert_counter('categories', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'categories_report_trg' AND tgrelid = 'categories'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER categories_report_trg ON categories';
    END IF;
END $$;
CREATE TRIGGER categories_report_trg AFTER INSERT OR UPDATE OR DELETE ON categories
FOR EACH ROW EXECUTE FUNCTION trg_categories_report();

-- TRIGGERS GAMES (+ sold_quantity dari order_items)
CREATE OR REPLACE FUNCTION trg_games_report() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN PERFORM upsert_counter('games', 'created', 1);
    ELSIF TG_OP = 'UPDATE' THEN PERFORM upsert_counter('games', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN PERFORM upsert_counter('games', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'games_report_trg' AND tgrelid = 'games'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER games_report_trg ON games';
    END IF;
END $$;
CREATE TRIGGER games_report_trg AFTER INSERT OR UPDATE OR DELETE ON games
FOR EACH ROW EXECUTE FUNCTION trg_games_report();

-- TRIGGERS ORDERS (+ revenue_total di-trigger payments)
CREATE OR REPLACE FUNCTION trg_orders_report() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN 
    IF TG_OP = 'INSERT' THEN PERFORM upsert_counter('orders', 'created', 1);
    ELSIF TG_OP = 'UPDATE' THEN PERFORM upsert_counter('orders', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN PERFORM upsert_counter('orders', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'orders_report_trg' AND tgrelid = 'orders'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER orders_report_trg ON orders';
    END IF;
END $$;
CREATE TRIGGER orders_report_trg AFTER INSERT OR UPDATE OR DELETE ON orders
FOR EACH ROW EXECUTE FUNCTION trg_orders_report();

-- TRIGGERS ORDER_ITEMS (+ quantity_total dan sold_quantity)
CREATE OR REPLACE FUNCTION trg_order_items_report() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE q INT;
BEGIN 
    IF TG_OP = 'INSERT' THEN
        q := NEW.quantity;
        PERFORM upsert_counter('order_items', 'created', 1);
        EXECUTE $q$
            INSERT INTO report_order_items_daily(day, quantity_total)
            VALUES (CURRENT_DATE, $1)
            ON CONFLICT (day) DO UPDATE SET quantity_total = report_order_items_daily.quantity_total + EXCLUDED.quantity_total
        $q$ USING q;
        EXECUTE $qg$
            INSERT INTO report_games_daily(day, sold_quantity)
            VALUES (CURRENT_DATE, $1)
            ON CONFLICT (day) DO UPDATE SET sold_quantity = report_games_daily.sold_quantity + EXCLUDED.sold_quantity
        $qg$ USING q;
    ELSIF TG_OP = 'UPDATE' THEN
        PERFORM upsert_counter('order_items', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN
        PERFORM upsert_counter('order_items', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'order_items_report_trg' AND tgrelid = 'order_items'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER order_items_report_trg ON order_items';
    END IF;
END $$;
CREATE TRIGGER order_items_report_trg AFTER INSERT OR UPDATE OR DELETE ON order_items
FOR EACH ROW EXECUTE FUNCTION trg_order_items_report();

-- TRIGGER PAYMENTS (+ paid_amount_total & revenue_total)
CREATE OR REPLACE FUNCTION trg_payments_report() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE amt NUMERIC(14,2);
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM upsert_counter('payments','created',1);
        IF NEW.status = 'SUCCESS' THEN
            amt := NEW.amount;
            EXECUTE $qp$
            INSERT INTO report_payments_daily(day, paid_amount_total)
            VALUES (CURRENT_DATE, $1)
            ON CONFLICT (day) DO UPDATE SET paid_amount_total = report_payments_daily.paid_amount_total + EXCLUDED.paid_amount_total
            $qp$ USING amt;

            EXECUTE $qo$
            INSERT INTO report_orders_daily(day, revenue_total)
            VALUES (CURRENT_DATE, $1)
            ON CONFLICT (day) DO UPDATE SET revenue_total = report_orders_daily.revenue_total + EXCLUDED.revenue_total
            $qo$ USING amt;
        END IF;
    ELSIF TG_OP = 'UPDATE' THEN
        PERFORM upsert_counter('payments', 'updated',1);
    ELSIF TG_OP = 'DELETE' THEN
        PERFORM upsert_counter('payments', 'deleted',1);
    END IF;
    RETURN NULL;
END $$;
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'payments_report_trg' AND tgrelid = 'payments'::regclass
    ) THEN
        EXECUTE 'DROP TRIGGER payments_report_trg ON payments';
    END IF;
END $$;
CREATE TRIGGER payments_report_trg AFTER INSERT OR UPDATE OR DELETE ON payments
FOR EACH ROW EXECUTE FUNCTION trg_payments_report();