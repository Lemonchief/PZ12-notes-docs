package service

import (
	"example.com/notes-docs/internal/core"
	"strings"
	"time"
)

type NoteRepo interface {
	Create(core.Note) (int64, error)
	Get(int64) (core.Note, error)
	List() ([]core.Note, error)
	Update(core.Note) error
	Delete(int64) error
}
type Service struct{ repo NoteRepo }

func New(repo NoteRepo) *Service { return &Service{repo: repo} }
func (s *Service) Create(in core.NoteCreate) (core.Note, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return core.Note{}, core.ErrInvalid
	}
	n := core.Note{Title: title, Content: in.Content, CreatedAt: time.Now().UTC()}
	id, e := s.repo.Create(n)
	n.ID = id
	return n, e
}
func (s *Service) Get(id int64) (core.Note, error) { return s.repo.Get(id) }
func (s *Service) List() ([]core.Note, error)      { return s.repo.List() }

func (s *Service) Patch(id int64, in core.NoteUpdate) (core.Note, error) {
	n, e := s.repo.Get(id)
	if e != nil {
		return n, e
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return n, core.ErrInvalid
		}
		n.Title = title
	}
	if in.Content != nil {
		n.Content = *in.Content
	}
	now := time.Now().UTC()
	n.UpdatedAt = &now
	return n, s.repo.Update(n)
}
func (s *Service) Delete(id int64) error { return s.repo.Delete(id) }
