package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/experimental/deprecated"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/service"
)

const startTimeout = 30 * time.Second

type Core struct {
	mu       sync.Mutex
	instance *box.Box
	cancel   context.CancelFunc
	running  atomic.Bool // readable while Start holds mu
}

func baseContext() context.Context {
	return include.Context(service.ContextWith(context.Background(), deprecated.NewStderrManager(log.StdLogger())))
}

func Check(config []byte) error {
	ctx := baseContext()
	opts, err := json.UnmarshalExtendedContext[option.Options](ctx, config)
	if err != nil {
		return fmt.Errorf("конфиг не разобран: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	instance, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		return err
	}
	return instance.Close()
}

func (c *Core) Start(config []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.instance != nil {
		return errors.New("уже подключено")
	}
	ctx := baseContext()
	opts, err := json.UnmarshalExtendedContext[option.Options](ctx, config)
	if err != nil {
		return fmt.Errorf("конфиг не разобран: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	instance, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		cancel()
		return err
	}
	done := make(chan error, 1)
	go func() { done <- instance.Start() }()
	select {
	case err = <-done:
	case <-time.After(startTimeout):
		err = errors.New("ядро не запустилось за 30 секунд")
	}
	if err != nil {
		_ = instance.Close()
		cancel()
		return err
	}
	c.instance, c.cancel = instance, cancel
	c.running.Store(true)
	return nil
}

func (c *Core) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.instance == nil {
		return nil
	}
	c.running.Store(false)
	err := c.instance.Close()
	c.cancel()
	c.instance, c.cancel = nil, nil
	return err
}

func (c *Core) Running() bool { return c.running.Load() }
