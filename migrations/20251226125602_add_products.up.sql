-- create "products" table
CREATE TABLE "products" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "name" character varying(255) NOT NULL,
  "brand" character varying(255) NOT NULL,
  "country" character varying(255) NOT NULL,
  "price" numeric(65,15) NOT NULL,
  "weight" numeric(65,3) NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_products_deleted_at" to table: "products"
CREATE INDEX "idx_products_deleted_at" ON "products" ("deleted_at");
