package querybuilder

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// QueryType represents the type of SQL query
type QueryType int

const (
	QueryTypeSelect QueryType = iota
	QueryTypeInsert
	QueryTypeUpdate
	QueryTypeDelete
)

// QueryBuilder provides a fluent interface for building safe SQL queries
type QueryBuilder struct {
	queryType       QueryType
	table           string
	columns         []string
	values          [][]interface{}
	conditions      []string
	conditionValues []interface{}
	joins           []string
	groupBy         []string
	having          []string
	orderBy         []string
	limitValue      int
	offsetValue     int
	updateColumns   []string
	updateValues    []interface{}
}

// NewQueryBuilder creates a new query builder instance
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		queryType:       QueryTypeSelect,
		columns:         make([]string, 0),
		values:          make([][]interface{}, 0),
		conditions:      make([]string, 0),
		conditionValues: make([]interface{}, 0),
		joins:           make([]string, 0),
		groupBy:         make([]string, 0),
		having:          make([]string, 0),
		orderBy:         make([]string, 0),
		updateColumns:   make([]string, 0),
		updateValues:    make([]interface{}, 0),
		limitValue:      0,
		offsetValue:     0,
	}
}

// Select specifies the columns to select
func (qb *QueryBuilder) Select(columns ...string) *QueryBuilder {
	qb.queryType = QueryTypeSelect
	if len(columns) == 0 {
		qb.columns = []string{"*"}
	} else {
		qb.columns = columns
	}
	return qb
}

// From specifies the table to query
func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.table = table
	return qb
}

// Insert specifies an INSERT operation
func (qb *QueryBuilder) Insert(table string) *QueryBuilder {
	qb.queryType = QueryTypeInsert
	qb.table = table
	return qb
}

// Values adds values for an INSERT operation
func (qb *QueryBuilder) Values(columns []string, values ...[]interface{}) *QueryBuilder {
	qb.columns = columns
	qb.values = append(qb.values, values...)
	return qb
}

// Update specifies an UPDATE operation
func (qb *QueryBuilder) Update(table string) *QueryBuilder {
	qb.queryType = QueryTypeUpdate
	qb.table = table
	return qb
}

// Set adds column-value pairs for UPDATE operations
func (qb *QueryBuilder) Set(column string, value interface{}) *QueryBuilder {
	qb.updateColumns = append(qb.updateColumns, column)
	qb.updateValues = append(qb.updateValues, value)
	return qb
}

// Delete specifies a DELETE operation
func (qb *QueryBuilder) Delete(table string) *QueryBuilder {
	qb.queryType = QueryTypeDelete
	qb.table = table
	return qb
}

// WhereEq adds an equality condition
func (qb *QueryBuilder) WhereEq(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s = $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereIn adds an IN condition
func (qb *QueryBuilder) WhereIn(column string, values ...interface{}) *QueryBuilder {
	if len(values) == 0 {
		return qb
	}

	placeholders := make([]string, len(values))
	for i := range values {
		placeholders[i] = "$?"
		qb.conditionValues = append(qb.conditionValues, values[i])
	}

	qb.conditions = append(qb.conditions, fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", ")))
	return qb
}

// WhereGt adds a greater-than condition
func (qb *QueryBuilder) WhereGt(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s > $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereGte adds a greater-than-or-equal condition
func (qb *QueryBuilder) WhereGte(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s >= $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereLt adds a less-than condition
func (qb *QueryBuilder) WhereLt(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s < $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereLte adds a less-than-or-equal condition
func (qb *QueryBuilder) WhereLte(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s <= $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereLike adds a LIKE condition
func (qb *QueryBuilder) WhereLike(column string, pattern interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s LIKE $?", column))
	qb.conditionValues = append(qb.conditionValues, pattern)
	return qb
}

// WhereNotEq adds a not-equal condition
func (qb *QueryBuilder) WhereNotEq(column string, value interface{}) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s != $?", column))
	qb.conditionValues = append(qb.conditionValues, value)
	return qb
}

// WhereIsNull adds an IS NULL condition
func (qb *QueryBuilder) WhereIsNull(column string) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s IS NULL", column))
	return qb
}

// WhereIsNotNull adds an IS NOT NULL condition
func (qb *QueryBuilder) WhereIsNotNull(column string) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s IS NOT NULL", column))
	return qb
}

// Join adds an INNER JOIN clause
func (qb *QueryBuilder) Join(table, condition string) *QueryBuilder {
	qb.joins = append(qb.joins, fmt.Sprintf("INNER JOIN %s ON %s", table, condition))
	return qb
}

// LeftJoin adds a LEFT JOIN clause
func (qb *QueryBuilder) LeftJoin(table, condition string) *QueryBuilder {
	qb.joins = append(qb.joins, fmt.Sprintf("LEFT JOIN %s ON %s", table, condition))
	return qb
}

// RightJoin adds a RIGHT JOIN clause
func (qb *QueryBuilder) RightJoin(table, condition string) *QueryBuilder {
	qb.joins = append(qb.joins, fmt.Sprintf("RIGHT JOIN %s ON %s", table, condition))
	return qb
}

// GroupBy adds GROUP BY columns
func (qb *QueryBuilder) GroupBy(columns ...string) *QueryBuilder {
	qb.groupBy = append(qb.groupBy, columns...)
	return qb
}

// Having adds HAVING conditions
func (qb *QueryBuilder) Having(condition string) *QueryBuilder {
	qb.having = append(qb.having, condition)
	return qb
}

// OrderBy adds ORDER BY clauses
func (qb *QueryBuilder) OrderBy(columns ...string) *QueryBuilder {
	qb.orderBy = append(qb.orderBy, columns...)
	return qb
}

// Limit sets the LIMIT value
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limitValue = limit
	return qb
}

