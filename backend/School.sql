-- Adiciona DROP TABLE IF EXISTS para garantir que as tabelas sejam recriadas do zero
-- A ordem é importante para evitar problemas de dependência de chave estrangeira ao dropar
DROP TABLE IF EXISTS "user_test_history" CASCADE; -- Nova tabela de junção
DROP TABLE IF EXISTS "tests" CASCADE;
DROP TABLE IF EXISTS "quest" CASCADE;
DROP TABLE IF EXISTS "history_tests" CASCADE;
DROP TABLE IF EXISTS "school_subjects" CASCADE;
DROP TABLE IF EXISTS "users" CASCADE;


CREATE TABLE "users" (
  "id" varchar PRIMARY KEY,
  "name" varchar(25) NOT NULL,
  "email" varchar(35) NOT NULL UNIQUE,
  "password" varchar(64) NOT NULL,
  "date_birth" date NOT NULL,
  "role" varchar NOT NULL
  -- A coluna "tests_results" foi removida daqui, pois será tratada por uma tabela de junção
);

CREATE TABLE "school_subjects" (
  "id" integer PRIMARY KEY,
  "name" varchar(100) NOT NULL
);

CREATE TABLE "history_tests" (
  "id" integer PRIMARY KEY,
  "test_id" varchar NOT NULL, -- Renomeado de "test" para "test_id" e tipo alterado para varchar
  "result" float NOT NULL
);

CREATE TABLE "quest" (
  "id" integer PRIMARY KEY,
  "is_checkable" boolean,
  "question" varchar(350) NOT NULL,
  "options" text[] CHECK (cardinality(options) <= 350),
  "correct_options_index" integer[],
  "files" bytea[],
  "result" varchar
);

CREATE TABLE "tests" (
  "id" varchar PRIMARY KEY,
  "title" varchar(100) NOT NULL,
  "quests" integer NOT NULL,
  "school_subject" integer NOT NULL,
  "max_score" float NOT NULL,
  "created_at" date NOT NULL
);

-- Nova tabela de junção para o relacionamento muitos-para-muitos entre users e history_tests
CREATE TABLE "user_test_history" (
  "user_id" varchar NOT NULL,
  "history_test_id" integer NOT NULL,
  PRIMARY KEY ("user_id", "history_test_id"), -- Chave primária composta
  FOREIGN KEY ("user_id") REFERENCES "users" ("id"),
  FOREIGN KEY ("history_test_id") REFERENCES "history_tests" ("id")
);

-- Chaves Estrangeiras (ALTER TABLE)
-- A chave estrangeira de users para history_tests foi substituída pela tabela de junção acima.

ALTER TABLE "tests" ADD FOREIGN KEY ("school_subject") REFERENCES "school_subjects" ("id");

ALTER TABLE "history_tests" ADD FOREIGN KEY ("test_id") REFERENCES "tests" ("id"); -- Referencia "test_id" (varchar) para "tests.id" (varchar)

ALTER TABLE "tests" ADD FOREIGN KEY ("quests") REFERENCES "quest" ("id");
