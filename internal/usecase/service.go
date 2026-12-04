package usecase

import (
	"context"
	"errors"
	"math"

	"github.com/bed787/golang-homework/internal/domain"
)

type MovieProvider interface {
	GetMovie(ctx context.Context, id int64) (domain.Movie, error)
}

type MovieUseCase interface {
	LoadMovies(ctx context.Context, from, to int64) (domain.LoadResult, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}

type Service struct {
	provider MovieProvider
}

func NewService(provider MovieProvider) *Service {
	return &Service{provider: provider}
}

func (s *Service) LoadMovies(ctx context.Context, from, to int64) (domain.LoadResult, error) {
	if from < 1 || to < from {
		return domain.LoadResult{}, domain.ErrInvalidRange
	}
	result := domain.LoadResult{Movies: []domain.Movie{}}
	var loadErr error
	for id := from; ; id++ {
		m, err := s.provider.GetMovie(ctx, id)
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if err != nil {
			result.Failures = append(result.Failures, domain.LoadFailure{ID: id, Message: err.Error()})
			if loadErr == nil || errors.Is(loadErr, domain.ErrNotFound) {
				loadErr = err
			}
		} else {
			result.Movies = append(result.Movies, m)
		}
		if id == to {
			break
		}
	}
	if len(result.Movies) == 0 {
		return result, loadErr
	}
	return result, nil
}

func (s *Service) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	last, err := s.provider.GetMovie(ctx, 1)
	if err != nil {
		return domain.Movie{}, err
	}
	left, right := int64(1), int64(2)
	for {
		m, err := s.provider.GetMovie(ctx, right)
		if errors.Is(err, domain.ErrNotFound) {
			break
		}
		if err != nil {
			return domain.Movie{}, err
		}
		last = m
		left = right
		if right == math.MaxInt64 {
			return last, nil
		}
		if right > math.MaxInt64/2 {
			right = math.MaxInt64
		} else {
			right *= 2
		}
	}
	for right-left > 1 {
		mid := left + (right-left)/2
		m, err := s.provider.GetMovie(ctx, mid)
		if errors.Is(err, domain.ErrNotFound) {
			right = mid
		} else if err != nil {
			return domain.Movie{}, err
		} else {
			last = m
			left = mid
		}
	}
	return last, nil
}
