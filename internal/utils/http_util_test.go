package utils

import (
	"errors"
	"net"
	"testing"
)

func TestIsTransientNetErr_ConnectionReset(t *testing.T) {
	err := &net.OpError{Op: "read", Err: errors.New("connection reset by peer")}
	if !isTransientNetErr(err) {
		t.Fatal("connection reset should be transient")
	}
}

func TestIsTransientNetErr_HTTPStatusNotTransient(t *testing.T) {
	if isTransientNetErr(errors.New("http 404 for x")) {
		t.Fatal("http 404 must not be treated as transient")
	}
}
