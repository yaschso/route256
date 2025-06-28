package myerrgroup

import (
	"context"
	"sync"
)

type MyErrGroup struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	ctx     context.Context
	cancel  context.CancelFunc
}

func WithContext(ctx context.Context) (*MyErrGroup, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &MyErrGroup{
		ctx:    ctx,
		cancel: cancel,
	}, ctx
}

func (g *MyErrGroup) Go(f func() error) {
	g.wg.Add(1)

	go func() {
		defer g.wg.Done()

		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}
	}()
}

func (g *MyErrGroup) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel()
	}
	return g.err
}
