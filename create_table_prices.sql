-- drop table prices cascade;
CREATE TABLE IF NOT EXISTS prices (
	id bigserial NOT NULL PRIMARY key,
	"name" varchar(255) NOT NULL CHECK ("name" <> ''),
	category varchar(255) NOT NULL CHECK (category <> ''),
	price numeric(8, 2) NOT NULL CHECK (price >= 0.00),
	create_date date NOT NULL,
	constraint c_no_duplicates UNIQUE ("name", category, price)
);

CREATE OR replace VIEW  v_total as
	SELECT count(distinct category) as total_categories, sum(price) as total_price from prices;
-- total_categories — общее количество категорий.
-- total_price — суммарная стоимость всех объектов в базе данных.

CREATE TABLE IF NOT EXISTS price_cachefile (
	id bigserial NOT NULL PRIMARY key,
	is_valid bool NOT NULL DEFAULT false,
	op varchar(255),
	changed TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE OR replace VIEW  v_price_cachefile as
	select is_valid from price_cachefile order by id desc limit 1;

-- DROP FUNCTION IF exists price_reset_chachefile() CASCADE;
CREATE OR REPLACE FUNCTION price_reset_chachefile() RETURNS TRIGGER AS $$
  BEGIN
	INSERT INTO price_cachefile(is_valid,op) VALUES (false,TG_OP);
    RETURN NEW;
  END;
$$ LANGUAGE plpgsql;

-- DROP TRIGGER IF exists trg_price_changed on prices; 
CREATE constraint TRIGGER trg_price_changed
	AFTER INSERT OR UPDATE OR DELETE ON
    prices
    DEFERRABLE initially deferred
    FOR EACH ROW EXECUTE PROCEDURE price_reset_chachefile();

-- DROP TRIGGER IF exists trg_price_truncate on prices; 
CREATE TRIGGER trg_price_truncated
	BEFORE TRUNCATE ON
    prices
    FOR each STATEMENT EXECUTE PROCEDURE price_reset_chachefile();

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