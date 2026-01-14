package database

import (
	"fmt"
	"strings"
)

// QueryBuilder helps build dynamic SQL queries with proper placeholder indexing
type QueryBuilder struct {
	conditions []string
	args       []interface{}
}

// NewQueryBuilder creates a new QueryBuilder
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		conditions: make([]string, 0),
		args:       make([]interface{}, 0),
	}
}

// Where adds a condition: column = value
func (qb *QueryBuilder) Where(column string, value interface{}) *QueryBuilder {
	qb.args = append(qb.args, value)
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s = $%d", column, len(qb.args)))
	return qb
}

// WhereOp adds a condition with operator: column op value
func (qb *QueryBuilder) WhereOp(column, op string, value interface{}) *QueryBuilder {
	qb.args = append(qb.args, value)
	qb.conditions = append(qb.conditions, fmt.Sprintf("%s %s $%d", column, op, len(qb.args)))
	return qb
}

// WhereLike adds ILIKE condition for case-insensitive search
func (qb *QueryBuilder) WhereLike(column, pattern string) *QueryBuilder {
	qb.args = append(qb.args, "%"+strings.ToLower(pattern)+"%")
	qb.conditions = append(qb.conditions, fmt.Sprintf("LOWER(%s) LIKE $%d", column, len(qb.args)))
	return qb
}

// WhereMultiLike adds OR-based ILIKE across multiple columns
func (qb *QueryBuilder) WhereMultiLike(pattern string, columns ...string) *QueryBuilder {
	if len(columns) == 0 {
		return qb
	}
	qb.args = append(qb.args, "%"+strings.ToLower(pattern)+"%")
	idx := len(qb.args)

	parts := make([]string, len(columns))
	for i, col := range columns {
		parts[i] = fmt.Sprintf("LOWER(COALESCE(%s,'')) LIKE $%d", col, idx)
	}
	qb.conditions = append(qb.conditions, "("+strings.Join(parts, " OR ")+")")
	return qb
}

// WhereIf adds condition only if shouldAdd is true
func (qb *QueryBuilder) WhereIf(shouldAdd bool, column string, value interface{}) *QueryBuilder {
	if shouldAdd {
		return qb.Where(column, value)
	}
	return qb
}

// WhereOpIf adds condition with operator only if shouldAdd is true
func (qb *QueryBuilder) WhereOpIf(shouldAdd bool, column, op string, value interface{}) *QueryBuilder {
	if shouldAdd {
		return qb.WhereOp(column, op, value)
	}
	return qb
}

// WhereLikeIf adds ILIKE condition only if pattern is not empty
func (qb *QueryBuilder) WhereLikeIf(pattern string, columns ...string) *QueryBuilder {
	if pattern != "" {
		return qb.WhereMultiLike(pattern, columns...)
	}
	return qb
}

// WhereClause returns the WHERE clause (without "WHERE" keyword)
func (qb *QueryBuilder) WhereClause() string {
	if len(qb.conditions) == 0 {
		return "1=1"
	}
	return strings.Join(qb.conditions, " AND ")
}

// Args returns all accumulated args
func (qb *QueryBuilder) Args() []interface{} {
	return qb.args
}

// ArgCount returns current arg count (for adding LIMIT/OFFSET placeholders)
func (qb *QueryBuilder) ArgCount() int {
	return len(qb.args)
}

// AppendArg adds an arg and returns its placeholder index
func (qb *QueryBuilder) AppendArg(value interface{}) int {
	qb.args = append(qb.args, value)
	return len(qb.args)
}
