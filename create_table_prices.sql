-- id,name,category,price,create_date

CREATE TABLE IF NOT EXISTS prices (
	id bigint NOT NULL,
	"name" varchar(255) NOT NULL,
	category varchar(255) NOT NULL,
	price numeric(8, 2) NOT NULL, --price money NOT NULL,
	create_date date NOT NULL,
	CONSTRAINT id_pk PRIMARY KEY (id)
);

-- Permissions
-- ALTER TABLE prices OWNER TO validator;
-- GRANT ALL ON TABLE prices TO validator;
