# entgo.io (ent) — Complete Documentation Summary

**ent** is a simple, yet powerful entity framework for Go that makes it easy to build and maintain applications with large data models.

## Guiding Principles

- Model database schema as a **graph structure** (entities = nodes, relations = edges).
- Define schema as **programmatic Go code**.
- **Static typing** based on code generation.
- Database queries and graph traversals are easy to write.
- Simple to extend and customize using **Go templates**.

---

## 1. Getting Started (Core Flow)

### Project setup

```bash
go mod init entdemo
go run -mod=mod entgo.io/ent/cmd/ent new User
go generate ./ent
```

### Schema definition (`ent/schema/user.go`)

Each entity is a Go struct embedding `ent.Schema` with `Fields()`, `Edges()`, and optionally `Indexes()` methods:

```go
type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.Int("age").Positive(),
        field.String("name").Default("unknown"),
    }
}

func (User) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("cars", Car.Type),
    }
}
```

Generated artifacts include: `client.go`, `tx.go`, per-entity `user.go`, `user_create.go`, `user_query.go`, `user_update.go`, `user_delete.go`, `user/where.go`, `ent/migrate/` (SQL), and `ent/hook/`.

### Client & migration

```go
client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
if err != nil {
    log.Fatalf("failed opening connection to sqlite: %v", err)
}
defer client.Close()
// Run the auto migration tool.
if err := client.Schema.Create(context.Background()); err != nil {
    log.Fatalf("failed creating schema resources: %v", err)
}
```

### CRUD

```go
// Create
u, err := client.User.Create().SetAge(30).SetName("a8m").Save(ctx)
if err != nil {
    return nil, fmt.Errorf("failed creating user: %w", err)
}

// Query
u, err := client.User.Query().
    Where(user.Name("a8m")).
    // `Only` fails if no user found, or more than 1 user returned.
    Only(ctx)
if err != nil {
    return nil, fmt.Errorf("failed querying user: %w", err)
}

// Traverse an edge
cars, err := a8m.QueryCars().All(ctx)
```

### Migration strategies

- **Automatic migrations** (`client.Schema.Create(ctx)`) — for prototyping, development, or testing.
- **Versioned migrations** via **Atlas** — `atlas migrate diff` / `atlas migrate apply`, recommended for production. Also supports multi-schema migrations.

---

## 2. Schema Concepts

### Fields

Builders: `field.Int`, `field.String`, `field.Time`, `field.Float`, `field.Bool`, `field.Bytes`, `field.UUID`, `field.Enum`, `field.JSON`, etc.

Options: `Default(...)`, `UpdateDefault(...)`, `Optional()`, `Nillable()`, `Immutable()`, `Unique()`, `StorageKey("col")`, `StructTag(...)`, `Annotations(...)`, `Match(regexp)`, `NotEmpty`, `MinLen`, `MaxLen`.

Built-in validators:
- Numeric: `Positive`, `Negative`, `NonNegative`, `Min(i)`, `Max(i)`, `Range(i, j)`
- String/bytes: `MinLen`, `MaxLen`, `Match`, `NotEmpty`

Naming convention: snake_case in schema → PascalCase in generated struct.

### Edges (relations)

Translated to foreign keys / association tables in SQL.

| Builder | Meaning |
|---------|---------|
| `edge.To("cars", Car.Type)` | Outgoing edge (e.g. User → many Cars, one-to-many) |
| `edge.From("owner", User.Type).Ref("cars").Unique()` | Inverse edge / back-reference (no extra DB column) |
| `.Unique()` | Makes the edge one-to-one / unique in that direction |
| `.Field("author_id")` | Exposes the foreign key as a regular field |
| `.StructTag(...)` | Custom Go struct tag on generated edge field |

Edge schemas (M2M with extra data): `edge.To("friends", User.Type).Through("friendships", Friendship.Type)` — intermediate entity can hold extra fields, hooks, and privacy policies.

### Indexes

```go
func (User) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("field1", "field2"),                              // non-unique
        index.Fields("first_name", "last_name").Unique(),              // unique
        index.Fields("name").Edges("parent", "type").Unique(),         // unique under edges
    }
}
```

