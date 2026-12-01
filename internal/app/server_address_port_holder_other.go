//go:build !darwin && !linux && !windows

package app

import (
	"errors"
	"syscall"
)

func addressInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }

// portHolderOf can't name the holder here.
func portHolderOf(int) portHolder { return portHolder{} }
