package main

import (
	"context"
	"io"
	"testing"

	"github.com/rs/zerolog"
)

// to add:
// - init index tests
// - custom functions tests

// executes without any instructions, should be a successful run with no error
func TestDryRun(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	_, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if err != nil {
		t.Errorf("should run without error")
	}
}

// should return 1
func TestSuccessor(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	program = append(program,
		Instruction{"S", 0, 0, 0},
	)

	results, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if results != 1 || err != nil {
		t.Errorf("should return 1")
	}
}

// should return -1
func TestPredecessor(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	program = append(program,
		Instruction{"P", 0, 0, 0},
	)

	results, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if results != -1 || err != nil {
		t.Errorf("should return -1")
	}
}

// should return 0
func TestZero(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	program = append(program,
		Instruction{"Z", 0, 0, 0},
	)

	tape := map[int]int{
		1: 1,
	}

	results, _, _, err := Execute(ctx, program, limit, initIndex, tape)

	if results != 0 || err != nil {
		t.Errorf("should return 0")
	}
}