Options: `Unique()`, `StorageKey("name")`, `Annotations(...)`. SQL-only feature. Dialect-specific features (MySQL index prefixes, PostgreSQL GIN/partial/include indexes, SQLite partial indexes) via `entsql` annotations. Atlas migration support enables advanced index types (functional, full-text, etc.).

### Mixins

Reusable schema fragments injected via composition. Implements `ent.Mixin`:

```go
type TimeMixin struct {
    mixin.Schema
}

func (TimeMixin) Fields() []ent.Field {
    return []ent.Field{
        field.Time("created_at").Immutable().Default(time.Now),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

// Usage
type Pet struct {
    ent.Schema
}

func (Pet) Mixin() []ent.Mixin {
    return []ent.Mixin{TimeMixin{}}
}

func (Pet) Fields() []ent.Field {
    return []ent.Field{field.Float("weight")}
}
```

Mixin methods: `Fields`, `Edges`, `Indexes`, `Hooks`, `Policy`, `Annotations`, `Interceptors`. Mixin hooks/policies run **before** schema-level ones. Built-ins: `mixin.Time`, `mixin.CreateTime`, `mixin.UpdateTime`.

### Annotations

Attach serializable (JSON) metadata to schema objects (node, field, edge, index) or globally, consumed by external templates/codegen extensions. Interface: `Name() string`. Used by `entgql`, `entproto`, and custom templates.

```go
func (User) Annotations() []schema.Annotation {
    return []schema.Annotation{
        entsql.Annotation{Table: "Users"},  // custom table name
    }
}
```

---

## 3. Code Generation (entc)

The `entgo.io/ent/cmd/ent` tool (`entc`). Config via `gen.Config` / `entc.Options`.

**Feature flags** (`--feature`):
- `privacy` — enable privacy/authorization layer
- `entql` — EntQL / GraphQL filter support
- `schema/snapshot` — auto-solve merge conflicts
- `sql/lock` — row-level locks (`ForUpdate`, `ForShare`)
- `sql/modifier` — custom SQL modifiers
- `sql/execquery` — raw SQL execution (`ExecContext`, `QueryContext`)

**Extensions** implement `entc.Extension` with `Hooks()` (codegen middlewares/validators) and `Annotations()` (global metadata). Example: `entgql` auto-generates GraphQL servers from an ent schema; `entproto` generates gRPC/protobuf.

**External templates:** override or add codegen templates via `--template` (file, dir, glob).

Generated per-entity packages contain predicates, default values, validators, column names, and primary keys.

---

## 4. Querying & Predicates

Entry point: `client.<Entity>.Query()`.

**Field predicates:** `=`, `!=`, `>`, `<`, `>=`, `<=`, `IN`, `NOT IN`, plus string ops (`Contains`, `HasPrefix`, `HasSuffix`, `ContainsFold`, `EqualFold`), JSON ops (`HasKey`, `Len`, path-based), null checks (`IsNil`, `NotNil` for optionals).

**Edge predicates:** `HasEdge()`, `HasEdgeWith(predicates...)`.

**Logical combinators:** `Not(...)`, `And(...)`, `Or(...)`.

**Custom predicates:** `Where(func(s *sql.Selector){ ... })` for dialect-specific SQL; `sql.FieldsGT`, `sql.FieldsLT` for comparing two fields.

```go
users := client.User.Query().
    Where(user.And(user.AgeGT(30), user.Name("bar"))).
    HasFollowers().
    All(ctx)
```

**Eager loading:** `With<Edge>(func(*ent.<Edge>Query))` to load associations; supports nesting, filtering, sorting, limiting. SQL only.

```go
admins := client.User.Query().
    Where(user.Admin(true)).
    WithPets().
    WithGroups(func(q *ent.GroupQuery){ q.Limit(5).WithUsers() }).
    All(ctx)
```

**Field selection / aggregation:** `Select(...)`, `Count()`, `CountX()`, `Strings()`, `Unique(true)`, `Only()`, `FirstX()`, `AllX()`.

---

## 5. Mutations / CRUD API

```go
u, err := client.User.Create().
    SetAge(30).
    SetName("a8m").
    AddCars(tesla, ford).
    SetSpouse(nati).
    Save(ctx)        // SaveX panics on error
```

