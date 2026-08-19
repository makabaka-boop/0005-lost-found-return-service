package repository

// filterQuery keeps a WHERE clause and its bound parameters in sync.
type filterQuery struct {
	where string
	args  []interface{}
}

func newFilterQuery() *filterQuery {
	return &filterQuery{
		where: ` WHERE 1=1`,
		args:  make([]interface{}, 0, 8),
	}
}

func (q *filterQuery) addParameter(condition string, value interface{}) {
	q.where += condition
	q.args = append(q.args, value)
}

func (q *filterQuery) addCondition(condition string) {
	q.where += condition
}

func (q *filterQuery) nextParameter() string {
	return `$` + itoa(len(q.args)+1)
}
