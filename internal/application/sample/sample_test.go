package sample

import (
	"errors"
	"strings"
	"testing"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

func written(k *Kit) string { return strings.Join(k.Last().Texts(), " ") }

func TestTheKitPlaysTheComputer(t *testing.T) {
	t.Parallel()
	k := New()
	if err := k.Thinks(); err != nil {
		t.Errorf("with nothing to do: %v", err)
	}
	k.Chooses(Against(4)...)
	k.Plays("e4 e5 Nf3")
	if written(k) != "e2e4 e7e5 g1f3" || k.Last().Seats[1].Level != 3 || len(k.Engine.Asked) != 1 {
		t.Errorf("%q at level %d, asked %d times", written(k), k.Last().Seats[1].Level, len(k.Engine.Asked))
	}
	broken := errors.New("broken")
	k.Engine.Fails = []error{broken, broken}
	if err := k.Thinks(); !errors.Is(err, broken) || k.Engine.Closed != 2 {
		t.Errorf("%v, closed %d times", err, k.Engine.Closed)
	}
	if _, err := k.Engine.Move(application.Question{}, nil); !errors.Is(err, ErrSilent) {
		t.Errorf("with nothing left to say: %v", err)
	}
}

func TestTheKitStartsAnywhere(t *testing.T) {
	t.Parallel()
	k := New()
	k.From("7k/1P6/6K1/8/8/8/8/8 w - - 0 1", Clocks(1))
	if k.Clocked() == 0 {
		t.Error("no clock runs")
	}
	k.Plays("b8=Q")
	if !k.Last().Over() || written(k) != "b7b8q" {
		t.Errorf("%q, over: %t", written(k), k.Last().Over())
	}
	defer func() {
		if recover() == nil {
			t.Error("a move there is not was found")
		}
	}()
	find(gambit.First, "Qh5")
}
