# Query Builder

A safe and fluent SQL query builder for Go with PostgreSQL support. This library helps you build parameterized SQL queries to prevent SQL injection attacks while maintaining clean and readable code.

## Features

- **SQL Injection Protection**: All queries use parameterized placeholders ($1, $2, etc.)
- **Fluent API**: Method chaining for intuitive query construction
- **Full CRUD Support**: SELECT, INSERT, UPDATE, DELETE operations
- **Advanced Queries**: JOINs, GROUP BY, HAVING, ORDER BY, LIMIT, OFFSET
- **Query Cloning**: Create query variants without modifying the original
- **Type-Safe**: Leverages Go's type system for safer query building

## Installation

```bash
go get github.com/leinonen/query-builder
```

## Usage

### Basic SELECT Query

```go
import qb "github.com/leinonen/query-builder"

// SELECT * FROM users
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    Build()

// SELECT id, name, email FROM users
query, args := qb.NewQueryBuilder().
    Select("id", "name", "email").
    From("users").
    Build()
```

### WHERE Conditions

```go
// SELECT * FROM users WHERE id = $1
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    WhereEq("id", 1).
    Build()

// SELECT * FROM users WHERE status = $1 AND age > $2
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    WhereEq("status", "active").
    WhereGt("age", 18).
    Build()

// SELECT * FROM users WHERE id IN ($1, $2, $3)
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    WhereIn("id", 1, 2, 3).
    Build()

// SELECT * FROM users WHERE name LIKE $1
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    WhereLike("name", "John%").
    Build()
```

### Available WHERE Methods

- `WhereEq(column, value)` - Equality (=)
- `WhereNotEq(column, value)` - Not equal (!=)
- `WhereGt(column, value)` - Greater than (>)
- `WhereGte(column, value)` - Greater than or equal (>=)
- `WhereLt(column, value)` - Less than (<)
- `WhereLte(column, value)` - Less than or equal (<=)
- `WhereLike(column, pattern)` - LIKE pattern matching
- `WhereIn(column, values...)` - IN clause
- `WhereIsNull(column)` - IS NULL
- `WhereIsNotNull(column)` - IS NOT NULL

### JOINs

```go
// SELECT users.*, orders.total FROM users
// INNER JOIN orders ON users.id = orders.user_id
query, args := qb.NewQueryBuilder().
    Select("users.*", "orders.total").
    From("users").
    Join("orders", "users.id = orders.user_id").
    Build()

// LEFT JOIN
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    LeftJoin("orders", "users.id = orders.user_id").
    Build()

// RIGHT JOIN
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    RightJoin("orders", "users.id = orders.user_id").
    Build()
```

### GROUP BY and HAVING

```go
// SELECT status, COUNT(*) as count FROM users
// GROUP BY status HAVING COUNT(*) > $1
query, args := qb.NewQueryBuilder().
    Select("status", "COUNT(*) as count").
    From("users").
    GroupBy("status").
    Having("COUNT(*) > 5").
    Build()
```

### ORDER BY, LIMIT, and OFFSET

```go
// SELECT * FROM users
// ORDER BY name ASC, created_at DESC
// LIMIT 10 OFFSET 20
query, args := qb.NewQueryBuilder().
    Select().
    From("users").
    OrderBy("name ASC", "created_at DESC").
    Limit(10).
    Offset(20).
    Build()
```

### INSERT Queries

```go
// INSERT INTO users (name, email) VALUES ($1, $2)
query, args := qb.NewQueryBuilder().
    Insert("users").
    Values([]string{"name", "email"}, []interface{}{"John Doe", "john@example.com"}).
    Build()

// Insert multiple rows
query, args := qb.NewQueryBuilder().
    Insert("users").
    Values(
        []string{"name", "email"},
        []interface{}{"John Doe", "john@example.com"},
        []interface{}{"Jane Smith", "jane@example.com"},
    ).
    Build()
```

### UPDATE Queries

```go
// UPDATE users SET name = $1, email = $2 WHERE id = $3
query, args := qb.NewQueryBuilder().
    Update("users").
    Set("name", "John Updated").
    Set("email", "john.updated@example.com").
    WhereEq("id", 1).
    Build()
```

### DELETE Queries

```go
// DELETE FROM users WHERE id = $1
query, args := qb.NewQueryBuilder().
    Delete("users").
    WhereEq("id", 1).
    Build()
```

### Executing Queries

```go
import (
    "context"
    "database/sql"
    qb "github.com/leinonen/query-builder"
)

db, _ := sql.Open("postgres", "connection-string")

// Execute SELECT query
rows, err := qb.NewQueryBuilder().
    Select().
    From("users").
    WhereEq("status", "active").
    Execute(context.Background(), db)
if err != nil {
    // handle error
}
defer rows.Close()

// Execute INSERT, UPDATE, or DELETE
result, err := qb.NewQueryBuilder().
    Update("users").
    Set("status", "inactive").
    WhereEq("id", 1).
    ExecuteNonQuery(context.Background(), db)
if err != nil {
    // handle error
}
```

### Query Cloning

Create query variants without modifying the original:

```go
baseQuery := qb.NewQueryBuilder().
    Select("id", "name", "email").
    From("users").
    WhereEq("status", "active")

// Clone for different age filter
youngUsers := baseQuery.Clone().WhereLt("age", 30)
oldUsers := baseQuery.Clone().WhereGte("age", 30)

// Original query remains unchanged
query, args := baseQuery.Build()
```

### Complex Query Example

```go
query, args := qb.NewQueryBuilder().
    Select("users.id", "users.name", "COUNT(orders.id) as order_count").
    From("users").
    LeftJoin("orders", "users.id = orders.user_id").
    WhereEq("users.status", "active").
    WhereGt("users.age", 18).
    GroupBy("users.id", "users.name").
    Having("COUNT(orders.id) > 0").
    OrderBy("order_count DESC").
    Limit(10).
    Build()

// Result:
// SELECT users.id, users.name, COUNT(orders.id) as order_count
// FROM users
// LEFT JOIN orders ON users.id = orders.user_id
// WHERE users.status = $1 AND users.age > $2
// GROUP BY users.id, users.name
// HAVING COUNT(orders.id) > 0
// ORDER BY order_count DESC
// LIMIT 10
//
// args: ["active", 18]
```

## Security

This library uses parameterized queries to prevent SQL injection. All user-provided values are passed as separate arguments and are safely escaped by the database driver.

**Safe:**
```go
qb.NewQueryBuilder().
    Select().
    From("users").
    WhereEq("name", userInput) // Safe: uses $1 placeholder
```

**Never do this:**
```go
// UNSAFE - vulnerable to SQL injection
query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", userInput)
```

## Testing

### Unit Tests

Run the unit test suite:

```bash
make test
# or
go test -v ./...
```

### Integration Tests

Integration tests verify the query builder works with a real PostgreSQL database. They use Docker Compose to spin up a test database.

**Run all tests (unit + integration):**

```bash
make test-all
```

This will:
1. Start a PostgreSQL container
2. Run unit tests
3. Run integration tests
4. Stop the PostgreSQL container

**Run integration tests only:**

```bash
# Start PostgreSQL
make test-integration-up

# Run integration tests
make test-integration

# Stop PostgreSQL
make test-integration-down
```

**Manual setup:**

If you prefer to manage the database yourself:

```bash
# Set the connection string (optional, defaults to localhost:5433)
export TEST_DATABASE_URL="postgres://user:pass@localhost:5432/testdb?sslmode=disable"

# Run integration tests
INTEGRATION_TEST=1 go test -v -run '^TestIntegration' ./...
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
