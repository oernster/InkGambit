package uci

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	// look is how often it is asked whether an answer is still wanted.
	look = 20 * time.Millisecond
	// longest is the most bytes a line may have: a line of moves is some hundreds.
	longest = 1 << 16
	// ends is how long a program has to end by itself, then once more to let go of its pipes when it was killed.
	ends = 2 * time.Second
	// last is how much of what it wrote as an error is kept for the log.
	last = 1 << 10
)

// What a program is given up for.
var (
	ErrLate   = errors.New("the engine took too long")
	ErrEnded  = errors.New("the engine ended by itself")
	ErrAnswer = errors.New("the engine did not answer as the protocol has it")
)

// line is one of what a program says, else why there are no more.
type line struct {
	text string
	err  error
}

// program is one that runs. One goroutine at a time uses it.
type program struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	lines  chan line
	done   chan struct{} // closed once nobody listens
	errors *tail
}

// tail keeps the end of what is written to it. Its reader waits until the writer is done.
type tail struct{ bytes []byte }

func (t *tail) Write(b []byte) (int, error) {
	t.bytes = append(t.bytes, b...)
	t.bytes = t.bytes[max(0, len(t.bytes)-last):]
	return len(b), nil
}

// start runs a command.
func start(cmd *exec.Cmd) (*program, error) {
	p := &program{cmd: cmd, lines: make(chan line), done: make(chan struct{}), errors: &tail{}}
	cmd.WaitDelay, cmd.Stderr = ends, p.errors
	var err error
	if p.in, err = cmd.StdinPipe(); err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go p.reads(out)
	return p, nil
}

// reads passes on what the program says, line by line, until it ends or nobody listens.
func (p *program) reads(out io.Reader) {
	defer close(p.lines)
	in := bufio.NewScanner(out)
	in.Buffer(nil, longest)
	says := func(l line) bool {
		select {
		case p.lines <- l:
			return true
		case <-p.done:
			return false
		}
	}
	for in.Scan() {
		if !says(line{text: strings.TrimSpace(in.Text())}) {
			return
		}
	}
	err := ErrEnded
	if in.Err() != nil {
		err = errors.Join(ErrAnswer, in.Err())
	}
	says(line{err: err})
}

// stop ends the program and answers the last it wrote as an error. It is asked to go before it is killed, since what
// it shares with other programs it gives back only then.
func (p *program) stop() string {
	close(p.done)
	_ = p.say("quit") // one that has ended already is gone as well
	p.in.Close()
	kill := time.AfterFunc(ends, func() { _ = p.cmd.Process.Kill() })
	defer kill.Stop()
	for range p.lines { // its reader has to be done before its pipe is closed
	}
	_ = p.cmd.Wait() // how it ended says nothing that its last words do not
	return strings.TrimSpace(string(p.errors.bytes))
}

func (p *program) say(words string) error {
	if _, err := io.WriteString(p.in, words+"\n"); err != nil {
		return errors.Join(ErrEnded, err)
	}
	return nil
}

// hears hands on each line until one of them is what was waited for or the time is up. Often is asked every moment
// meanwhile.
func (p *program) hears(until func() time.Time, often func() error, wanted func(string) bool) error {
	every := time.NewTicker(look)
	defer every.Stop()
	for {
		select {
		case <-every.C:
			if err := often(); err != nil {
				return err
			}
			if time.Now().After(until()) {
				return ErrLate
			}
		case l := <-p.lines:
			if l.err != nil {
				return l.err
			}
			if wanted(l.text) {
				return nil
			}
		}
	}
}

// asks says something and waits for the one word that answers it.
func (p *program) asks(words, answer string, within time.Duration) error {
	if err := p.say(words); err != nil {
		return err
	}
	until := time.Now().Add(within)
	err := p.hears(func() time.Time { return until }, func() error { return nil }, func(s string) bool { return s == answer })
	if err != nil {
		return fmt.Errorf("%w: %s", err, words)
	}
	return nil
}
