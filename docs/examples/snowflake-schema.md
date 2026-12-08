---
title: "Snowflake schema: normalize category and geography"
mode: "wide"
sidebarTitle: "Snowflake schema"
description: "An editable snowflake dimensional model using the same order-line facts as the star example. Follow product-to-category and store-to-city-to-region joins with runnable SQL."
---

Keep the same order-line facts and measures as the [star example](/examples/star-schema), but move repeated category and geography attributes into their own dimensions. This is a **snowflake dimensional model**; it does not depend on a particular database vendor.

[Use with your agent](/guides/start-from-gallery#snowflake-schema) · [Editable template](/assets/gallery/snowflake-schema.yaml) · [Full SVG](/assets/cases/snowflake-schema.svg) · [Runnable SQL](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/snowflake-schema.sql)

![Isometric snowflake schema keeps the peach fact and blue dimensions in the same positions as the star, then extends green category and geography branches](/assets/cases/snowflake-schema.svg)

## Follow the extra joins

The fact still references date, product, customer and store. Green tables extend two of those branches:

- `dim_product.category_key` references `dim_category`.
- `dim_store.city_key` references `dim_city`.
- `dim_city.region_key` references `dim_region`.

Every arrow points to a unique referenced key. Category and geography can be maintained in one place, while reports traverse more relationships. Normalization does not automatically make a model faster or smaller overall; the workload and database determine that tradeoff.

## Field reference

The field reference expands the same eight tables and foreign keys. Compare the product and store branches with the star model.

![Logical field reference for the snowflake schema, showing primary and foreign keys](/assets/cases/snowflake-schema-logical.svg)

[Open field reference SVG](/assets/cases/snowflake-schema-logical.svg) · [Editable field reference](/assets/cases/snowflake-schema-logical.json)

## Compare the query with the star

Load the [SQL example](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/snowflake-schema.sql) into a separate empty SQLite database. The fact rows match the star dataset. Category reporting now has an additional join:

```sql
SELECT c.category_name, SUM(f.net_amount) AS sales
FROM fact_sales AS f
JOIN dim_product AS p ON p.product_key = f.product_key
JOIN dim_category AS c ON c.category_key = p.category_key
GROUP BY c.category_name;
```

The result remains `Stationery | 35`. A different total would indicate a changed fact set, a missing relationship or a join that duplicates rows. The example assumes one currency and current dimension attributes; it does not implement slowly changing dimensions.

## Make the next change

Ask your agent to adapt the product hierarchy or store geography, keeping the fact grain unchanged. Have it update both the diagram and SQL, verify foreign keys, and compare totals before and after the additional joins.

The isometric view preserves the star example's five base positions and colors. Green cards extend the normalized branches. Card height provides visual emphasis; it does not encode row counts or query cost. For the compact alternative, return to the [star schema](/examples/star-schema). For processing order and rejected records, see the [data pipeline](/examples/data-pipeline). [Back to Gallery](/gallery).
