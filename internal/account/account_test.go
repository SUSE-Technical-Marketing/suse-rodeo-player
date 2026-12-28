package account

import (
	"errors"
	"testing"
)

func TestNeverRoot(t *testing.T) {
	if err := Become("root"); !errors.Is(err, errRoot) {
		t.Error(err)
	}
	if err := Become("nobody-has-this-name"); err == nil {
		t.Error("an unknown account is accepted")
	}
}
