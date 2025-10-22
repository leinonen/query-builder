package querybuilder

import (
	"testing"
)

func TestSelect(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() *QueryBuilder
		expected string
		args     []interface{}
	}{
		{
			name: "simple select all",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().Select().From("users")
			},
			expected: "SELECT * FROM users",
			args:     []interface{}{},
		},
		{
			name: "select specific columns",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().Select("id", "name", "email").From("users")
			},
			expected: "SELECT id, name, email FROM users",
			args:     []interface{}{},
		},
		{
			name: "select with where equals",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().Select().From("users").WhereEq("id", 1)
			},
			expected: "SELECT * FROM users WHERE id = $1",
			args:     []interface{}{1},
		},
		{
			name: "select with multiple where conditions",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereEq("status", "active").
					WhereGt("age", 18)
			},
			expected: "SELECT * FROM users WHERE status = $1 AND age > $2",
			args:     []interface{}{"active", 18},
		},
		{
			name: "select with where in",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereIn("id", 1, 2, 3)
			},
			expected: "SELECT * FROM users WHERE id IN ($1, $2, $3)",
			args:     []interface{}{1, 2, 3},
		},
		{
			name: "select with like",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereLike("name", "John%")
			},
			expected: "SELECT * FROM users WHERE name LIKE $1",
			args:     []interface{}{"John%"},
		},
		{
			name: "select with join",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select("users.id", "users.name", "orders.total").
					From("users").
					Join("orders", "users.id = orders.user_id")
			},
			expected: "SELECT users.id, users.name, orders.total FROM users INNER JOIN orders ON users.id = orders.user_id",
			args:     []interface{}{},
		},
		{
			name: "select with left join",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					LeftJoin("orders", "users.id = orders.user_id")
			},
			expected: "SELECT * FROM users LEFT JOIN orders ON users.id = orders.user_id",
			args:     []interface{}{},
		},
		{
			name: "select with order by",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					OrderBy("name ASC", "created_at DESC")
			},
			expected: "SELECT * FROM users ORDER BY name ASC, created_at DESC",
			args:     []interface{}{},
		},
		{
			name: "select with limit and offset",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					Limit(10).
					Offset(20)
			},
			expected: "SELECT * FROM users LIMIT 10 OFFSET 20",
			args:     []interface{}{},
		},
		{
			name: "select with group by",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select("status", "COUNT(*) as count").
					From("users").
					GroupBy("status")
			},
			expected: "SELECT status, COUNT(*) as count FROM users GROUP BY status",
			args:     []interface{}{},
		},
		{
			name: "select with group by and having",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select("status", "COUNT(*) as count").
					From("users").
					GroupBy("status").
					Having("COUNT(*) > 5")
			},
			expected: "SELECT status, COUNT(*) as count FROM users GROUP BY status HAVING COUNT(*) > 5",
			args:     []interface{}{},
		},
		{
			name: "complex select query",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select("users.id", "users.name", "COUNT(orders.id) as order_count").
					From("users").
					LeftJoin("orders", "users.id = orders.user_id").
					WhereEq("users.status", "active").
					WhereGt("users.age", 18).
					GroupBy("users.id", "users.name").
					Having("COUNT(orders.id) > 0").
					OrderBy("order_count DESC").
					Limit(10)
			},
			expected: "SELECT users.id, users.name, COUNT(orders.id) as order_count FROM users LEFT JOIN orders ON users.id = orders.user_id WHERE users.status = $1 AND users.age > $2 GROUP BY users.id, users.name HAVING COUNT(orders.id) > 0 ORDER BY order_count DESC LIMIT 10",
			args:     []interface{}{"active", 18},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qb := tt.builder()
			query, args := qb.Build()

			if query != tt.expected {
				t.Errorf("Expected query:\n%s\nGot:\n%s", tt.expected, query)
			}

			if len(args) != len(tt.args) {
				t.Errorf("Expected %d args, got %d", len(tt.args), len(args))
				return
			}

			for i, arg := range args {
				if arg != tt.args[i] {
					t.Errorf("Expected arg[%d] to be %v, got %v", i, tt.args[i], arg)
				}
			}
		})
	}
}

