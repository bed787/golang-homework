package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"sync/atomic"

	"github.com/bed787/golang-homework/internal/domain"
)

const syncWorkers = 8

type MovieProvider interface {
	GetMovie(ctx context.Context, id int64) (domain.Movie, error)
}

type MovieSyncRepository interface {
	GetExistingIDs(ctx context.Context) (map[int64]struct{}, error)
	SaveMovie(ctx context.Context, movie domain.Movie) error
}

type Syncer struct {
	provider MovieProvider
	repo     MovieSyncRepository
}

func NewSyncer(provider MovieProvider, repo MovieSyncRepository) *Syncer {
	return &Syncer{
		provider: provider,
		repo:     repo,
	}
}

func (s *Syncer) Sync(ctx context.Context) error {
	lastID, fetched, err := s.findLastID(ctx)
	if err != nil {
		return fmt.Errorf("find last movie on stand: %w", err)
	}
	if lastID == 0 {
		log.Printf("sync: no movies found on external stand")
		return nil
	}

	existingIDs, err := s.repo.GetExistingIDs(ctx)
	if err != nil {
		return fmt.Errorf("load existing movie ids: %w", err)
	}

	var (
		toFetch []int64
		saved   atomic.Int64
	)

	for id := int64(1); ; id++ {
		if _, exists := existingIDs[id]; !exists {
			if m, ok := fetched[id]; ok {
				if err := s.repo.SaveMovie(ctx, m); err != nil {
					return fmt.Errorf("save movie %d: %w", m.ID, err)
				}
				saved.Add(1)
			} else {
				toFetch = append(toFetch, id)
			}
		}
		if id == lastID {
			break
		}
	}

	if len(toFetch) > 0 {
		syncCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		jobs := make(chan int64)
		var (
			wg       sync.WaitGroup
			errOnce  sync.Once
			firstErr error
		)

		setErr := func(err error) {
			errOnce.Do(func() {
				firstErr = err
				cancel()
			})
		}

		workers := min(syncWorkers, len(toFetch))
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for id := range jobs {
					if syncCtx.Err() != nil {
						return
					}
					m, err := s.provider.GetMovie(syncCtx, id)
					if errors.Is(err, domain.ErrNotFound) {
						continue
					}
					if err != nil {
						setErr(fmt.Errorf("fetch movie %d: %w", id, err))
						return
					}
					if err := s.repo.SaveMovie(syncCtx, m); err != nil {
						setErr(fmt.Errorf("save movie %d: %w", m.ID, err))
						return
					}
					saved.Add(1)
				}
			}()
		}

	sendLoop:
		for _, id := range toFetch {
			select {
			case <-syncCtx.Done():
				break sendLoop
			case jobs <- id:
			}
		}
		close(jobs)
		wg.Wait()

		if firstErr != nil {
			return firstErr
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}

	log.Printf("sync complete: last_id=%d, added=%d", lastID, saved.Load())
	return nil
}

func (s *Syncer) findLastID(ctx context.Context) (int64, map[int64]domain.Movie, error) {
	fetched := make(map[int64]domain.Movie)

	first, err := s.provider.GetMovie(ctx, 1)
	if errors.Is(err, domain.ErrNotFound) {
		return 0, fetched, nil
	}
	if err != nil {
		return 0, nil, err
	}
	fetched[1] = first

	left, right := int64(1), int64(2)
	for {
		m, err := s.provider.GetMovie(ctx, right)
		if errors.Is(err, domain.ErrNotFound) {
			break
		}
		if err != nil {
			return 0, nil, err
		}
		fetched[right] = m
		left = right
		if right == math.MaxInt64 {
			return left, fetched, nil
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
			return 0, nil, err
		} else {
			fetched[mid] = m
			left = mid
		}
	}

	return left, fetched, nil
}
