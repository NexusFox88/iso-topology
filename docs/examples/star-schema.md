---
title: "Star schema: one sales fact, four dimensions"
sidebarTitle: "Star schema"
description: "An editable order-line star schema with date, product, customer and store dimensions. Includes foreign keys, a runnable SQL dataset and a comparison with a snowflake schema."
---

Start with the grain: **one row in `fact_sales` represents one order line**. Date, product, customer and store describe that sale. The fact holds the measures you aggregate: quantity and net amount.

[Use with your agent](/guides/start-from-gallery#star-schema) · [Editable template](/assets/gallery/star-schema.yaml) · [Full SVG](/assets/cases/star-schema.svg) · [Runnable SQL](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/star-schema.sql)

![Star schema with fact_sales at the center and direct foreign-key references to date, product, customer and store dimensions](/assets/cases/star-schema.svg)

## Read the star

The peach center is the fact table. Each blue dimension is directly reachable from it. Arrows point from a foreign key to the referenced dimension; they describe **many fact rows referencing one dimension row**, not data moving through a pipeline. `PK` and `FK` identify primary and foreign keys.

Product category lives inside `dim_product`. City and region live inside `dim_store`. This keeps the diagram and common reporting joins short. The picture shows selected columns; the SQL also records `order_id` and `line_number` and enforces their combination as unique.

## Run a small reporting query

Load the [SQL example](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/star-schema.sql) into an empty SQLite database. It creates the five tables and two order lines. Then group sales by product category:

```sql
SELECT p.category_name, SUM(f.net_amount) AS sales
FROM fact_sales AS f
JOIN dim_product AS p ON p.product_key = f.product_key
GROUP BY p.category_name;
```

The result is `Stationery | 35`. `net_amount` is already the line amount; do not multiply it by quantity again. This example uses one currency. A real model must define currency conversion and historical dimension handling before treating monetary measures as additive.

## Make the next change

Ask your agent to add a sales-channel dimension while keeping the order-line grain. It should add a unique channel key, the fact's foreign key and a new radial relationship, then update the SQL and verify that the join does not multiply fact rows.

The source uses a top-down view so table names, keys and the radial structure stay easy to read. It remains an editable iso-topology document; the [CLI](/reference/cli) can also export an isometric view.

Compare the same sales facts in the [snowflake schema](/examples/snowflake-schema), where category and geography become separate dimension tables. To show how records arrive and are checked, use the [data pipeline](/examples/data-pipeline). [Back to Gallery](/gallery).