func TestInsert(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() *QueryBuilder
		expected string
		args     []interface{}
	}{
		{
			name: "simple insert",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Insert("users").
					Values([]string{"name", "email"}, []interface{}{"John Doe", "john@example.com"})
			},
			expected: "INSERT INTO users (name, email) VALUES ($1, $2)",
			args:     []interface{}{"John Doe", "john@example.com"},
		},
		{
			name: "insert multiple rows",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Insert("users").
					Values(
						[]string{"name", "email"},
						[]interface{}{"John Doe", "john@example.com"},
						[]interface{}{"Jane Smith", "jane@example.com"},
					)
			},
			expected: "INSERT INTO users (name, email) VALUES ($1, $2), ($3, $4)",
			args:     []interface{}{"John Doe", "john@example.com", "Jane Smith", "jane@example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qb := tt.builder()
			query, args := qb.Build()

			if query != tt.expected {
				t.Errorf("Expected query:\n%s\nGot:\n%s", tt.expected, query)
			}

			if len(args) != len(tt.args) {
				t.Errorf("Expected %d args, got %d", len(tt.args), len(args))
				return
			}

			for i, arg := range args {
				if arg != tt.args[i] {
					t.Errorf("Expected arg[%d] to be %v, got %v", i, tt.args[i], arg)
				}
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() *QueryBuilder
		expected string
		args     []interface{}
	}{
		{
			name: "simple update",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Update("users").
					Set("name", "John Updated").
					WhereEq("id", 1)
			},
			expected: "UPDATE users SET name = $1 WHERE id = $2",
			args:     []interface{}{"John Updated", 1},
		},
		{
			name: "update multiple columns",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Update("users").
					Set("name", "John Updated").
					Set("email", "john.updated@example.com").
					Set("status", "active").
					WhereEq("id", 1)
			},
			expected: "UPDATE users SET name = $1, email = $2, status = $3 WHERE id = $4",
			args:     []interface{}{"John Updated", "john.updated@example.com", "active", 1},
		},
		{
			name: "update with multiple where conditions",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Update("users").
					Set("status", "inactive").
					WhereEq("status", "active").
					WhereLt("last_login", "2023-01-01")
			},
			expected: "UPDATE users SET status = $1 WHERE status = $2 AND last_login < $3",
			args:     []interface{}{"inactive", "active", "2023-01-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qb := tt.builder()
			query, args := qb.Build()

			if query != tt.expected {
				t.Errorf("Expected query:\n%s\nGot:\n%s", tt.expected, query)
			}

			if len(args) != len(tt.args) {
				t.Errorf("Expected %d args, got %d", len(tt.args), len(args))
				return
			}

			for i, arg := range args {
				if arg != tt.args[i] {
					t.Errorf("Expected arg[%d] to be %v, got %v", i, tt.args[i], arg)
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() *QueryBuilder
		expected string
		args     []interface{}
	}{
		{
			name: "simple delete",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Delete("users").
					WhereEq("id", 1)
			},
			expected: "DELETE FROM users WHERE id = $1",
			args:     []interface{}{1},
		},
		{
			name: "delete with multiple conditions",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Delete("users").
					WhereEq("status", "inactive").
					WhereLt("last_login", "2023-01-01")
			},
			expected: "DELETE FROM users WHERE status = $1 AND last_login < $2",
			args:     []interface{}{"inactive", "2023-01-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qb := tt.builder()
			query, args := qb.Build()

			if query != tt.expected {
				t.Errorf("Expected query:\n%s\nGot:\n%s", tt.expected, query)
			}

			if len(args) != len(tt.args) {
				t.Errorf("Expected %d args, got %d", len(tt.args), len(args))
				return
			}

			for i, arg := range args {
				if arg != tt.args[i] {
					t.Errorf("Expected arg[%d] to be %v, got %v", i, tt.args[i], arg)
				}
			}
		})
	}
}