```go
// Bulk create
pets, err := client.Pet.CreateBulk(
    client.Pet.Create().SetName("pedro").SetOwner(a8m),
    client.Pet.Create().SetName("xabi").SetOwner(a8m),
).Save(ctx)
```

```go
// Update many
n, err := client.User.Update().
    Where(user.Or(user.AgeGT(30), user.Name("bar"))).
    SetName("foo").
    Save(ctx)
```

Edge mutation helpers: `AddGroups(...)`, `SetSpouse(...)`, `ClearFriends()`, etc.

---

## 6. Transactions

```go
tx, err := client.Tx(ctx)                       // or client.BeginTx(ctx, &sql.TxOptions{...})
if err != nil {
    return err
}
// defer tx.Rollback() on error path
hub, err := tx.Group.Create().SetName("Github").Save(ctx)
// ...
return tx.Commit()
```

- `tx.Client()` returns a transactional client for reusing existing functions.
- `entity.Unwrap()` restores a post-transaction entity to a non-transactable client.
- Hooks on commit/rollback: `tx.OnCommit(...)`, `tx.OnRollback(...)`.
- Best-practice helper `WithTx(ctx, client, fn)` handles commit/rollback/panic.
- Row-level locks: `.ForUpdate()`, `.ForShare(...)` (with `sql/lock` feature).

---

## 7. Hooks (Mutation Middleware)

Hooks wrap mutations (`ent.Mutator` → `ent.Mutator`), run on the **write path**.

**5 mutation types:** `Create`, `UpdateOne`, `Update`, `DeleteOne`, `Delete` (`ent.Op*` constants).

Registration:
- `client.Use(hook)` — runtime hooks (or `client.Node.Use(...)` for one entity)
- Schema hooks via `schema.Hooks()` — requires `import _ "<project>/ent/runtime"` to avoid import cycles
- Transaction hooks run on `Tx.Commit`/`Tx.Rollback`

Hook helpers: `hook.On(h, ops)`, `hook.Unless(h, ops)`, `hook.If(h, condition)`, `hook.HasFields(...)`, `hook.HasClearedFields(...)`.

**Evaluation order:** `client.Use(f, g, h)` executes `f(g(h(...)))`; runtime hooks run before schema hooks.

---

## 8. Interceptors (Query Middleware)

Interceptors wrap queries (`ent.Querier` → `ent.Querier`), run on the **read path**. Defined via `ent.InterceptFunc` or `intercept.TraverseFunc`.

Classic use case: **soft delete** — interceptor adds `WHERE delete_time IS NULL` to queries; hook hard-deletes on mutation; context key bypasses soft-delete.

---

## 9. Privacy (Authorization Layer)

`ent.Policy` interface: `EvalQuery(ctx, Query) error` and `EvalMutation(ctx, Mutation) error`. Holds zero or more privacy rules evaluated in declaration order.

**Decisions:**
- `privacy.Allow` — stop, grant access
- `privacy.Deny` — stop, cancel operation (equivalent to returning an error)
- `privacy.Skip` — continue to next rule

Enable with `--feature privacy` and `import _ "<project>/ent/runtime"`. Policies are **always evaluated** regardless of where queries/mutations run — write once, enforce everywhere.

---

## 10. Extensions (GraphQL / gRPC / Templates)

- **entgql** (`entgo.io/contrib/entgql`): generates GraphQL schema/resolvers from ent; `entgql.Transactioner` for automatic transactional GraphQL mutations; filter inputs map GraphQL `where` to ent predicates.
- **entproto** (`entgo.io/contrib/entproto`): generates `.proto`/gRPC messages and services; edges map to proto fields (`Unique` → singular, otherwise `repeated`), controlled by `entproto.Field(n)` annotations.
- **External Templates:** custom Go templates executed on nodes or the whole graph, with access to annotations.

---

## 11. Storage & Drivers

- `ent.NewClient(ent.Driver(driver))` / `ent.Open(dialect, dataSourceName)`.
- Supports MySQL, PostgreSQL, SQLite, MariaDB (SQL default) and Gremlin.
- Read/write splitting by wrapping `dialect.Driver`.
- `client.Close()`, `client.ExecContext(ctx, query)`, `client.QueryContext(...)`.

---

## 12. Testing & Misc

- `enttest` package for testing with an in-process database.
- CI documentation, FAQ, feature flags, schema generation from existing databases (`Generating Schemas`), `sql.DB` integration, continuous integration guides.

