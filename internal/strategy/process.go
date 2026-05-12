package strategy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os/exec"
	"sync"
	"time"
)

type StrategyProcess struct {
	category     string
	scriptPath   string
	cmd          *exec.Cmd
	stdin        io.WriteCloser
	stdout       *bufio.Scanner
	pending      map[int64]chan json.RawMessage
	mu           sync.Mutex
	onSignal     func(json.RawMessage)
	done         chan struct{}
	restartCount int
}

func NewStrategyProcess(category, scriptPath string) *StrategyProcess {
	return &StrategyProcess{
		category:   category,
		scriptPath: scriptPath,
		pending:    make(map[int64]chan json.RawMessage),
		done:       make(chan struct{}),
	}
}

func (p *StrategyProcess) Start() error {
	cmd := exec.Command("python3", p.scriptPath, p.category)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start python: %w", err)
	}

	p.cmd = cmd
	p.stdin = stdin
	p.stdout = bufio.NewScanner(stdout)
	p.stdout.Buffer(make([]byte, 1024*1024), 1024*1024)
	p.restartCount = 0

	go p.readLoop()
	go p.logStderr(stderr)
	go p.waitDone()

	log.Printf("[STRATEGY] Started %s process (pid=%d)", p.category, cmd.Process.Pid)
	return nil
}

func (p *StrategyProcess) readLoop() {
	for p.stdout.Scan() {
		line := p.stdout.Text()
		if len(line) == 0 {
			continue
		}
		// Check if it's a response to a pending request
		resp, err := parseResponse([]byte(line))
		if err == nil && resp.ID != nil {
			p.mu.Lock()
			ch, ok := p.pending[*resp.ID]
			if ok {
				delete(p.pending, *resp.ID)
				ch <- json.RawMessage(line)
			}
			p.mu.Unlock()
			continue
		}
		// Check if it's a notification (signal)
		method, params, _ := parseNotification([]byte(line))
		if method == "signal" && p.onSignal != nil {
			p.onSignal(params)
		}
	}
}

func (p *StrategyProcess) logStderr(stderr io.Reader) {
	scanner := bufio.NewScanner(stderr)
	for scanner.Scan() {
		log.Printf("[PYTHON:%s] %s", p.category, scanner.Text())
	}
}

func (p *StrategyProcess) waitDone() {
	err := p.cmd.Wait()
	select {
	case <-p.done:
		return
	default:
	}
	log.Printf("[STRATEGY] %s process exited: %v", p.category, err)
	if p.restartCount < 3 {
		p.restartCount++
		delay := time.Duration(p.restartCount) * 2 * time.Second
		log.Printf("[STRATEGY] Restarting %s in %v (attempt %d)", p.category, delay, p.restartCount)
		time.Sleep(delay)
		p.Start()
	}
}

func (p *StrategyProcess) Send(method string, params any) error {
	req, err := newRequest(method, params)
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.pending[*req.ID] = make(chan json.RawMessage, 1)
	p.mu.Unlock()

	data, _ := json.Marshal(req)
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	return err
}

func (p *StrategyProcess) Notify(method string, params any) error {
	data, err := newNotification(method, params)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	return err
}

func (p *StrategyProcess) Call(method string, params any, timeout time.Duration) (json.RawMessage, error) {
	req, err := newRequest(method, params)
	if err != nil {
		return nil, err
	}
	ch := make(chan json.RawMessage, 1)
	p.mu.Lock()
	p.pending[*req.ID] = ch
	p.mu.Unlock()

	data, _ := json.Marshal(req)
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	if err != nil {
		return nil, err
	}

	select {
	case result := <-ch:
		return result, nil
	case <-time.After(timeout):
		p.mu.Lock()
		delete(p.pending, *req.ID)
		p.mu.Unlock()
		return nil, fmt.Errorf("timeout waiting for %s", method)
	}
}

func (p *StrategyProcess) OnSignal(fn func(json.RawMessage)) { p.onSignal = fn }

func (p *StrategyProcess) Stop() {
	close(p.done)
	if p.cmd != nil && p.cmd.Process != nil {
		p.cmd.Process.Kill()
	}
}
