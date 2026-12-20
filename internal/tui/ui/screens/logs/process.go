package logs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

type Process struct {
	filePath string

	messagesCh chan<- any

	done chan struct{}
	wg   sync.WaitGroup
}

func newProcess(filePath string, messagesCh chan<- any) *Process {
	return &Process{
		filePath:   filePath,
		messagesCh: messagesCh,
		done:       make(chan struct{}),
	}
}

func (p *Process) Start(params ...any) error {
	file, err := os.OpenFile(p.filePath, os.O_RDONLY, 0o600)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла: %w", err)
	}

	var once sync.Once

	p.wg.Go(func() {
		for {
			buf := make([]byte, 4096)
			n, err := file.Read(buf)

			if n > 0 {
				p.messagesCh <- message.AddLogContent{
					Content: buf[:n],
				}
			}

			if err != nil {
				if errors.Is(err, io.EOF) {
					once.Do(func() {
						p.messagesCh <- message.FileLoaded{}
					})
				}

				if !errors.Is(err, io.EOF) {
					p.messagesCh <- message.Exit{
						Err: fmt.Errorf("ошибка чтения файла логов: %w", err),
					}
					return
				}

				select {
				case <-p.done:
					return
				case <-time.After(200 * time.Millisecond):
				}
			}
		}
	})

	return nil
}

func (p *Process) Stop() {
	close(p.done)
	p.wg.Wait()
	p.done = make(chan struct{})
}
