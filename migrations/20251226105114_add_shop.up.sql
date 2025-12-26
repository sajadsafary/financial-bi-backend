-- create "shops" table
CREATE TABLE "shops" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "name" character varying(255) NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_shops_deleted_at" to table: "shops"
CREATE INDEX "idx_shops_deleted_at" ON "shops" ("deleted_at");
