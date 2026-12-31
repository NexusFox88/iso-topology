CREATE TABLE tenants(org INTEGER, account INTEGER, PRIMARY KEY(org,account));
CREATE TABLE archived(org INTEGER, account INTEGER, PRIMARY KEY(org,account));
CREATE TABLE payments(id INTEGER PRIMARY KEY, org INTEGER, customer INTEGER,
  FOREIGN KEY(org,customer) REFERENCES tenants(org,account));
