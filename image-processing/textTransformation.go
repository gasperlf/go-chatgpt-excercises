package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type UpperCaseTransformer struct{}

func (u UpperCaseTransformer) Transform(ctx context.Context, input string) (string, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return Uppercase(input)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func Uppercase(input string) (string, error) {
	return fmt.Sprintf("PROCESSED: %s", strings.ToUpper(input)), nil
}
