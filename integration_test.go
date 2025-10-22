package querybuilder_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	qb "github.com/leinonen/query-builder"
	_ "github.com/lib/pq"
)

// getTestDB returns a database connection for integration tests
// It uses TEST_DATABASE_URL environment variable or a default local connection
func getTestDB(t *testing.T) *sql.DB {
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://testuser:testpass@localhost:5433/testdb?sslmode=disable"
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Wait for connection to be ready
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v\nMake sure PostgreSQL is running (try: make test-integration-up)", err)
	}

	return db
}

// setupIntegrationTest creates the schema and inserts test data
func setupIntegrationTest(t *testing.T, db *sql.DB) {
	// Clean up existing data
	cleanupTestData(t, db)

	// Create schema
	if err := createSchema(db); err != nil {
		t.Fatalf("Failed to create schema: %v", err)
	}

	// Insert test data
	insertTestData(t, db)
}

// cleanupTestData removes all test data
func cleanupTestData(t *testing.T, db *sql.DB) {
	_, _ = db.Exec("DROP TABLE IF EXISTS orders CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS users CASCADE")
}

// createSchema creates the test tables
func createSchema(db *sql.DB) error {
	schema := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			status VARCHAR(50) NOT NULL,
			age INTEGER,
			role VARCHAR(50),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			last_login TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id),
			total DECIMAL(10, 2) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`

	_, err := db.Exec(schema)
	return err
}

// insertTestData adds test data to the database
func insertTestData(t *testing.T, db *sql.DB) {
	// Insert users
	users := []struct {
		name      string
		email     string
		status    string
		age       int
		role      string
		lastLogin *time.Time
	}{
		{"John Doe", "john@example.com", "active", 25, "admin", timePtr(time.Now().Add(-24 * time.Hour))},
		{"Jane Smith", "jane@example.com", "active", 30, "user", timePtr(time.Now().Add(-48 * time.Hour))},
		{"Bob Johnson", "bob@example.com", "active", 35, "moderator", timePtr(time.Now().Add(-72 * time.Hour))},
		{"Alice Williams", "alice@example.com", "inactive", 28, "user", timePtr(time.Now().Add(-168 * time.Hour))},
		{"Charlie Brown", "charlie@example.com", "active", 22, "user", timePtr(time.Now().Add(-96 * time.Hour))},
	}

	for _, u := range users {
		_, err := db.Exec(
			"INSERT INTO users (name, email, status, age, role, last_login) VALUES ($1, $2, $3, $4, $5, $6)",
			u.name, u.email, u.status, u.age, u.role, u.lastLogin,
		)
		if err != nil {
			t.Fatalf("Failed to insert user %s: %v", u.name, err)
		}
	}

	// Insert orders
	orders := []struct {
		userID int
		total  float64
	}{
		{1, 99.99},
		{1, 149.99},
		{2, 49.99},
		{3, 199.99},
		{3, 299.99},
		{3, 399.99},
	}

	for _, o := range orders {
		_, err := db.Exec(
			"INSERT INTO orders (user_id, total) VALUES ($1, $2)",
			o.userID, o.total,
		)
		if err != nil {
			t.Fatalf("Failed to insert order: %v", err)
		}
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func TestIntegration_SelectQueries(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=1 to run.")
	}

	db := getTestDB(t)
	defer db.Close()
	setupIntegrationTest(t, db)
	defer cleanupTestData(t, db)

	ctx := context.Background()

	t.Run("select all users", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select().
			From("users").
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		if count != 5 {
			t.Errorf("Expected 5 users, got %d", count)
		}
	})

	t.Run("select active users", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("name", "email").
			From("users").
			WhereEq("status", "active").
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			var name, email string
			if err := rows.Scan(&name, &email); err != nil {
				t.Fatalf("Failed to scan row: %v", err)
			}
			count++
		}

		if count != 4 {
			t.Errorf("Expected 4 active users, got %d", count)
		}
	})

	t.Run("select with multiple conditions", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("name", "age").
			From("users").
			WhereEq("status", "active").
			WhereGt("age", 25).
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		users := make([]string, 0)
		for rows.Next() {
			var name string
			var age int
			if err := rows.Scan(&name, &age); err != nil {
				t.Fatalf("Failed to scan row: %v", err)
			}
			users = append(users, name)
		}

		// Should get Jane (30) and Bob (35)
		if len(users) != 2 {
			t.Errorf("Expected 2 users, got %d", len(users))
		}
	})

	t.Run("select with WHERE IN", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("name", "role").
			From("users").
			WhereIn("role", "admin", "moderator").
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		// Should get John (admin) and Bob (moderator)
		if count != 2 {
			t.Errorf("Expected 2 users with admin/moderator role, got %d", count)
		}
	})

	t.Run("select with LIKE", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("name").
			From("users").
			WhereLike("name", "%John%").
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		// Should get John Doe and Bob Johnson (both contain "John")
		if count != 2 {
			t.Errorf("Expected 2 users with name containing 'John', got %d", count)
		}
	})

	t.Run("select with ORDER BY and LIMIT", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("name", "age").
			From("users").
			WhereEq("status", "active").
			OrderBy("age DESC").
			Limit(2).
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		users := make([]struct {
			name string
			age  int
		}, 0)
		for rows.Next() {
			var u struct {
				name string
				age  int
			}
			if err := rows.Scan(&u.name, &u.age); err != nil {
				t.Fatalf("Failed to scan row: %v", err)
			}
			users = append(users, u)
		}

		if len(users) != 2 {
			t.Fatalf("Expected 2 users, got %d", len(users))
		}

		// Should be ordered by age descending: Bob (35), Jane (30)
		if users[0].age != 35 {
			t.Errorf("Expected first user age to be 35, got %d", users[0].age)
		}
		if users[1].age != 30 {
			t.Errorf("Expected second user age to be 30, got %d", users[1].age)
		}
	})
}

func TestIntegration_JoinQueries(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=1 to run.")
	}

	db := getTestDB(t)
	defer db.Close()
	setupIntegrationTest(t, db)
	defer cleanupTestData(t, db)

	ctx := context.Background()

	t.Run("select with LEFT JOIN", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("users.name", "orders.total").
			From("users").
			LeftJoin("orders", "users.id = orders.user_id").
			WhereEq("users.status", "active").
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			var name string
			var total *float64
			if err := rows.Scan(&name, &total); err != nil {
				t.Fatalf("Failed to scan row: %v", err)
			}
			count++
		}

		// 4 active users: John (2 orders), Jane (1 order), Bob (3 orders), Charlie (0 orders)
		// Total rows should be 2+1+3+1=7 rows (null for Charlie)
		if count < 6 {
			t.Errorf("Expected at least 6 rows from join, got %d", count)
		}
	})

	t.Run("aggregate query with GROUP BY", func(t *testing.T) {
		rows, err := qb.NewQueryBuilder().
			Select("users.name", "COUNT(orders.id) as order_count").
			From("users").
			LeftJoin("orders", "users.id = orders.user_id").
			GroupBy("users.id", "users.name").
			OrderBy("order_count DESC").
			Limit(3).
			Execute(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute query: %v", err)
		}
		defer rows.Close()

		type result struct {
			name  string
			count int
		}
		results := make([]result, 0)
		for rows.Next() {
			var r result
			if err := rows.Scan(&r.name, &r.count); err != nil {
				t.Fatalf("Failed to scan row: %v", err)
			}
			results = append(results, r)
		}

		if len(results) != 3 {
			t.Fatalf("Expected 3 results, got %d", len(results))
		}

		// Bob should have the most orders (3)
		if results[0].count != 3 {
			t.Errorf("Expected first user to have 3 orders, got %d", results[0].count)
		}
	})
}

func TestIntegration_InsertQueries(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=1 to run.")
	}

	db := getTestDB(t)
	defer db.Close()
	setupIntegrationTest(t, db)
	defer cleanupTestData(t, db)

	ctx := context.Background()

	t.Run("insert single user", func(t *testing.T) {
		result, err := qb.NewQueryBuilder().
			Insert("users").
			Values(
				[]string{"name", "email", "status", "age", "role"},
				[]interface{}{"Test User", "test@example.com", "active", 40, "user"},
			).
			ExecuteNonQuery(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute insert: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected, got %d", rowsAffected)
		}

		// Verify the user was inserted
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", "test@example.com").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to verify insert: %v", err)
		}

		if count != 1 {
			t.Errorf("Expected 1 user with email test@example.com, got %d", count)
		}
	})
}

func TestIntegration_UpdateQueries(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=1 to run.")
	}

	db := getTestDB(t)
	defer db.Close()
	setupIntegrationTest(t, db)
	defer cleanupTestData(t, db)

	ctx := context.Background()

	t.Run("update user status", func(t *testing.T) {
		result, err := qb.NewQueryBuilder().
			Update("users").
			Set("status", "inactive").
			WhereEq("email", "john@example.com").
			ExecuteNonQuery(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute update: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected, got %d", rowsAffected)
		}

		// Verify the update
		var status string
		err = db.QueryRow("SELECT status FROM users WHERE email = $1", "john@example.com").Scan(&status)
		if err != nil {
			t.Fatalf("Failed to verify update: %v", err)
		}

		if status != "inactive" {
			t.Errorf("Expected status to be 'inactive', got '%s'", status)
		}
	})

	t.Run("update multiple columns", func(t *testing.T) {
		result, err := qb.NewQueryBuilder().
			Update("users").
			Set("age", 26).
			Set("role", "moderator").
			WhereEq("email", "charlie@example.com").
			ExecuteNonQuery(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute update: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected, got %d", rowsAffected)
		}

		// Verify the update
		var age int
		var role string
		err = db.QueryRow("SELECT age, role FROM users WHERE email = $1", "charlie@example.com").Scan(&age, &role)
		if err != nil {
			t.Fatalf("Failed to verify update: %v", err)
		}

		if age != 26 {
			t.Errorf("Expected age to be 26, got %d", age)
		}
		if role != "moderator" {
			t.Errorf("Expected role to be 'moderator', got '%s'", role)
		}
	})
}

func TestIntegration_DeleteQueries(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=1 to run.")
	}

	db := getTestDB(t)
	defer db.Close()
	setupIntegrationTest(t, db)
	defer cleanupTestData(t, db)

	ctx := context.Background()

	t.Run("delete user", func(t *testing.T) {
		// First, delete the user's orders to avoid foreign key constraint
		_, err := db.Exec("DELETE FROM orders WHERE user_id = (SELECT id FROM users WHERE email = $1)", "charlie@example.com")
		if err != nil {
			t.Fatalf("Failed to delete orders: %v", err)
		}

		result, err := qb.NewQueryBuilder().
			Delete("users").
			WhereEq("email", "charlie@example.com").
			ExecuteNonQuery(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute delete: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected, got %d", rowsAffected)
		}

		// Verify the delete
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", "charlie@example.com").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to verify delete: %v", err)
		}

		if count != 0 {
			t.Errorf("Expected 0 users with email charlie@example.com, got %d", count)
		}
	})

	t.Run("delete with multiple conditions", func(t *testing.T) {
		result, err := qb.NewQueryBuilder().
			Delete("orders").
			WhereGt("total", 200).
			ExecuteNonQuery(ctx, db)
		if err != nil {
			t.Fatalf("Failed to execute delete: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}

		// Should delete orders with total > 200 (299.99 and 399.99)
		if rowsAffected != 2 {
			t.Errorf("Expected 2 rows affected, got %d", rowsAffected)
		}
	})
}
