-- SQLite teaching dataset; one fact per order line.
PRAGMA foreign_keys = ON;
CREATE TABLE dim_date (date_key INTEGER PRIMARY KEY, calendar_date TEXT NOT NULL, month INTEGER NOT NULL, year INTEGER NOT NULL);
CREATE TABLE dim_customer (customer_key INTEGER PRIMARY KEY, customer_name TEXT NOT NULL, segment TEXT NOT NULL);
CREATE TABLE dim_product (product_key INTEGER PRIMARY KEY, product_name TEXT NOT NULL, category_name TEXT NOT NULL);
CREATE TABLE dim_store (store_key INTEGER PRIMARY KEY, store_name TEXT NOT NULL, city_name TEXT NOT NULL, region_name TEXT NOT NULL);
INSERT INTO dim_product VALUES (10, 'Planner', 'Stationery'), (11, 'Pen', 'Stationery');
INSERT INTO dim_store VALUES (100, 'Market store', 'Paris', 'Europe');
CREATE TABLE fact_sales (
  sales_key INTEGER PRIMARY KEY,
  order_id TEXT NOT NULL,
  line_number INTEGER NOT NULL,
  date_key INTEGER NOT NULL REFERENCES dim_date(date_key),
  product_key INTEGER NOT NULL REFERENCES dim_product(product_key),
  customer_key INTEGER NOT NULL REFERENCES dim_customer(customer_key),
  store_key INTEGER NOT NULL REFERENCES dim_store(store_key),
  quantity INTEGER NOT NULL,
  net_amount NUMERIC NOT NULL,
  UNIQUE (order_id, line_number)
);
INSERT INTO dim_date VALUES (1, '2026-12-01', 12, 2026);
INSERT INTO dim_customer VALUES (42, 'Ada', 'Consumer');
INSERT INTO fact_sales VALUES (1, 'order_A', 1, 1, 10, 42, 100, 2, 20.00), (2, 'order_A', 2, 1, 11, 42, 100, 1, 15.00);
