package mouse

import (
	"context"
	"sync"
	"time"
)

type Settings struct {
	Enabled         bool
	IntervalMinutes int
	PixelOffset     int
}

type Service struct {
	mu       sync.RWMutex
	settings Settings
	updated  chan struct{}
}

func NewService(initial Settings) *Service {
	return &Service{
		settings: normalize(initial),
		updated:  make(chan struct{}, 1),
	}
}

func (s *Service) Run(ctx context.Context) error {
	for {
		settings := s.Settings()
		if !settings.Enabled {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-s.updated:
				continue
			}
		}

		PreventSleep()

		timer := time.NewTimer(time.Duration(settings.IntervalMinutes) * time.Minute)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-s.updated:
			if !timer.Stop() {
				<-timer.C
			}
			continue
		case <-timer.C:
			_ = Nudge(settings.PixelOffset)
		}
	}
}

func (s *Service) Update(next Settings) {
	s.mu.Lock()
	s.settings = normalize(next)
	s.mu.Unlock()
	s.signalUpdate()
}

func (s *Service) Settings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

func (s *Service) signalUpdate() {
	select {
	case s.updated <- struct{}{}:
	default:
	}
}

func normalize(in Settings) Settings {
	if in.IntervalMinutes <= 0 {
		in.IntervalMinutes = 10
	}
	if in.PixelOffset <= 0 {
		in.PixelOffset = 1
	}
	return in
}
