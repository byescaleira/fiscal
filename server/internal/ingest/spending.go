package ingest

import (
	"errors"
	"fmt"
)

const spendingSample = 100

var errNegativeSpending = errors.New("the spending of a house adds up to less than zero")

func checkSpending(rows int, cents int64) error {
	if rows < spendingSample || cents >= 0 {
		return nil
	}
	return fmt.Errorf("%w: %d cents in %d rows", errNegativeSpending, cents, rows)
}