func TestWhereConditions(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() *QueryBuilder
		expected string
		args     []interface{}
	}{
		{
			name: "where not equal",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereNotEq("status", "deleted")
			},
			expected: "SELECT * FROM users WHERE status != $1",
			args:     []interface{}{"deleted"},
		},
		{
			name: "where is null",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereIsNull("deleted_at")
			},
			expected: "SELECT * FROM users WHERE deleted_at IS NULL",
			args:     []interface{}{},
		},
		{
			name: "where is not null",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereIsNotNull("email")
			},
			expected: "SELECT * FROM users WHERE email IS NOT NULL",
			args:     []interface{}{},
		},
		{
			name: "where greater than or equal",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereGte("age", 18)
			},
			expected: "SELECT * FROM users WHERE age >= $1",
			args:     []interface{}{18},
		},
		{
			name: "where less than or equal",
			builder: func() *QueryBuilder {
				return NewQueryBuilder().
					Select().
					From("users").
					WhereLte("age", 65)
			},
			expected: "SELECT * FROM users WHERE age <= $1",
			args:     []interface{}{65},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qb := tt.builder()
			query, args := qb.Build()

			if query != tt.expected {
				t.Errorf("Expected query:\n%s\nGot:\n%s", tt.expected, query)
			}

			if len(args) != len(tt.args) {
				t.Errorf("Expected %d args, got %d", len(tt.args), len(args))
				return
			}

			for i, arg := range args {
				if arg != tt.args[i] {
					t.Errorf("Expected arg[%d] to be %v, got %v", i, tt.args[i], arg)
				}
			}
		})
	}
}

func TestClone(t *testing.T) {
	original := NewQueryBuilder().
		Select("id", "name").
		From("users").
		WhereEq("status", "active")

	clone := original.Clone()

	// Modify the clone
	clone.WhereGt("age", 18)

	// Build both queries
	originalQuery, originalArgs := original.Build()
	cloneQuery, cloneArgs := clone.Build()

	// Original should remain unchanged
	expectedOriginal := "SELECT id, name FROM users WHERE status = $1"
	if originalQuery != expectedOriginal {
		t.Errorf("Original query was modified. Expected:\n%s\nGot:\n%s", expectedOriginal, originalQuery)
	}

	if len(originalArgs) != 1 {
		t.Errorf("Original args were modified. Expected 1 arg, got %d", len(originalArgs))
	}

	// Clone should have the additional condition
	expectedClone := "SELECT id, name FROM users WHERE status = $1 AND age > $2"
	if cloneQuery != expectedClone {
		t.Errorf("Clone query incorrect. Expected:\n%s\nGot:\n%s", expectedClone, cloneQuery)
	}

	if len(cloneArgs) != 2 {
		t.Errorf("Clone args incorrect. Expected 2 args, got %d", len(cloneArgs))
	}
}

func TestRightJoin(t *testing.T) {
	qb := NewQueryBuilder().
		Select().
		From("users").
		RightJoin("orders", "users.id = orders.user_id")

	query, _ := qb.Build()
	expected := "SELECT * FROM users RIGHT JOIN orders ON users.id = orders.user_id"

	if query != expected {
		t.Errorf("Expected query:\n%s\nGot:\n%s", expected, query)
	}
}

func TestEmptyWhereIn(t *testing.T) {
	qb := NewQueryBuilder().
		Select().
		From("users").
		WhereIn("id") // Empty values

	query, args := qb.Build()
	expected := "SELECT * FROM users"

	if query != expected {
		t.Errorf("Expected query:\n%s\nGot:\n%s", expected, query)
	}

	if len(args) != 0 {
		t.Errorf("Expected 0 args for empty WhereIn, got %d", len(args))
	}
}
