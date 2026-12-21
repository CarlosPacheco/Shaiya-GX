package world

// A rune with a cast (Movement Rune, Party Summon Rune) is only used up when
// its cast completes: the use is confirmed when the cast starts, and the item
// is taken when it ends, so an interrupted cast keeps the rune.

// confirmCastItem answers the use request with the item unchanged.
func (s *Session) confirmCastItem(i int, what string) int64 {
	it := s.items[i]
	s.send(buildUseItemResult(s.char.ID, &it), what)
	return it.UID
}

// consumeCastItem takes one of the rune a completed cast was started with.
func (s *Session) consumeCastItem(uid int64, what string) bool {
	i := findItemByUID(s.items, uid)
	if i < 0 || s.items[i].Count == 0 {
		return false
	}
	return s.inventoryOperation(func() {
		left, err := s.consumeOne(i)
		if err != nil {
			s.operation.err = err
			return
		}
		s.send(buildRemoveItem(&left, left.Count == 0), what)
	})
}