---

## Typical Project Flow

1. Define schemas in `ent/schema/*.go` (`Fields`, `Edges`, `Indexes`, plus optional `Hooks`, `Interceptors`, `Policy`, `Mixin`, `Annotations`).
2. Run `go generate ./ent` to produce typed `Client`, CRUD builders, queries, mutations, and `migrate` package.
3. Open a DB driver, create `ent.Client`, run migrations (`client.Schema.Create(ctx)` or Atlas versioned migrations), then query/mutate with type-safe builders and predicates.
4. Add cross-cutting concerns via Hooks (writes), Interceptors (reads), Privacy (authz), and Mixins (shared fields like timestamps/audit).
5. Wrap multi-operation work in Transactions; extend codegen with Feature flags, Extensions, and external templates (e.g. GraphQL via entgql, gRPC via entproto).

---

## Example: Full Getting-Started Flow

The full getting-started example walks through:
1. Setup Go environment (`go mod init`)
2. Create first schema (`ent new User`)
3. Create first entity (`client.User.Create()...Save(ctx)`)
4. Query entities (`client.User.Query().Where(...).Only(ctx)`)
5. Add first edge (relation) — one-to-many (`edge.To("cars", Car.Type)`)
6. Add first inverse edge (backref) — `edge.From("owner", User.Type).Ref("cars").Unique()`
7. Visualize the schema (via Atlas)
8. Create second edge — many-to-many (`edge.To("users", User.Type)` + inverse `edge.From("groups", ...)`)
9. Run first graph traversal (chained `QueryUsers()`, `QueryCars()`, etc.)
10. Schema migration (automatic or versioned via Atlas)

Full example source: `github.com/ent/ent/tree/master/examples/start`.

---

---

## 13. Aggregation

The `Aggregate` option allows adding one or more aggregation functions to a query.

```go
// Aggregate one field.
sum, err := client.Payment.Query().
    Aggregate(ent.Sum(payment.Amount)).
    Int(ctx)

// Aggregate multiple fields.
var v []struct {
    Sum, Min, Max, Count int
}
err := client.Pet.Query().
    Aggregate(
        ent.Sum(pet.FieldAge),
        ent.Min(pet.FieldAge),
        ent.Max(pet.FieldAge),
        ent.Count(),
    ).
    Scan(ctx, &v)
```

### Group By

```go
var v []struct {
    Name  string `json:"name"`
    Age   int    `json:"age"`
    Sum   int    `json:"sum"`
    Count int    `json:"count"`
}
err := client.User.Query().
    GroupBy(user.FieldName, user.FieldAge).
    Aggregate(ent.Count(), ent.Sum(user.FieldAge)).
    Scan(ctx, &v)
```

### Group By Edge

Custom aggregation functions allow storage-specific logic, e.g. calculating the average age of a user's pets:

```go
var users []struct {
    ID      int
    Name    string
    Average float64
}
err := client.User.Query().
    GroupBy(user.FieldID, user.FieldName).
    Aggregate(func(s *sql.Selector) string {
        t := sql.Table(pet.Table)
        s.Join(t).On(s.C(user.FieldID), t.C(pet.OwnerColumn))
        return sql.As(sql.Avg(t.C(pet.FieldAge)), "average")
    }).
    Scan(ctx, &users)
```

### Having + Group By

Custom SQL modifiers (`sql/modifier` feature flag) control query parts:

```go
err := client.User.Query().
    Modify(func(s *sql.Selector) {
        s.GroupBy(user.Role)
        s.Having(
            sql.EQ(
                user.FieldAge,
                sql.Raw(sql.Max(user.FieldAge)),
            ),
        )
    }).
    ScanX(ctx, &users)
```
*Generates: `SELECT * FROM user GROUP BY user.role HAVING user.age = MAX(user.age)`*

---

## 14. Paging And Ordering

### Limit / Offset

```go
users, err := client.User.Query().Limit(n).All(ctx)
users, err := client.User.Query().Offset(10).All(ctx)
```

### Ordering

```go
users, err := client.User.Query().
    Order(ent.Asc(user.FieldName)).
    All(ctx)
```

Type-safe ordering (v0.12.0+):

