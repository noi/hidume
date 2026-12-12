//go:build !darwin && !windows

package main

import (
	"context"
	"fmt"
)

func installUpdate(context.Context) error {
	return fmt.Errorf("この OS ではアップデートできません。リリースのページから入れ直してください")
}
