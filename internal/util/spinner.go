package util

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Spinner struct {
	msg    string
	frames []string
	stop   chan struct{}
	once   sync.Once
	mu     sync.Mutex
}

func NewSpinner(msg string) *Spinner {
	return &Spinner{
		msg:    msg,
		// frames: []string{"-", "\\", "|", "/"},
		frames: []string{"┆", "│", "┃", "╱", "─", "╲", "┃", "│", "┆"},
		stop:   make(chan struct{}),
	}
}

func (s *Spinner) Start() {
	go func() {
		i := 0
		for {
			select {
			case <-s.stop:
				return
			default:
				s.mu.Lock()
				msg := s.msg
				s.mu.Unlock()
				fmt.Fprintf(os.Stdout, "\r%s %s", s.frames[i%len(s.frames)], msg)
				i++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()
}

func (s *Spinner) Update(msg string) {
	s.mu.Lock()
	s.msg = msg
	s.mu.Unlock()
}

func (s *Spinner) Stop() {
	s.once.Do(func() {
		close(s.stop)
		fmt.Fprint(os.Stdout, "\r\033[K")
	})
}
