package service

import (
	"container/list"
	"time"
)

type (
	entry struct {
		value     any
		node      *list.Element
		expiresAt time.Time
	}
)
