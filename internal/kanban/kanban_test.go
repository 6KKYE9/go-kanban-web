package kanban

import (
	"testing"
)

func TestAddMove(t *testing.T) {
	s := testStore(t)
	c := s.AddCard("task1", "", "todo")
	if c.ID != 1 {
		t.Fatal("ID 应为 1")
	}
	if !s.MoveCard(1, "done") {
		t.Fatal("移动应成功")
	}
	cards := s.ByColumn("done")
	if len(cards) != 1 {
		t.Fatalf("done 列应有 1 张卡，实际 %d", len(cards))
	}
}

func TestDelete(t *testing.T) {
	s := testStore(t)
	c := s.AddCard("x", "", "todo")
	if !s.DeleteCard(c.ID) {
		t.Fatal("删除应成功")
	}
	if len(s.ByColumn("")) != 0 {
		t.Fatal("删除后应为空")
	}
}

func TestSaveReload(t *testing.T) {
	p := t.TempDir() + "/board.json"
	s, _ := Load(p, "myboard")
	s.AddCard("test", "", "doing")
	s.Save()

	s2, _ := Load(p, "myboard")
	cards := s2.ByColumn("doing")
	if len(cards) != 1 || cards[0].Title != "test" {
		t.Fatal("重新加载后数据不一致")
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	s, _ := Load(t.TempDir()+"/board.json", "test")
	return s
}
