package note

import "fmt"

func Note(err error, msg string) error {
	if msg == "" {
		return nil
	}
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
