package main

import (
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/rs/zerolog"
)

// to add:
// - init index tests
// - step limit tests
// - custom functions tests
func TestTemplate(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	results, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	_ = results
	_ = err
}

// executes without any instructions, should be a successful run with no error
func TestDryRun(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	_, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if err != nil {
		t.Errorf("should run without error")
	}
}

// should stop at step 10
func TestStepLimit(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 10
	initIndex := 0

	var program []Instruction
	program = append(program,
		Instruction{"J", 0, 0, 0}, // Infinite loop: jump to address 0
	)

	_, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if err == nil {
		t.Errorf("expected step limit error, got nil")
		return
	}

	expectedError := fmt.Sprintf("step limit (%d) exceeded", limit)
	if err.Error() != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, err.Error())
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

	results, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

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

	results, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if results != -1 || err != nil {
		t.Errorf("should return -1")
	}
}

// should return 0 after running successor and predecessor
func TestSuccessorAndPredecessor(t *testing.T) {
	ctx := zerolog.New(io.Discard).WithContext(context.Background())
	limit := 100
	initIndex := 0

	var program []Instruction

	program = append(program,
		Instruction{"S", 0, 0, 0},
		Instruction{"P", 0, 0, 0},
	)

	results, _, _, _, err := Execute(ctx, program, limit, initIndex, nil)

	if results != 0 || err != nil {
		t.Errorf("should return 0 after S(0) and P(0)")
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

	results, _, _, _, err := Execute(ctx, program, limit, initIndex, tape)

	if results != 0 || err != nil {
		t.Errorf("should return 0")
	}
}
