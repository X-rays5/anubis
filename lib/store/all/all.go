// Package all is a meta-package that imports all store implementations.
//
// This is a HACK to make tests work consistently.
package all

import (
	_ "github.com/X-rays5/anubis/lib/store/bbolt"
	_ "github.com/X-rays5/anubis/lib/store/memory"
	_ "github.com/X-rays5/anubis/lib/store/s3api"
	_ "github.com/X-rays5/anubis/lib/store/valkey"
)
