CREATE TABLE "clients" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "users" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "client_id" uuid NOT NULL,
  "name" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "locations" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "client_id" uuid NOT NULL,
  "name" text NOT NULL,
  "address" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "vendors" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "name" text NOT NULL,
  "role" text NOT NULL,
  "contact_number" text,
  "contact_email" text,
  "comment" text,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "tickets" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "location_id" uuid,
  "user_id" uuid,
  "title" text NOT NULL,
  "body" text,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "comments" (
  "id" uuid PRIMARY KEY DEFAULT (gen_random_uuid()),
  "ticket_id" uuid NOT NULL,
  "body" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "location_user" (
  "id" uuid PRIMARY KEY,
  "location_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "location_alias" (
  "id" uuid PRIMARY KEY,
  "location_id" uuid NOT NULL,
  "alias" text NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

CREATE TABLE "location_vendor" (
  "id" uuid PRIMARY KEY,
  "location_id" uuid NOT NULL,
  "vendor_id" uuid NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT (now()),
  "deleted_at" timestamp
);

COMMENT ON COLUMN "locations"."name" IS 'Current name of location. Needs rename transaction on update';

COMMENT ON COLUMN "vendors"."name" IS 'Name of the business / vendor';

COMMENT ON COLUMN "vendors"."role" IS 'What system they manage at the location';

ALTER TABLE "users" ADD FOREIGN KEY ("client_id") REFERENCES "clients" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "locations" ADD FOREIGN KEY ("client_id") REFERENCES "clients" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "tickets" ADD FOREIGN KEY ("location_id") REFERENCES "locations" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "tickets" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "comments" ADD FOREIGN KEY ("ticket_id") REFERENCES "tickets" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_user" ADD FOREIGN KEY ("location_id") REFERENCES "locations" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_user" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_alias" ADD FOREIGN KEY ("location_id") REFERENCES "locations" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_vendor" ADD FOREIGN KEY ("location_id") REFERENCES "locations" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "location_vendor" ADD FOREIGN KEY ("vendor_id") REFERENCES "vendors" ("id") DEFERRABLE INITIALLY IMMEDIATE;

CREATE UNIQUE INDEX ux_location_user_active ON location_user (location_id, user_id) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX ux_location_alias_active ON location_alias (location_id, alias) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX ux_location_vendor_active ON location_vendor (location_id, vendor_id) WHERE deleted_at IS NULL;
