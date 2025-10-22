package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	qb "github.com/leinonen/query-builder"
	_ "github.com/lib/pq"
)

func main() {
	// Example database connection (adjust credentials as needed)
	// db, err := sql.Open("postgres", "postgres://user:password@localhost/dbname?sslmode=disable")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer db.Close()

	// Example 1: Simple SELECT query
	query1, args1 := qb.NewQueryBuilder().
		Select("id", "name", "email").
		From("users").
		WhereEq("status", "active").
		Build()
	fmt.Println("Example 1 - Simple SELECT:")
	fmt.Printf("Query: %s\n", query1)
	fmt.Printf("Args: %v\n\n", args1)

	// Example 2: SELECT with multiple WHERE conditions
	query2, args2 := qb.NewQueryBuilder().
		Select().
		From("users").
		WhereEq("status", "active").
		WhereGt("age", 18).
		WhereIn("role", "admin", "moderator", "user").
		OrderBy("created_at DESC").
		Limit(10).
		Build()
	fmt.Println("Example 2 - SELECT with multiple conditions:")
	fmt.Printf("Query: %s\n", query2)
	fmt.Printf("Args: %v\n\n", args2)

	// Example 3: SELECT with JOIN
	query3, args3 := qb.NewQueryBuilder().
		Select("users.id", "users.name", "orders.total").
		From("users").
		LeftJoin("orders", "users.id = orders.user_id").
		WhereEq("users.status", "active").
		Build()
	fmt.Println("Example 3 - SELECT with JOIN:")
	fmt.Printf("Query: %s\n", query3)
	fmt.Printf("Args: %v\n\n", args3)

	// Example 4: INSERT query
	query4, args4 := qb.NewQueryBuilder().
		Insert("users").
		Values([]string{"name", "email", "age"},
			[]interface{}{"John Doe", "john@example.com", 25}).
		Build()
	fmt.Println("Example 4 - INSERT:")
	fmt.Printf("Query: %s\n", query4)
	fmt.Printf("Args: %v\n\n", args4)

	// Example 5: UPDATE query
	query5, args5 := qb.NewQueryBuilder().
		Update("users").
		Set("status", "inactive").
		Set("updated_at", "NOW()").
		WhereEq("id", 123).
		Build()
	fmt.Println("Example 5 - UPDATE:")
	fmt.Printf("Query: %s\n", query5)
	fmt.Printf("Args: %v\n\n", args5)

	// Example 6: DELETE query
	query6, args6 := qb.NewQueryBuilder().
		Delete("users").
		WhereEq("status", "deleted").
		WhereLt("last_login", "2023-01-01").
		Build()
	fmt.Println("Example 6 - DELETE:")
	fmt.Printf("Query: %s\n", query6)
	fmt.Printf("Args: %v\n\n", args6)

	// Example 7: Complex query with GROUP BY and HAVING
	query7, args7 := qb.NewQueryBuilder().
		Select("status", "COUNT(*) as count", "AVG(age) as avg_age").
		From("users").
		GroupBy("status").
		Having("COUNT(*) > 10").
		OrderBy("count DESC").
		Build()
	fmt.Println("Example 7 - Complex query with aggregation:")
	fmt.Printf("Query: %s\n", query7)
	fmt.Printf("Args: %v\n\n", args7)

	// Example 8: Query cloning
	baseQuery := qb.NewQueryBuilder().
		Select("id", "name").
		From("users").
		WhereEq("status", "active")

	youngUsers := baseQuery.Clone().WhereLt("age", 30)
	oldUsers := baseQuery.Clone().WhereGte("age", 30)

	query8a, args8a := youngUsers.Build()
	query8b, args8b := oldUsers.Build()

	fmt.Println("Example 8 - Query cloning:")
	fmt.Printf("Young users query: %s\n", query8a)
	fmt.Printf("Young users args: %v\n", args8a)
	fmt.Printf("Old users query: %s\n", query8b)
	fmt.Printf("Old users args: %v\n\n", args8b)

	// Example 9: Executing queries (commented out, requires DB connection)
	executeExamples()
}

func executeExamples() {
	fmt.Println("Example 9 - Executing queries (requires database):")
	fmt.Println("Uncomment the database connection code above to run these examples.")
	fmt.Println()

	// Example code for executing queries:
	fmt.Println("// Execute SELECT query")
	fmt.Println("rows, err := qb.NewQueryBuilder().")
	fmt.Println("    Select().")
	fmt.Println("    From(\"users\").")
	fmt.Println("    WhereEq(\"status\", \"active\").")
	fmt.Println("    Execute(context.Background(), db)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("defer rows.Close()")
	fmt.Println()
	fmt.Println("// Execute INSERT/UPDATE/DELETE")
	fmt.Println("result, err := qb.NewQueryBuilder().")
	fmt.Println("    Update(\"users\").")
	fmt.Println("    Set(\"status\", \"inactive\").")
	fmt.Println("    WhereEq(\"id\", 1).")
	fmt.Println("    ExecuteNonQuery(context.Background(), db)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("rowsAffected, _ := result.RowsAffected()")
	fmt.Printf("fmt.Printf(\"Rows affected: %%d\\n\", rowsAffected)\n")
}

// Prevent unused import errors
var _ = context.Background
var _ = sql.DB{}
var _ = log.Fatal
