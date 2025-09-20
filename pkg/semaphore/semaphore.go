package semaphore

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrUnnecessaryRelease = errors.New("semaphore: unnecessary release")
	ErrNotStarted         = errors.New("semaphore: failed to acquire")
)

type Semaphore interface {
	AcquireCtx(context.Context) error
	Release() error
	DoWithCtx(ctx context.Context, do func()) (err error)
}

type semaphore struct {
	tickets chan struct{}
}

func New(capacity uint) Semaphore {
	return &semaphore{
		tickets: make(chan struct{}, capacity),
	}
}

func (s *semaphore) Release() error {
	select {
	case <-s.tickets:
		return nil
	default:
		return ErrUnnecessaryRelease
	}
}

func (s *semaphore) AcquireCtx(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case s.tickets <- struct{}{}:
		return nil
	}
}

func (s *semaphore) DoWithCtx(ctx context.Context, do func()) (err error) {
	if err := s.AcquireCtx(ctx); err != nil {
		return fmt.Errorf("%w, cause: %s", ErrNotStarted, err)
	}

	// только через дефер так как возможна паника в неизвестной do()
	defer func() {
		err = s.Release()
	}()

	do()

	return err
}
