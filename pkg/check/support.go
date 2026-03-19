//go:build !linux

package check

import "fmt"

func CheckOSSupport() error {
	return nil
}

func CheckOSCapabilities() error {
	return nil
}
func Check() error {
	if err := CheckOSSupport(); err != nil {
		return fmt.Errorf("check support failed: %w", err)
	}

	if err := CheckOSCapabilities(); err != nil {
		return fmt.Errorf("check capabilities failed: %w", err)
	}

	return nil
}
