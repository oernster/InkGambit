package uci

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/testkit"
)

// The test's own program stands in for an engine: started with what it is to say in its surroundings it speaks the
// protocol instead of testing.
const (
	saysKey  = "INKGAMBIT_STAND_IN_SAYS"
	heardKey = "INKGAMBIT_STAND_IN_HEARD"
	between  = "|"
	ready    = "started"
	gone     = "ended"
)

// What it does instead of answering a search.
const (
	silent  = "silent"  // it says nothing whatever it hears
	thinks  = "thinks"  // it answers when it is told to stop
	dies    = "dies"    // it ends with a word on why
	endless = "endless" // it talks and never answers
	long    = "long"    // it writes a line that is too long
	mute    = "mute"    // it does not even get ready
)

const dying = "a position it judges wrong"

func TestMain(m *testing.M) {
	if says, ok := os.LookupEnv(saysKey); ok {
		stands(strings.Split(says, between))
		return
	}
	os.Exit(m.Run())
}

// stands answers each search with what it is to say next, the last of it again and again.
func stands(says []string) {
	heard, err := os.OpenFile(os.Getenv(heardKey), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer heard.Close()
	fmt.Fprintln(heard, ready)
	defer fmt.Fprintln(heard, gone)
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		fmt.Fprintln(heard, in.Text())
		word := says[0]
		switch verb, _, _ := strings.Cut(in.Text(), " "); verb {
		case "uci":
			if word != mute {
				fmt.Print("id name a stand-in\r\n\r\noption name Hash type spin\r\nuciok\r\n")
			}
			continue
		case "isready":
			fmt.Println("readyok")
			continue
		case "stop":
			if word == thinks {
				fmt.Println("info depth 9 score cp 7 pv d2d4\nbestmove d2d4")
			}
			continue
		case "quit":
			return
		case "go":
		default:
			continue
		}
		switch word {
		case silent, thinks:
			continue
		case dies:
			fmt.Fprintln(os.Stderr, dying)
			return
		case endless:
			for {
				if _, err := fmt.Println("info depth 1 nodes 1"); err != nil {
					return
				}
			}
		case long:
			fmt.Println("bestmove " + strings.Repeat("e2e4 ", longest))
			continue
		}
		fmt.Println(strings.ReplaceAll(word, "/", "\n"))
		if len(says) > 1 {
			says = says[1:]
		}
	}
}

// standIn is an engine on the stand-in, with what it was told run by run and the log.
func standIn(t *testing.T, says ...string) (e *Engine, heard func() []string, log *testkit.Log) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "heard")
	log = &testkit.Log{}
	e = New(func() (*exec.Cmd, error) {
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), saysKey+"="+strings.Join(says, between), heardKey+"="+file)
		return cmd, nil
	}, log)
	t.Cleanup(e.Close)
	return e, func() []string {
		t.Helper()
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}, log
}

// count is how many of the lines are a word.
func count(of []string, word string) (n int) {
	for _, s := range of {
		if s == word {
			n++
		}
	}
	return n
}

// eventually waits until something is so.
func eventually(t *testing.T, what string, so func() bool) {
	t.Helper()
	const most = 10 * time.Second
	for until := time.Now().Add(most); !so(); time.Sleep(look) {
		if time.Now().After(until) {
			t.Fatal("never: " + what)
		}
	}
}