```go
users, err := client.User.Query().
    Order(user.ByName(), user.ByNickname()).
    All(ctx)

// Descending
users, err := client.User.Query().
    Order(user.ByNickname(sql.OrderDesc())).
    All(ctx)
```

### Order By Edge Count

```go
users, err := client.User.Query().
    Order(user.ByPostsCount()).  // users without posts sorted first
    All(ctx)

users, err := client.User.Query().
    Order(user.ByPostsCount(sql.OrderDesc())).  // users without posts sorted last
    All(ctx)
```

### Order By Edge Field

```go
posts, err := client.Post.Query().
    Order(post.ByAuthorField(user.FieldName)).
    All(ctx)

posts, err := client.Post.Query().
    Order(post.ByAuthorField(user.FieldName, sql.OrderDesc(), sql.OrderNullsFirst())).
    All(ctx)
```

### Custom Edge Terms / Select Order Terms

```go
const as = "pets_count"
users := client.User.Query().
    Order(
        user.ByPetsCount(sql.OrderDesc(), sql.OrderSelectAs(as)),
        user.ByID(),
    ).
    AllX(ctx)
for _, u := range users {
    fmt.Println(u.Value(as))
}
```

### Custom Ordering / JSON Fields

```go
names, err := client.Pet.Query().
    Order(func(s *sql.Selector) { /* custom logic */ }).
    Select(pet.FieldName).
    Strings(ctx)

// Order by JSON field value
users := client.User.Query().
    Order(sqljson.OrderValue(user.FieldData, sqljson.Path("key1", "key2"))).
    AllX(ctx)
```

---

## 15. Views

Ent supports database **views** — virtual tables backed by a SQL query rather than a table. Views embed `ent.View` instead of `ent.Schema`.

```go
type CleanUser struct {
    ent.View
}

func (CleanUser) Annotations() []schema.Annotation {
    return []schema.Annotation{
        entsql.ViewFor(dialect.Postgres, func(s *sql.Selector) {
            s.Select("id", "name", "public_info").From(sql.Table("users"))
        }),
    }
}

func (CleanUser) Fields() []ent.Field {
    return []ent.Field{
        field.Int("id"),          // id must be defined manually on views
        field.String("name"),
        field.String("public_info"),
    }
}
```

**Key differences from tables:**
- Views are **read-only** — no `Create`/`Update`/`Delete` builders are generated.
- No default `ID` field (define manually if needed).
- Hooks cannot be registered on views.
- Atlas provides built-in support for views in versioned migrations and testing.

**Insertable/Updatable views:** Use `ent.Schema` with `entsql.Skip()` annotation, then define the view externally in the database.

Views are queried normally: `client.CleanUser.Query().OnlyX(ctx)`.

---

## 16. Versioned Migrations (Atlas)

Unlike automatic migrations (`client.Schema.Create(ctx)`), versioned migrations generate SQL migration files managed by **Atlas**.

### Generating migrations

```bash
# Install Atlas
curl -sSf https://atlasgo.sh | sh

# Generate migration files
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://mysql/8/ent"
```

### Applying migrations

```bash
atlas migrate apply \
  --dir "file://ent/migrate/migrations" \
  --url "mysql://root:pass@localhost:3306/example"
```

### Migration status

```bash
atlas migrate status \
  --dir "file://ent/migrate/migrations" \
  --url "mysql://root:pass@localhost:3306/example"
```

### Code-generation approach

Enable the `sql/versioned-migration` feature flag in `ent/generate.go`:

```go
//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/versioned-migration ./schema
```

This adds migration-generation methods to the `ent/migrate` package. A small Go script using Atlas as a library can then generate named migration files.

### Migration directory integrity

Atlas generates an `atlas.sum` file containing checksums of all migration files. This prevents concurrent migration conflicts (e.g., two teams creating the same table). Use `atlas migrate validate` in CI to ensure the directory and sum file are in sync.

### Moving from auto-migration to versioned migrations

1. Create an initial migration file reflecting the currently deployed schema state.
2. Use `--baseline "<version>"` when applying with Atlas (or equivalent for other tools).

---

## 17. GraphQL Integration (entgql)

