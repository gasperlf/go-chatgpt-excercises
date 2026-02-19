package main

import "context"

type Job struct {
	ID    int
	Input string
}

type Result struct {
	JobID  int
	Output string
	Err    error
}

type Transformer interface {
	Transform(ctx context.Context, input string) (string, error)
}
