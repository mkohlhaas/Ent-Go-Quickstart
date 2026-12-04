# Getting Started Example

The example from the getting-started page in https://entgo.io.

## Project layout

- `start.go` — hand-written application logic (CRUD, queries, graph traversal).
- `ent/schema/*.go` — hand-written entity schema definitions (input to code generation).
- `ent/` — generated code produced by the `ent` code generator (client, queries, mutations, etc.).
- `go.mod` — module definition (`entgo.io/ent/examples/start`).

## General ent workflow

1. **Write the schema** — define your entities, fields, and edges in `ent/schema/*.go`.
2. **Generate code** — run `go generate ./...` to produce the type-safe client under `ent/`.
3. **Use the generated code** — write your app logic in files like `start.go` using `client.User.Create()`, `client.Car.Query()`, etc.

When you change your model, edit `ent/schema/*.go`, re-run `go generate ./...`, then update your app code if needed.

### Generate Assets

```console
go generate ./...
```

### Generate Migration Files

```console
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "sqlite://file?mode=memory&_fk=1"
```

## Migrations vs. Auto-migration (`client.Schema.Create()`)

`client.Schema.Create(ctx)` (used in `start.go`) performs **auto-migration**: it creates tables and columns that don't exist yet. It is safe and convenient for local development (especially with an in-memory SQLite database), but **it is additive only** — it never drops or alters existing columns.

This means:

- **Remove a field** from `ent/schema/*.go` → the old database column stays (orphaned, but harmless).
- **Rename a field** → it creates a new column and leaves the old one.
- **Change a field type** → it won't alter the existing column.

### Atlas migrations can be destructive

`atlas migrate diff` compares your desired Go schema against the current database and generates SQL to make them match. If you removed a field, the generated SQL may include:

```sql
ALTER TABLE "users" DROP COLUMN "deleted_field";
```

Applying that on production **deletes the column and all its data permanently**.

### Safe migration workflow

1. Review the generated `.sql` file in `ent/migrate/migrations/` before applying it.
2. Test on a staging copy of production data first.
3. Backup production before applying.
4. Edit the SQL if needed (e.g., remove `DROP COLUMN` if you want to keep the data).

| | `client.Schema.Create()` | Atlas migration files |
|---|---|---|
| Create new tables / columns | ✅ | ✅ |
| Drop / rename columns | ❌ | ✅ (you write the SQL) |
| Change column types | ❌ | ✅ |
| Move / transform existing data | ❌ | ✅ |
| Safe for production data | ⚠️ Only if DB is empty | ✅ If reviewed |

**Rule of thumb:** Use `client.Schema.Create()` for local development and tests. Use migration files for anything with persistent data—especially production.

### Keeping columns of deleted fields

There is no ent annotation to tell Atlas “remove this from Go but keep the SQL column.” Atlas diffs your ent schema against the database, so anything missing from `ent/schema/*.go` is treated as something to drop.

If you delete a field from your Go schema but want to preserve the database column (and its data), you have three options:

| Approach | Column kept in DB? | Field visible in ent code? | Best for |
|---|---|---|---|
| **Keep the field in `ent/schema/*.go`, stop using it in Go** | ✅ | ✅ | Most cases; cleanest ent-native way |
| Remove field from schema + manually edit migration SQL | ✅ | ❌ | When you truly want it gone from Go |
| Remove field from schema, never run `atlas migrate diff` | ✅ | ❌ | Quick, but schema/DB drift out of sync |

**Recommended:** Leave the field defined in `ent/schema/*.go` but simply don’t reference it in your application code (`start.go`). The column stays in the database, ent still generates code for it, but your app never reads or writes it.

If you must remove the field from the Go schema:

1. Remove it from `ent/schema/*.go`.
2. Run `atlas migrate diff ...`.
3. Open the generated `.sql` file in `ent/migrate/migrations/`.
4. Delete the `DROP COLUMN` line before applying it.

## Using YAML files as the source of truth

If you prefer to author your models in YAML instead of writing `ent/schema/*.go` by hand, you can insert an extra generation step:

```
YAML files → your custom generator → ent/schema/*.go → ent generate → ent/
```

### Example layout

```
ent/
  schema/
    user.go   (generated from schemas/user.yaml)
    car.go    (generated from schemas/car.yaml)
    group.go  (generated from schemas/group.yaml)
  generate.go   (contains the //go:generate directives)
schemas/
  user.yaml
  car.yaml
  group.yaml
tools/
  gen-schema/
    main.go   # reads schemas/*.yaml, writes ent/schema/*.go
```

### Ensuring the schema files are generated first

`go generate` executes `//go:generate` directives top-to-bottom within a single `.go` file. Place both steps in `ent/generate.go`:

```go
package ent

//go:generate go run ./tools/gen-schema     # YAML → ent/schema/*.go
//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --header "// Code generated by ent, DO NOT EDIT." ./schema
```

Then run:

```console
go generate ./...
```

The YAML → schema step runs first, and `ent generate` runs on the freshly-written schema files.

**Caveat:** `go generate` can only scan packages that compile. If `ent/schema/` is empty or missing, `ent generate ./schema` may fail. Keep a small placeholder `.go` file in `ent/schema/`, or generate into the directory before invoking `ent`.

### Alternative: use a Makefile

Multi-step pipelines are often cleaner and more explicit with a Makefile:

```makefile
generate:
	go run ./tools/gen-schema
	go generate ./...
```

Then run `make generate` instead of `go generate ./...`.

## Running the example

```console
go run .
```