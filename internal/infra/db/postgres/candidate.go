package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/hiredev-go/internal/infra/db/postgres/queries/sqlc"
)

type CandidateRepository struct {
	q *sqlc.Queries
}

func NewCandidateRepository(pool *pgxpool.Pool) *CandidateRepository {
	return &CandidateRepository{
		q: sqlc.New(pool),
	}
}

// func (r *CandidateRepository) Save(ctx context.Context, c *candidate.Candidate) (*candidate.Candidate, error) {
// return r.q.CreateUser(ctx, )
//
// }
