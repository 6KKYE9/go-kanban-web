package kanban

import (
	"encoding/json"
	"os"
	"time"
)

type Card struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Desc    string    `json:"desc"`
	Column  string    `json:"column"` // todo, doing, done
	Created time.Time `json:"created"`
}

type Board struct {
	Name  string `json:"name"`
	Cards []Card `json:"cards"`
}

type Store struct {
	path string
	b    Board
	next int64
}

func Load(path, name string) (*Store, error) {
	s := &Store{path: path, next: 1}
	s.b.Name = name
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s.b); err != nil {
		return nil, err
	}
	for _, c := range s.b.Cards {
		if c.ID >= s.next {
			s.next = c.ID + 1
		}
	}
	return s, nil
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) AddCard(title, desc, column string) Card {
	c := Card{
		ID:      s.next,
		Title:   title,
		Desc:    desc,
		Column:  column,
		Created: time.Now().Truncate(time.Second),
	}
	s.next++
	s.b.Cards = append(s.b.Cards, c)
	return c
}

func (s *Store) MoveCard(id int64, column string) bool {
	for i := range s.b.Cards {
		if s.b.Cards[i].ID == id {
			s.b.Cards[i].Column = column
			return true
		}
	}
	return false
}

func (s *Store) DeleteCard(id int64) bool {
	for i, c := range s.b.Cards {
		if c.ID == id {
			s.b.Cards = append(s.b.Cards[:i], s.b.Cards[i+1:]...)
			return true
		}
	}
	return false
}

func (s *Store) ByColumn(column string) []Card {
	var out []Card
	for _, c := range s.b.Cards {
		if column == "" || c.Column == column {
			out = append(out, c)
		}
	}
	return out
}
