-- id,name,category,price,create_date

CREATE TABLE IF NOT EXISTS prices (
	id bigint NOT NULL,
	"name" varchar(255) NOT NULL CHECK ("name" <> ''),
	category varchar(255) NOT NULL CHECK (category <> ''),
	price numeric(8, 2) NOT NULL CHECK (price >= 0.00),
	create_date date NOT NULL,
	CONSTRAINT id_pk PRIMARY KEY (id)
);

-- Permissions
-- ALTER TABLE prices OWNER TO validator;
-- GRANT ALL ON TABLE prices TO validator;

CREATE OR replace VIEW  v_total as
select count(id) as total_items, count(distinct category) as total_categories, sum(price) as total_price from prices;

-- total_items — общее количество добавленных элементов.
-- total_categories — общее количество категорий.
-- total_price — суммарная стоимость всех объектов в базе данных.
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

CREATE TABLE IF NOT EXISTS import_files (
	bigserial NOT NULL,
	filename varchar(255) NOT NULL DEFAULT 'data.csv',
	create_ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS export_files (
	bigserial NOT NULL,
	filename varchar(255) NOT NULL,
	create_ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);


CREATE EXTENSION file_fdw;
CREATE SERVER csvfdw FOREIGN DATA WRAPPER file_fdw;

CREATE FOREIGN TABLE IF NOT EXISTS csvexp (
	id bigint NOT NULL,
	"name" varchar(255) NOT NULL,
	category varchar(255) NOT NULL,
	price numeric(8, 2) NOT NULL,
	create_date date NOT NULL
)
SERVER csvfdw
OPTIONS (filename '/var/tmp/dataexp.csv', format 'csv', header 'true', delimiter ',');

CREATE FOREIGN TABLE IF NOT EXISTS csvimp (
	id bigint NOT NULL,
	"name" varchar(255) NOT NULL,
	category varchar(255) NOT NULL,
	price numeric(8, 2) NOT NULL,
	create_date date NOT NULL
)
SERVER csvfdw
OPTIONS (filename '/var/tmp/data.csv', format 'csv', header 'true', delimiter ',');
-- ALTER FOREIGN TABLE staging.aircraft OPTIONS ( SET filename 'C:/fdw_data/aircraft.txt' );

copy prices from program '/usr/bin/unzip -p ./sample_data.zip' CSV HEADER delimiter ',';
copy prices from './sample_data/data.csv' CSV HEADER delimiter ',';
*/