// Offset sets the OFFSET value
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.offsetValue = offset
	return qb
}

// Build constructs the final SQL query and returns it with the arguments
func (qb *QueryBuilder) Build() (string, []interface{}) {
	var query strings.Builder
	var args []interface{}

	switch qb.queryType {
	case QueryTypeSelect:
		query.WriteString("SELECT ")
		query.WriteString(strings.Join(qb.columns, ", "))
		query.WriteString(" FROM ")
		query.WriteString(qb.table)

		if len(qb.joins) > 0 {
			query.WriteString(" ")
			query.WriteString(strings.Join(qb.joins, " "))
		}

		if len(qb.conditions) > 0 {
			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(qb.conditions, " AND "))
		}

		if len(qb.groupBy) > 0 {
			query.WriteString(" GROUP BY ")
			query.WriteString(strings.Join(qb.groupBy, ", "))
		}

		if len(qb.having) > 0 {
			query.WriteString(" HAVING ")
			query.WriteString(strings.Join(qb.having, " AND "))
		}

		if len(qb.orderBy) > 0 {
			query.WriteString(" ORDER BY ")
			query.WriteString(strings.Join(qb.orderBy, ", "))
		}

		if qb.limitValue > 0 {
			query.WriteString(fmt.Sprintf(" LIMIT %d", qb.limitValue))
		}

		if qb.offsetValue > 0 {
			query.WriteString(fmt.Sprintf(" OFFSET %d", qb.offsetValue))
		}

		args = qb.conditionValues

	case QueryTypeInsert:
		query.WriteString("INSERT INTO ")
		query.WriteString(qb.table)
		query.WriteString(" (")
		query.WriteString(strings.Join(qb.columns, ", "))
		query.WriteString(") VALUES ")

		valueSets := make([]string, len(qb.values))
		for i, valueSet := range qb.values {
			placeholders := make([]string, len(valueSet))
			for j := range valueSet {
				placeholders[j] = "$?"
				args = append(args, valueSet[j])
			}
			valueSets[i] = fmt.Sprintf("(%s)", strings.Join(placeholders, ", "))
		}
		query.WriteString(strings.Join(valueSets, ", "))

	case QueryTypeUpdate:
		query.WriteString("UPDATE ")
		query.WriteString(qb.table)
		query.WriteString(" SET ")

		setClauses := make([]string, len(qb.updateColumns))
		for i, col := range qb.updateColumns {
			setClauses[i] = fmt.Sprintf("%s = $?", col)
			args = append(args, qb.updateValues[i])
		}
		query.WriteString(strings.Join(setClauses, ", "))

		if len(qb.conditions) > 0 {
			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(qb.conditions, " AND "))
			args = append(args, qb.conditionValues...)
		}

	case QueryTypeDelete:
		query.WriteString("DELETE FROM ")
		query.WriteString(qb.table)

		if len(qb.conditions) > 0 {
			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(qb.conditions, " AND "))
		}

		args = qb.conditionValues
	}

	// Replace all $? placeholders with numbered placeholders
	queryStr := query.String()
	argCounter := 1
	for strings.Contains(queryStr, "$?") {
		queryStr = strings.Replace(queryStr, "$?", fmt.Sprintf("$%d", argCounter), 1)
		argCounter++
	}

	return queryStr, args
}

// Execute runs the query and returns the result rows (for SELECT queries)
func (qb *QueryBuilder) Execute(ctx context.Context, db *sql.DB) (*sql.Rows, error) {
	query, args := qb.Build()
	return db.QueryContext(ctx, query, args...)
}

// ExecuteNonQuery runs the query and returns the result (for INSERT, UPDATE, DELETE)
func (qb *QueryBuilder) ExecuteNonQuery(ctx context.Context, db *sql.DB) (sql.Result, error) {
	query, args := qb.Build()
	return db.ExecContext(ctx, query, args...)
}

// Clone creates a copy of the query builder
func (qb *QueryBuilder) Clone() *QueryBuilder {
	clone := &QueryBuilder{
		queryType:       qb.queryType,
		table:           qb.table,
		columns:         make([]string, len(qb.columns)),
		values:          make([][]interface{}, len(qb.values)),
		conditions:      make([]string, len(qb.conditions)),
		conditionValues: make([]interface{}, len(qb.conditionValues)),
		joins:           make([]string, len(qb.joins)),
		groupBy:         make([]string, len(qb.groupBy)),
		having:          make([]string, len(qb.having)),
		orderBy:         make([]string, len(qb.orderBy)),
		limitValue:      qb.limitValue,
		offsetValue:     qb.offsetValue,
		updateColumns:   make([]string, len(qb.updateColumns)),
		updateValues:    make([]interface{}, len(qb.updateValues)),
	}

	copy(clone.columns, qb.columns)
	copy(clone.values, qb.values)
	copy(clone.conditions, qb.conditions)
	copy(clone.conditionValues, qb.conditionValues)
	copy(clone.joins, qb.joins)
	copy(clone.groupBy, qb.groupBy)
	copy(clone.having, qb.having)
	copy(clone.orderBy, qb.orderBy)
	copy(clone.updateColumns, qb.updateColumns)
	copy(clone.updateValues, qb.updateValues)

	return clone
}
