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
    stock INT NOT NULL CHECK (stock >= 0),
    pegi_rating TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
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
CREATE TABLE IF NOT EXISTS order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    game_id BIGINT NOT NULL REFERENCES games(id) ON DELETE RESTRICT,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(12, 2) NOT NULL CHECK (unit_price >= 0),
    line_total NUMERIC(12, 2) NOT NULL CHECK (line_total >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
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
);

CREATE TABLE IF NOT EXISTS report_games_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    sold_quantity BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS report_orders_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    revenue_total NUMERIC(14, 2) NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS report_order_items_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    quantity_total BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS report_payments_daily (
    day DATE PRIMARY KEY,
    created_count BIGINT NOT NULL DEFAULT 0,
    updated_count BIGINT NOT NULL DEFAULT 0,
    deleted_count BIGINT NOT NULL DEFAULT 0,
    paid_amount_total NUMERIC(14, 2) NOT NULL DEFAULT 0
);

-- SAMPLE DATA

-- Insert Categories
INSERT INTO categories(name, slug, description)
VALUES
  ('Action', 'action', 'Action games'),
  ('RPG', 'rpg', 'Role-playing games'),
  ('Adventure', 'adventure', 'Adventure games'),
  ('Sports', 'sports', 'Sports games'),
  ('Strategy', 'strategy', 'Strategy and simulation games')
ON CONFLICT DO NOTHING;


-- Insert Games (12 total)
INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Galaxy Raider', 299000, 'SKU-GALAXY', c.id, 50, '12'
FROM categories c WHERE slug = 'action'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Mystic Quest', 399000, 'SKU-MYSTIC', c.id, 30, '12'
FROM categories c WHERE slug = 'rpg'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Speed Horizon', 259000, 'SKU-SPEED', c.id, 45, '3'
FROM categories c WHERE slug = 'sports'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Dragon Realms', 499000, 'SKU-DRAGON', c.id, 20, '16'
FROM categories c WHERE slug = 'rpg'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Steel Warfare', 329000, 'SKU-STEEL', c.id, 60, '12'
FROM categories c WHERE slug = 'strategy'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Jungle Escape', 189000, 'SKU-JUNGLE', c.id, 80, '7'
FROM categories c WHERE slug = 'adventure'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Star Odyssey', 459000, 'SKU-STAR', c.id, 35, '12'
FROM categories c WHERE slug = 'action'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Pixel Football', 249000, 'SKU-FOOT', c.id, 70, '3'
FROM categories c WHERE slug = 'sports'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Ancient Tales', 379000, 'SKU-TALES', c.id, 25, '12'
FROM categories c WHERE slug = 'adventure'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Cyber Arena', 429000, 'SKU-CYBER', c.id, 55, '16'
FROM categories c WHERE slug = 'action'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Hero of Light', 399000, 'SKU-HERO', c.id, 40, '12'
FROM categories c WHERE slug = 'rpg'
ON CONFLICT DO NOTHING;

INSERT INTO games(title, price, sku, category_id, stock, pegi_rating)
SELECT 'Battle Chess 3D', 279000, 'SKU-CHESS', c.id, 90, '3'
FROM categories c WHERE slug = 'strategy'
ON CONFLICT DO NOTHING;
