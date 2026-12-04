package usecase

import (
	"context"

	"github.com/bed787/golang-homework/internal/domain"
)

type MovieRepository interface {
	GetMoviesByRange(ctx context.Context, from, to int64) ([]domain.Movie, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}

type MovieUseCase interface {
	LoadMovies(ctx context.Context, from, to int64) (domain.LoadResult, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}

type Service struct {
	repo MovieRepository
}

func NewService(repo MovieRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) LoadMovies(ctx context.Context, from, to int64) (domain.LoadResult, error) {
	if from < 1 || to < from {
		return domain.LoadResult{}, domain.ErrInvalidRange
	}
	movies, err := s.repo.GetMoviesByRange(ctx, from, to)
	if err != nil {
		return domain.LoadResult{}, err
	}
	if len(movies) == 0 {
		return domain.LoadResult{}, domain.ErrNotFound
	}

	result := domain.LoadResult{Movies: movies}
	expected := uint64(to-from) + 1
	if uint64(len(movies)) < expected {
		idx := 0
		for id := from; ; id++ {
			if idx < len(movies) && movies[idx].ID == id {
				idx++
			} else {
				result.Failures = append(result.Failures, domain.LoadFailure{
					ID:      id,
					Message: domain.ErrNotFound.Error(),
				})
			}
			if id == to {
				break
			}
		}
	}
	return result, nil
}

func (s *Service) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	return s.repo.GetLastMovie(ctx)
}
