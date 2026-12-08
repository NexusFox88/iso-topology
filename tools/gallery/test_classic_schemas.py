"""Execute the teaching SQL and verify its relationships match each diagram."""
import json
import sqlite3
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / 'docs/assets/cases'

class ClassicSchemas(unittest.TestCase):
    def test_schema_relationships_and_totals(self):
        totals = []
        for name in ('star-schema', 'snowflake-schema'):
            with self.subTest(schema=name), sqlite3.connect(':memory:') as db:
                db.executescript((ASSETS / (name + '.sql')).read_text())
                scene = json.loads((ASSETS / (name + '.json')).read_text())['nodes']['scene']
                tables = {n['id'] for n in scene['parts']}
                actual = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table'")}
                self.assertEqual(tables, actual)
                fk = {(table, r[2], r[3]) for table in tables for r in db.execute(f'PRAGMA foreign_key_list({table})')}
                arrows = {(e['from'], e['to'], e['label']) for e in scene['connectors']}
                self.assertEqual(arrows, fk)
                self.assertEqual(list(db.execute('PRAGMA foreign_key_check')), [])
                if name == 'star-schema':
                    query = 'SELECT p.category_name, SUM(f.net_amount), COUNT(*) FROM fact_sales f JOIN dim_product p ON p.product_key=f.product_key GROUP BY p.category_name'
                else:
                    query = 'SELECT c.category_name, SUM(f.net_amount), COUNT(*) FROM fact_sales f JOIN dim_product p ON p.product_key=f.product_key JOIN dim_category c ON c.category_key=p.category_key GROUP BY c.category_name'
                result = list(db.execute(query))
                self.assertEqual(result, [('Stationery', 35, 2)])
                totals.append(result)
                with self.assertRaises(sqlite3.IntegrityError):
                    db.execute("INSERT INTO fact_sales SELECT 99,order_id,line_number,date_key,product_key,customer_key,store_key,quantity,net_amount FROM fact_sales WHERE sales_key=1")
                with self.assertRaises(sqlite3.IntegrityError):
                    db.execute('UPDATE fact_sales SET product_key=999 WHERE sales_key=1')
        self.assertEqual(*totals)

    def test_pipeline_rejection_never_bypasses_gate(self):
        scene = json.loads((ASSETS / 'data-pipeline.json').read_text())['nodes']['scene']
        edges = {(e['from'], e['to']) for e in scene['connectors']}
        self.assertEqual(edges, {('events','raw'),('raw','checks'),('checks','curated'),('checks','quarantine'),('curated','dashboard'),('curated','features')})

    def test_report_publication_order_and_view_handoff(self):
        scenes = {n: json.loads((ASSETS / (n+'.json')).read_text())['nodes']['scene'] for n in ('report-generation','report-submit','report-retrieve')}
        build = {(e['from'],e['to']):e['label'] for e in scenes['report-generation']['connectors']}
        self.assertEqual(build[('worker','files')], '1  store PDF')
        self.assertEqual(build[('worker','jobs')], '2  mark ready')
        submit = {(e['from'],e['to']) for e in scenes['report-submit']['connectors']}
        self.assertEqual(submit, {('api','jobs'),('jobs','relay'),('relay','queue')})
        retrieve = {(e['from'],e['to']) for e in scenes['report-retrieve']['connectors']}
        self.assertEqual(retrieve, {('ui','api'),('api','jobs'),('ui','files')})

    def test_isometric_hero_and_field_reference_keep_the_same_model(self):
        models = {}
        for name in ('star-schema', 'snowflake-schema'):
            hero = json.loads((ASSETS / (name + '.json')).read_text())
            reference = json.loads((ASSETS / (name + '-logical.json')).read_text())
            self.assertEqual(hero['canvas']['projection'], 'iso')
            self.assertEqual(reference['canvas']['projection'], 'top')
            a, b = hero['nodes']['scene'], reference['nodes']['scene']
            models[name] = {n['id']: n for n in a['parts']}
            self.assertEqual(set(models[name]), {n['id'] for n in b['parts']})
            relationship = lambda scene: {(e['from'], e['to'], e['label']) for e in scene['connectors']}
            self.assertEqual(relationship(a), relationship(b))
            self.assertTrue(all(n['style']['text']['orient'] == 'screen' for n in a['parts']))
        # A reader can compare normalization without first relearning the layout.
        for key, star in models['star-schema'].items():
            snow = models['snowflake-schema'][key]
            for field in ('offset', 'geom', 'style', 'label'):
                self.assertEqual(star[field], snow[field], (key, field))