ent integrates with [99designs/gqlgen](https://github.com/99designs/gqlgen) via the `entgql` extension (`entgo.io/contrib/entgql`).

### Setup

1. Create `ent/entc.go`:
```go
// +build ignore
package main

import (
    "log"
    "entgo.io/ent/entc"
    "entgo.io/ent/entc/gen"
    "entgo.io/contrib/entgql"
)

func main() {
    ex, err := entgql.NewExtension()
    if err != nil {
        log.Fatalf("creating entgql extension: %v", err)
    }
    if err := entc.Generate("./schema", &gen.Config{}, entc.Extensions(ex)); err != nil {
        log.Fatalf("running ent codegen: %v", err)
    }
}
```

2. Update `ent/generate.go`:
```go
//go:generate go run -mod=mod entc.go
```

3. Run `go generate ./...`

### Features

- **Node API** — generates `ent.Noder` implementing the Relay Node interface.
- **Pagination** — Relay Cursor Connections Spec support (`first`, `last`, `after`, `before`).
- **Connection Ordering** — `orderBy` argument on paginated queries, defined via `entgql.OrderField` annotations.
- **Fields Collection** — automatic eager-loading (`With<E>`) to solve N+1 without data loaders.
- **Enum Implementation** — `MarshalGQL`/`UnmarshalGQL` for ent enums.
- **Transactional Mutations** — `entgql.Transactioner` wraps each GraphQL mutation in a database transaction.

```go
srv := handler.NewDefaultServer(todo.NewSchema(client))
srv.Use(entgql.Transactioner{TxOpener: client})

// In resolvers:
client := ent.FromContext(ctx)
return client.Todo.Create().SetStatus(todo.Status).Save(ctx)
```

---

## 18. sql.DB Integration

Pass a custom `*sql.DB` to `ent.Client` for connection pooling and observability.

### Option 1: Configure via `sql.Open`

```go
drv, err := sql.Open("mysql", "<mysql-dsn>")
db := drv.DB()
db.SetMaxIdleConns(10)
db.SetMaxOpenConns(100)
db.SetConnMaxLifetime(time.Hour)
return ent.NewClient(ent.Driver(drv)), nil
```

### Option 2: Open `sql.DB` directly, then wrap

```go
db, err := sql.Open("mysql", "<mysql-dsn>")
drv := entsql.OpenDB("mysql", db)
return ent.NewClient(ent.Driver(drv)), nil
```

### Observability examples

- **OpenCensus with MySQL** — wrap the driver with `ocsql.Wrap(mysql.MySQLDriver{}, ...)`.
- **pgx with PostgreSQL** — `entsql.OpenDB(dialect.Postgres, db)` where `db` is opened with `"pgx"` driver.

---

## 19. Testing

Use the generated `enttest` package for unit tests:

```go
func TestXXX(t *testing.T) {
    client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&_fk=1")
    defer client.Close()
    // ...
}
```

With functional options:

```go
opts := []enttest.Option{
    enttest.WithOptions(ent.Log(t.Log)),
    enttest.WithMigrateOptions(migrate.WithGlobalUniqueID(true)),
}
client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&_fk=1", opts...)
defer client.Close()
```

---

## Still Not Covered in Detail

The following documentation sections exist but were not expanded in this summary:

- **Continuous Integration** (`/docs/ci`)
- **FAQ** (`/docs/faq`)
- **Generating Schemas** (`/docs/generating-ent-schemas`) — generating ent schemas from existing databases
- **Migration sub-topics**: Multi-Schema Migrations, Automatic Migration, Composite Types, Domain Types, Enum Types, Migration Extensions, Functional Indexes, Row-Level Security, Triggers, Data Migrations, Supported Dialects
- **External Templates** (`/docs/templates`)
- **Extensions** (`/docs/extensions`) — codegen extension API beyond entgql/entproto
- **Graph Traversal** (`/docs/traversals`)
- **Translations** (`/docs/translations`)

---

*Source: entgo.io documentation (docs/getting-started, schema-def, schema-fields, schema-edges, schema-indexes, schema-views, schema-mixin, schema-annotations, code-gen, crud, eager-load, hooks, interceptors, privacy, transactions, predicates, aggregate, paging, feature-flags, extensions, graphql, sql-integration, testing, migrate, versioned-migrations, multischema-migrations, templates). Last updated: various dates in 2022–2025.*