BEGIN;
ALTER TABLE payments RENAME TO old_payments;
CREATE TABLE payments(id INTEGER PRIMARY KEY, org INTEGER, customer INTEGER,
  FOREIGN KEY(org,customer) REFERENCES archived(org,account) ON DELETE RESTRICT);
INSERT INTO payments SELECT * FROM old_payments;
DROP TABLE old_payments;
COMMIT;
