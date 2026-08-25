package metrictree

import "errors"

var (
    ErrClosed       = errors.New("metrictree: tree closed")
    ErrNotFound     = errors.New("metrictree: node not found")
    ErrDuplicate    = errors.New("metrictree: duplicate node path")
    ErrBadInput     = errors.New("metrictree: bad input")
    ErrCycle        = errors.New("metrictree: would create cycle")
    ErrHasChildren  = errors.New("metrictree: node has children")
)
