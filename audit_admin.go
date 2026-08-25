package metrictree

func (t *Tree) RotateAudit() error {
	if t.audit == nil {
		return nil
	}
	return t.audit.Rotate()
}
