package config

import "fmt"

func (s *service) GetDirs() []string {
	return s.dirs
}

func (s *service) AddDir(dir string) error {
	return fmt.Errorf("not implemented")

}

func (s *service) RemoveDir(dir string) error {
	return fmt.Errorf("not implemented")
}

