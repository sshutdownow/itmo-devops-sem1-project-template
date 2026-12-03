-- drop table prices cascade;
CREATE TABLE IF NOT EXISTS prices (
	id bigserial NOT NULL PRIMARY key,
	"name" varchar(255) NOT NULL CHECK ("name" <> ''),
	category varchar(255) NOT NULL CHECK (category <> ''),
	price numeric(8, 2) NOT NULL CHECK (price >= 0.00),
	create_date date NOT NULL,
	constraint c_no_duplicates UNIQUE ("name", category, price)
);

CREATE OR replace VIEW v_total as
	SELECT count(distinct category) as total_categories, -- total_categories — общее количество категорий.
	sum(price) as total_price from prices; -- total_price — суммарная стоимость всех объектов в базе данных.

CREATE TABLE IF NOT EXISTS price_cachefile (
	id INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
	op varchar(12),
	changed TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
	cache_filename varchar(255) DEFAULT NULL, -- NULL означает, что zip-файл для этого состояния не создан
	is_valid boolean GENERATED ALWAYS AS (cache_filename IS NOT NULL) STORED
);

-- Инициализация
INSERT INTO price_cachefile (id, op)
	VALUES (1, 'INIT') ON CONFLICT (id) DO NOTHING;

CREATE OR REPLACE VIEW v_price_cachefile AS
	SELECT
		is_valid,
		cache_filename,
		changed
	FROM price_cachefile
	WHERE id = 1;


-- DROP FUNCTION IF exists reset_prices_state() CASCADE;
CREATE OR REPLACE FUNCTION reset_prices_state()
RETURNS TRIGGER AS $$
BEGIN
	UPDATE price_cachefile
	SET
		op = TG_OP,
		changed = CURRENT_TIMESTAMP,
		cache_filename = NULL
	WHERE id = 1;
	RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_prices_changed ON prices;
CREATE TRIGGER trg_prices_changed
	AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON prices
	FOR EACH STATEMENT
	EXECUTE FUNCTION reset_prices_state();

-- Permissions
-- ALTER TABLE prices OWNER TO validator;
-- GRANT ALL ON TABLE prices TO validator;


/*
insert into prices(id,name,category,price,create_date) values
(1,'iPhone 13','Electronics', 799.99,'2024-01-01'),
(21,'iPhone 13','Electronics',799.99,'2024-01-01'),
(1000,'iPhone 13','Electronics',799.99,'2024-01-01'),
(100,'iPhone 13','Electronics',799.99,'2024-01-01'),
(10,'iPhone 13','Electronics',799.99,'2024-01-01'),
(2,'Nike Air Max','Shoes',129.99,'2024-01-02'),
(3,'Coffee Maker','Appliances',59.99,'2024-01-03'),
(4,'Python Book','Books',45.50,'2024-01-15'),
(5,'Gaming Mouse','Electronics',89.99,'2024-01-20'),
(6,'Smart Watch','Electronics',299.99,'2024-01-25'),
(7,'Desk Lamp','Home',34.99,'2024-01-30'),
(8,'Bluetooth Speaker','Electronics',79.99,'2024-01-31')
ON conflict do nothing;
*/