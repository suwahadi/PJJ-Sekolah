package backup

func (s *Service) SetFreeSpace(free func(dir string) (uint64, error)) {
	s.freeSpace = free
}
