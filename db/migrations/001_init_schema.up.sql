CREATE TABLE "users" (
  "id" bigserial PRIMARY KEY,
  "username" varchar UNIQUE NOT NULL,
  "password_hash" varchar NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "bookmarks" (
  "id" bigserial PRIMARY KEY,
  "user_id" bigint NOT NULL,
  "url" varchar NOT NULL,
  "title" varchar NOT NULL,
  "notes" text,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "tags" (
  "id" bigserial PRIMARY KEY,
  "name" varchar UNIQUE NOT NULL
);

CREATE TABLE "bookmark_tags" (
  "bookmark_id" bigint NOT NULL,
  "tag_id" bigint NOT NULL,
  PRIMARY KEY ("bookmark_id", "tag_id")
);

ALTER TABLE "bookmarks" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE;
ALTER TABLE "bookmark_tags" ADD FOREIGN KEY ("bookmark_id") REFERENCES "bookmarks" ("id") ON DELETE CASCADE;
ALTER TABLE "bookmark_tags" ADD FOREIGN KEY ("tag_id") REFERENCES "tags" ("id") ON DELETE CASCADE;

CREATE INDEX ON "bookmarks" ("user_id");
CREATE INDEX ON "tags" ("name");
