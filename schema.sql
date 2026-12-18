CREATE TABLE "locations" (
  "uuid" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" text NOT NULL,
  "address" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now())
);

CREATE TABLE "location_aliases" (
  "location_uuid" uuid NOT NULL,
  "alias" text NOT NULL,
  PRIMARY KEY ("location_uuid", "alias")
);

CREATE TABLE "vendors" (
  "uuid" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" text NOT NULL,
  "role" text NOT NULL,
  "contact_number" text,
  "contact_email" text,
  "comment" text
);

CREATE TABLE "location_vendor" (
  "location_uuid" uuid NOT NULL,
  "vendor_uuid" uuid NOT NULL,
  PRIMARY KEY ("location_uuid", "vendor_uuid")
);

COMMENT ON COLUMN "locations"."name" IS 'Current name of location. Needs rename transaction on update';

COMMENT ON COLUMN "vendors"."name" IS 'Name of the business / vendor';

COMMENT ON COLUMN "vendors"."role" IS 'What system they manage at the location';

ALTER TABLE "location_aliases" ADD FOREIGN KEY ("location_uuid") REFERENCES "locations" ("uuid") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_vendor" ADD FOREIGN KEY ("location_uuid") REFERENCES "locations" ("uuid") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_vendor" ADD FOREIGN KEY ("vendor_uuid") REFERENCES "vendors" ("uuid") DEFERRABLE INITIALLY IMMEDIATE;
