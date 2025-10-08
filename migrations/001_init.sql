-- Extension untuk email case-insensitive
CREATE EXTENSION IF NOT EXISTS citext;

-- ENUM Status
DO $$ BEGIN 
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'order_status') THEN
        CREATE TYPE order_status AS ENUM('PENDING', 'PAID', 'CANCELLED');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_status') THEN
        CREATE TYPE payment_status AS ENUM('PENDING', 'SUCCESS', 'FAILED');
    END IF;
END $$;

-- USERS
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email CITEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- CATEGORIES
CREATE TABLE IF NOT EXISTS categories (
    id BIGSERIAL PRIMARY KEY, 
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- GAMES (Produk)
CREATE TABLE IF NOT EXISTS games (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    sku TEXT NOT NULL UNIQUE,
    category_id BIGINT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    stock INT NOT NULL CHECK (stock >=0),
    pegi_rating TEXT
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)
CREATE INDEX IF NOT EXISTS idx_games_category_id ON games(category_id);

-- ORDERS
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status order_status NOT NULL DEFAULT 'PENDING',
    total_amount NUMERIC(12,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);

-- ORDER_ITEMS
CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    game_id BIGINT NOT NULL REFERENCES games(id) ON DELETE RESTRICT,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(12, 2) NOT NULL CHECK (unit_price >= 0),
    line_total NUMERIC(12, 2) NOT NULL CHECK (line_total >= 0)
);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_game_id ON order_items(game_id);

-- PAYMENTS
CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    method TEXT NOT NULL,
    status payment_status NOT NULL DEFAULT 'PENDING',
    amount NUMERIC(12, 2) NOT NULL CHECK (amount >= 0),
    reference TEXT,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);

-- REPORT TABLES + UNIQUE UNTUK UPSERT
CREATE TABLE IF NOT EXISTS report_users_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS report_categories_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0
)

CREATE TABLE IF NOT EXISTS report_games_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    sold_quantity BIGINT NOT NULL DEFAULT 0
)

CREATE TABLE IF NOT EXISTS report_orders_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    revenue_total NUMERIC(14, 2) NOT NULL DEFAULT 0
)

CREATE TABLE IF NOT EXISTS report_order_items_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    quantity_total BIGINT NOT NULL DEFAULT 0
)

CREATE TABLE IF NOT EXISTS report_payments_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    paid_amount_total NUMERIC(14, 2) NOT NULL DEFAULT 0
)

-- TRIGGER HELPERS: UPSERT counter harian
CREATE OR REPLACE FUNCTION upsert_counter(table_name TEXT, op TEXT, qty NUMERIC)
RETURNS VOID LANGUAGE plpgsql AS $$
DECLARE
    target_table TEXT := format('report_%s_daily', table_name);
    col TEXT;
BEGIN
    IF op = 'created' THEN col := 'created_count';
    ELSIF op = 'updated' THEN col := 'updated_count';
    ELSIF op = 'deleted' THEN col := 'deleted_count';
    ELSE RAISE EXCEPTION 'unknown op %', op;
    END IF;

    EXECUTE format($f$
        INSERT INTO %I (day, %I)
        VALUES (CURRENT_DATE, $1)
        ON CONFLICT (day) DO UPDATE SET %I = %I + EXCLUDED.%I
    $f$, target_table, col, col, col, col) USING qty;
END $$;

-- TRIGGER USERS
CREATE OR REPLACE FUNCTION trg_users_report() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN 
    IF TG_OP = 'INSERT' THEN PERFORM upsert_counter('users', 'created', 1);
    ELSIF TG_OP = 'UPDATE' THEN PERFORM upsert_counter('users', 'updated', 1);
    ELSIF TG_OP = 'DELETE' THEN PERFORM upsert_counter('users', 'deleted', 1);
    END IF;
    RETURN NULL;
END $$;
DROP TRIGGER IF EXISTS users_report_trg ON users;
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
DROP TRIGGER IF EXISTS categories_report_trg ON categories;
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
DROP TRIGGER IF EXISTS games_report_trg ON games;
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
DROP TRIGGER IF EXISTS orders_report_trg ON orders;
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
DROP TRIGGER IF EXISTS order_items_report_trg ON order_items;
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
DROP TRIGGER IF EXISTS payments_report_trg ON payments;
CREATE TRIGGER payments_report_trg AFTER INSERT OR UPDATE OR DELETE ON payments
FOR EACH ROW EXECUTE FUNCTION trg_payments_report();

-- SAMPLE DATA
INSERT INTO categories(name, slug, description) VALUES
('Action','action','Action games'),
('RPG','rpg','Role-playing games')
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Galaxy Raider', 299000, 'SKU-GALAXY', c.id, 50, '12'
FROM categories c WHERE slug='action' ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Mystic Quest', 399000, 'SKU-MYSTIC', c.id, 30, '12'
FROM categories c WHERE slug='rpg' ON CONFLICT DO NOTHING;