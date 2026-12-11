package service

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/hiredev-go/internal/domain/candidate"
	"github.com/ratul0407/hiredev-go/internal/infra/db/postgres"
)

type CandidateConfiguration func(cs *CandidateService) error

type CandidateService struct {
	candidate candidate.Repository
}

func NewCandidateRepository(cfgs ...CandidateConfiguration) (*CandidateService, error) {
	cs := &CandidateService{}
	for _, cfg := range cfgs {
		if err := cfg(cs); err != nil {
			return nil, err
		}
	}
	if cs.candidate == nil {
		return nil, errors.New("candidate repository is required")
	}
	return cs, nil
}
func WithPostgresCandidateRepository(pool *pgxpool.Pool) CandidateConfiguration {
	return func(cs *CandidateService) error {
		repo := postgres.NewCandidateRepository(pool)
		cs.candidate = repo
		return nil
	}
}
