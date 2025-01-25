CREATE OR REPLACE FUNCTION export_table_to_zipfile()
	RETURNS VOID
	SECURITY DEFINER
	LANGUAGE plpgsql
	AS $BODY$
		BEGIN
			EXECUTE format($cmd$ COPY prices TO '/var/tmp/prices.csv' DELIMITER ',' CSV HEADER $cmd$);
		END;
	$BODY$;

	REVOKE ALL ON FUNCTION export_table_to_zipfile() FROM PUBLIC;
	GRANT EXECUTE ON FUNCTION export_table_to_zipfile() TO validator;
    