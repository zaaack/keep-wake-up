package app

import (
	"sync"

	"keep-wake-up/internal/config"
	"keep-wake-up/internal/mouse"
)

type State struct {
	mu       sync.RWMutex
	config   config.Config
	service  *mouse.Service
	onChange func(config.Config)
}

func NewState(cfg config.Config, service *mouse.Service) *State {
	return &State{
		config:  cfg.Normalize(),
		service: service,
	}
}

func (s *State) SetOnChange(fn func(config.Config)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = fn
}

func (s *State) Snapshot() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *State) Apply(cfg config.Config) error {
	normalized := cfg.Normalize()
	if err := config.Save(normalized); err != nil {
		return err
	}

	s.service.Update(mouse.Settings{
		Enabled:         normalized.Enabled,
		IntervalMinutes: normalized.IntervalMinutes,
		PixelOffset:     normalized.PixelOffset,
	})

	s.mu.Lock()
	s.config = normalized
	onChange := s.onChange
	s.mu.Unlock()

	if onChange != nil {
		onChange(normalized)
	}

	return nil
}
