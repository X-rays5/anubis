package memory

import (
	"testing"

	"github.com/X-rays5/anubis/lib/store/storetest"
)

func TestImpl(t *testing.T) {
	storetest.Common(t, factory{}, nil)
}
